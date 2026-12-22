# Getting Started & Build Setup

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [README.md](README.md)
- [create-archive.sh](create-archive.sh)
- [frontend/package-lock.json](frontend/package-lock.json)
- [frontend/package.json](frontend/package.json)
- [frontend/package.json.md5](frontend/package.json.md5)
- [frontend/src/components/SiteManager.svelte](frontend/src/components/SiteManager.svelte)
- [go.mod](go.mod)
- [main.go](main.go)

</details>



## Purpose and Scope
This document outlines the development prerequisites, dependency manifests, application entrypoint configuration, and local execution workflows for **GlideFTP**. It is targeted at developers setting up a local development environment or packaging the application across cross-platform targets using Go, Wails v2, and Svelte.

Sources: `README.md:25-27`, `main.go:1-14`

---

## 1. Development Prerequisites & System Requirements
Building and running GlideFTP from source requires specific runtime environments, compiler toolchains, and OS-level GUI libraries depending on the host operating system.

### Core Toolchains
- **Go**: Version `1.25.0` or higher (`go.mod:3`).
- **Node.js & npm**: Required for building the Svelte frontend (`frontend/package.json:6-10`).
- **Wails CLI**: Version `v2.15.0+` compatible toolchain (`go.mod:9`) for compiling desktop binaries and generating frontend bindings.

### Platform-Specific GUI & System Libraries
GlideFTP relies on WebKit2GTK for its Linux desktop window rendering via Wails' GTK backend, and system keyrings for secure credential storage:

| Platform | Dependency / Package | Installation Command |
| :--- | :--- | :--- |
| **Ubuntu / Debian (22.04+)** | `libwebkit2gtk-4.1-0`, `gnome-keyring` | `sudo apt install libwebkit2gtk-4.1-0 gnome-keyring` |
| **Fedora** | `webkit2gtk4.1`, `gnome-keyring` | `sudo dnf install webkit2gtk4.1 gnome-keyring` |
| **Arch Linux** | `webkit2gtk-4.1`, `gnome-keyring` / `kwallet` | `sudo pacman -S webkit2gtk-4.1 gnome-keyring` |
| **Windows** | WebView2 Runtime | *Built into Windows 10/11* |

Sources: `README.md:17-20`, `README.md:112-136`, `go.mod:3`, `frontend/package.json:6-10`

---

## 2. Dependency Manifests & Module Management
GlideFTP separates its backend dependencies (`go.mod`) and frontend packages (`frontend/package.json`).

### Backend Dependencies (`go.mod`)
The backend is written in Go and managed via `go.mod`. Key imported modules include Wails v2 for the application shell, `jlaffaye/ftp` for FTP protocol parsing, `pkg/sftp` for SFTP, and `zalando/go-keyring` for OS keychain integration.

```go
// go.mod fragment showing core dependencies
module GlideFTP

go 1.25.0

require (
	github.com/google/uuid v1.6.0
	github.com/jlaffaye/ftp v0.2.0
	github.com/pkg/sftp v1.13.10
	github.com/wailsapp/wails/v2 v2.15.0
	github.com/zalando/go-keyring v0.2.8
	golang.org/x/crypto v0.53.0
	golang.org/x/sys v0.46.0
)
```
*Cited from `go.mod:1-13`*

### Frontend Dependencies (`frontend/package.json`)
The user interface is built with Svelte 3 and bundled using Vite. PDF preview capabilities utilize `pdfjs-dist`.

```json
{
  "name": "frontend",
  "private": true,
  "version": "0.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview"
  },
  "devDependencies": {
    "@sveltejs/vite-plugin-svelte": "^1.0.1",
    "svelte": "^3.49.0",
    "vite": "^3.0.7"
  },
  "dependencies": {
    "pdfjs-dist": "4.10.38"
  }
}
```
*Cited from `frontend/package.json:1-19`*

Sources: `go.mod:1-13`, `frontend/package.json:1-19`

### Diagram: Build and Dependency Topology
The following diagram maps high-level dependency systems to their corresponding manifest configurations and code packages.

