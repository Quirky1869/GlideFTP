# Local & Remote Filesystem Operations

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [app_dirsize.go](app_dirsize.go)
- [app_openfile.go](app_openfile.go)
- [app_places.go](app_places.go)
- [frontend/src/components/PlacesList.svelte](frontend/src/components/PlacesList.svelte)
- [internal/fs/local.go](internal/fs/local.go)
- [internal/fs/open_linux.go](internal/fs/open_linux.go)
- [internal/fs/open_other.go](internal/fs/open_other.go)
- [internal/fs/open_windows.go](internal/fs/open_windows.go)
- [internal/fs/places.go](internal/fs/places.go)
- [internal/fs/places_linux.go](internal/fs/places_linux.go)
- [internal/fs/places_windows.go](internal/fs/places_windows.go)
- [internal/fs/trash_linux.go](internal/fs/trash_linux.go)
- [internal/fs/trash_other.go](internal/fs/trash_other.go)
- [internal/fs/trash_windows.go](internal/fs/trash_windows.go)

</details>



## Purpose & Scope
This page details the implementation of local and remote filesystem operations in GlideFTP. It covers the local filesystem abstraction layer (`internal/fs/local.go`), cross-platform shortcuts and drives (`internal/fs/places_*.go`), native trash/recycle bin integrations (`internal/fs/trash_*.go`), default file launching (`internal/fs/open_*.go`), asynchronous directory size calculations (`app_dirsize.go`), and the opened-file modification watcher (`app_openfile.go`).

---

## 1. Local Filesystem Abstraction & CRUD

The `internal/fs` package provides a unified local filesystem interface for the frontend and background worker pools. Path string cleaning and environment variable resolution are handled by `ExpandPath`, which expands `~`, Windows `%VAR%` syntax, and Unix `$VAR` or `${VAR}` syntax without touching the disk (`[internal/fs/local.go:21-52]()`).

File entries are structured using the `FileEntry` type, tracking names, paths, directory flags, sizes, modification times, and stringified permissions (`[internal/fs/local.go:54-61]()`).

```go
type FileEntry struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	IsDir   bool      `json:"isDir"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	Mode    string    `json:"mode"`
}
```

Directory listing is performed via `ListDir`, filtering hidden files according to user preferences and sorting directories before files (`[internal/fs/local.go:85-118]()`). Recursive or shallow searches are executed through `Search` and `searchWalk`, capped by `searchResultLimit` (500 items) to prevent UI thread starvation on large trees (`[internal/fs/local.go:120-175]()`). File renaming prevents silent overwrites by checking for destination collisions and returning `ErrAlreadyExists` unless `os.SameFile` confirms a case-only rename (`[internal/fs/local.go:194-209]()`).

```mermaid
graph TD
  A["Frontend / App Call"] --> B["internal/fs/local.go:ListDir"]
  A --> C["internal/fs/local.go:Search"]
  A --> D["internal/fs/local.go:Rename"]
  B --> E["os.ReadDir & sort.Slice"]
  C --> F["searchWalk & searchResultLimit"]
  D --> G["os.Lstat & ErrAlreadyExists check"]

  style A fill:none,stroke:#000,stroke-width:2px
  style B fill:none,stroke:#000,stroke-width:2px
  style C fill:none,stroke:#000,stroke-width:2px
  style D fill:none,stroke:#000,stroke-width:2px
```
*Sources: [internal/fs/local.go:1-255]()*

---

## 2. OS-Specific Places & Trash Integration

GlideFTP populates local directory dropdowns and path bars using OS-specific implementations of standard places (Home, Desktop, Documents, Downloads, Pictures, Music, Videos) and mounted storage drives (`[internal/fs/places.go:9-24]`, `[internal/fs/places_linux.go:16-87]`, `[internal/fs/places_windows.go:13-52]()`). The Wails exposed method `GetLocalPlaces` delegates directly to `localfs.Places()` (`[app_places.go:9-11]()`).

File deletion leverages native operating system trash mechanisms rather than immediate permanent removal:
* **Linux**: `Trash` moves paths into the XDG Trash directory (`~/.local/share/Trash/files` and `info`), writes `.trashinfo` sidecars containing source paths and timestamps, and falls back to cross-device copy-and-delete (`EXDEV`) if necessary (`[internal/fs/trash_linux.go:17-57]()`).
* **Windows**: `Trash` invokes the Win32 shell API `SHFileOperationW` with `FO_DELETE` and `FOF_ALLOWUNDO` to route files safely to the Recycle Bin (`[internal/fs/trash_windows.go:40-58]()`).
* **Other Platforms**: Falls back to permanent removal via `Delete` (`[internal/fs/trash_other.go:5-8]()`).

```mermaid
graph TD
  A["App.GetLocalPlaces"] --> B["internal/fs/places.go:Places"]
  B --> C["internal/fs/places_linux.go:userPlaces"]
  B --> D["internal/fs/places_windows.go:userPlaces"]
  
  E["File Deletion Request"] --> F["internal/fs/trash_linux.go:Trash"]
  E --> G["internal/fs/trash_windows.go:Trash"]
  F --> H["XDG Trash Files & .trashinfo"]
  G --> I["SHFileOperationW Recycle Bin"]

  style A fill:none,stroke:#000,stroke-width:2px
  style E fill:none,stroke:#000,stroke-width:2px
```
*Sources: [internal/fs/places.go:1-60](), [internal/fs/places_linux.go:1-87](), [internal/fs/places_windows.go:1-52](), [app_places.go:1-11](), [internal/fs/trash_linux.go:1-84](), [internal/fs/trash_windows.go:1-58](), [internal/fs/trash_other.go:1-8]()*

---

## 3. Asynchronous Directory Size Calculation

Because directory sizes are not pre-cached on filesystems or standard FTP/SFTP servers, GlideFTP calculates them on-demand via background workers (`[app_dirsize.go:3-9]()`). 

The `DirSize` method manages parallel walks for local and remote targets (`[app_dirsize.go:145-155]()`):
* **Local Walks**: Utilizes `filepath.WalkDir` with context cancellation checks and skips NAS system directories (`[app_dirsize.go:157-201]()`).
* **Remote Walks**: Utilizes a breadth-first worker pool (`sizeWalk`) coordinated via condition variables (`sync.Cond`), leveraging `ParallelLister` or manager fallbacks to issue concurrent `LIST` commands across multiple sessions (`[app_dirsize.go:203-256]()`).
* **Progress Reports**: Emits throttled `dirsize:progress` events to the frontend every 300 milliseconds (`[app_dirsize.go:148-150, 188-191]()`). Cancellation is supported per panel via `CancelDirSizes` (`[app_dirsize.go:134-142]()`).

```mermaid
graph TD
  A["App.DirSize"] --> B{"remote boolean?"}
  B -->|False| C["localDirSize (filepath.WalkDir)"]
  B -->|True| D["remoteDirSize (sizeWalk worker pool)"]
  C --> E["Emit dirsize:progress"]
  D --> E
  E --> F["Frontend UI Update"]

  style A fill:none,stroke:#000,stroke-width:2px
  style B fill:none,stroke:#000,stroke-width:2px
```
*Sources: [app_dirsize.go:1-256]()*

---

## 4. File Opening, System Default Launchers & Opened-File Watcher

GlideFTP allows viewing and editing files using local default applications. Local files are opened directly via `OpenLocalFile` (`[app_openfile.go:81-84]()`). Remote files are downloaded to a managed staging directory (`os.TempDir()/GlideFTP/open/<id>/<name>`), opened with the system default launcher, and registered with an active file watcher (`[app_openfile.go:86-157]()`).

### File Opening & Watcher Architecture
```mermaid
graph TD
  A["App.OpenRemoteFile"] --> B["Stat Remote File"]
  B --> C["Download to Temp Staging Dir"]
  C --> D["internal/fs/open_linux.go:OpenWithDefault"]
  C --> E["internal/openfile:New watcher"]
  E --> F["Monitor File Modifications on Disk"]
  F --> G["App.UploadOpenedFile (Conflict Checks)"]

  style A fill:none,stroke:#000,stroke-width:2px
  style D fill:none,stroke:#000,stroke-width:2px
  style E fill:none,stroke:#000,stroke-width:2px
```
*Sources: [app_openfile.go:86-197](), [internal/fs/open_linux.go:23-36]()*

* **Default App Launchers (`open_*.go`)**: `OpenWithDefault` invokes platform-specific handlers (e.g., `xdg-open` on Linux, shell execution on Windows/macOS) while checking for desktop desktop-environment association errors (`[internal/fs/open_linux.go:23-36]()`).
* **Opened-File Watcher (`app_openfile.go`)**: Initialized during application startup (`[app_openfile.go:57-61]()`), `openfile.New` monitors staged temporary files. When an editor modifies a staged file, the watcher triggers an event. `UploadOpenedFile` compares remote modification timestamps and file sizes to detect server-side conflicts before pushing updates back to the remote server (`[app_openfile.go:172-197]()`).

*Sources: [app_openfile.go:1-352](), [internal/fs/open_linux.go:1-161]()*

---