```mermaid
graph TD
    Root["GlideFTP Project Root"] --> GoMod["go.mod"]
    Root --> FrontendPkg["frontend/package.json"]
    
    GoMod --> WailsBackend["github.com/wailsapp/wails/v2"]
    GoMod --> FTPClient["github.com/jlaffaye/ftp"]
    GoMod --> SFTPClient["github.com/pkg/sftp"]
    GoMod --> Keyring["github.com/zalando/go-keyring"]

    FrontendPkg --> Svelte["svelte (v3.49.0)"]
    FrontendPkg --> Vite["vite (v3.0.7)"]
    FrontendPkg --> PdfJs["pdfjs-dist (4.10.38)"]

    subgraph "Code Entity Space"
        WailsBackend
        FTPClient
        SFTPClient
        Keyring
        Svelte
        Vite
    end

    Sources: ["go.mod:1-13", "frontend/package.json:1-19"]
```
Sources: `go.mod:1-13`, `frontend/package.json:1-19`

---

## 3. Application Entrypoint & Wails Runtime Initialization
The core execution starts in `main.go`. This file configures the Wails application runtime, embeds compiled frontend distribution files (`frontend/dist`), defines window geometry constraints, enforces a single-instance lock via `SingleInstanceLock`, and binds backend methods to the frontend.

```go
//go:embed all:frontend/dist
var assets embed.FS

const linuxMaxWindowSize = 16384

func main() {
	s, _ := settings.Load()
	w, h := s.WindowWidth, s.WindowHeight
	if w <= 0 { w = 1400 }
	if h <= 0 { h = 900 }

	maxW, maxH := 0, 0
	if runtime.GOOS == "linux" {
		maxW, maxH = linuxMaxWindowSize, linuxMaxWindowSize
	}

	app := NewApp()

	err := wails.Run(&options.App{
		Title:            "GlideFTP",
		Width:            w,
		Height:           h,
		MinWidth:         900,
		MinHeight:        600,
		MaxWidth:         maxW,
		MaxHeight:        maxH,
		BackgroundColour: &options.RGBA{R: 18, G: 18, B: 23, A: 1},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		OnBeforeClose: app.beforeClose,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "com.quirky1869.glideftp",
			OnSecondInstanceLaunch: app.onSecondInstanceLaunch,
		},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
		Bind: []interface{}{app},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
```
*Cited from `main.go:13-80`*

Sources: `main.go:1-80`

### Diagram: Initialization Flow to Code Entities
This diagram bridges natural language initialization concepts to explicit symbols and functions inside `main.go`.

```mermaid
graph TD
    Start["Application Launch"] --> LoadSettings["settings.Load()"]
    LoadDimensions["Window Dimensions Resolved"] --> PlatformCheck{"runtime.GOOS == linux?"}
    PlatformCheck -- Yes --> LinuxMax["Set linuxMaxWindowSize = 16384"]
    PlatformCheck -- No --> DefaultMax["Set MaxWidth/MaxHeight = 0"]
    
    LinuxMax --> NewAppInstance["app := NewApp()"]
    DefaultMax --> NewAppInstance

    NewAppInstance --> WailsRun["wails.Run(&options.App)"]
    
    WailsRun --> Bindings["Bind: []interface{}{app}"]
    WailsRun --> EmbeddedAssets["AssetServer: &assetserver.Options{Assets: assets}"]
    WailsRun --> LifecycleHooks["OnStartup: app.startup / OnShutdown: app.shutdown"]
    WailsRun --> InstanceLock["SingleInstanceLock: com.quirky1869.glideftp"]

    subgraph "Code Entity Space"
        LoadSettings
        NewAppInstance
        WailsRun
        Bindings
        EmbeddedAssets
        LifecycleHooks
        InstanceLock
    end

    Sources: ["main.go:26-80"]
```
Sources: `main.go:26-80`

---

## 4. Running GlideFTP Locally
To run GlideFTP locally for development or testing:

1. **Ensure Prerequisites**: Install Go, Node.js, and WebKit2GTK as outlined in Section 1.
2. **Start Development Server**:
   Execute the Wails CLI in development mode, which starts Vite for frontend live-reloading alongside the Go backend process:
   ```bash
   wails dev
   ```
3. **Build Production Binary**:
   To compile a standalone binary locally without packaging scripts:
   ```bash
   wails build
   ```
   The resulting executable will be located under the `build/bin/` directory.

Sources: `README.md:88-108`, `main.go:26-80`

---
