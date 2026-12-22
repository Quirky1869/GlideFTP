# CI/CD Workflows & In-App Updates

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [.github/scripts/publish_issues.py](.github/scripts/publish_issues.py)
- [.github/workflows/issues.yml](.github/workflows/issues.yml)
- [.github/workflows/release.yml](.github/workflows/release.yml)
- [app_update.go](app_update.go)
- [docker/Dockerfile.appimage](docker/Dockerfile.appimage)
- [frontend/src/components/ReleaseNotesModal.svelte](frontend/src/components/ReleaseNotesModal.svelte)
- [frontend/src/components/UpdateBanner.svelte](frontend/src/components/UpdateBanner.svelte)
- [frontend/src/stores/releaseNotes.js](frontend/src/stores/releaseNotes.js)
- [frontend/src/utils/releaseNotes.js](frontend/src/utils/releaseNotes.js)
- [memo/memo.txt](memo/memo.txt)
- [version.go](version.go)

</details>



This page details the release automation infrastructure of GlideFTP, covering GitHub Actions CI/CD workflows, version tracking mechanisms, the backend update checker, and the frontend notification banner and release notes modal UI.

---

## 1. GitHub Actions CI/CD Pipeline

GlideFTP automates multi-platform builds, packaging, and draft release generation using GitHub Actions `.github/workflows/release.yml` and containerized builder environments [.github/workflows/release.yml:1-172]().

### Workflow Triggers and Version Extraction
The release workflow is triggered either by pushing a semver Git tag (`vX.Y.Z`) or manually via workflow dispatch with a specified version string [.github/workflows/release.yml:6-15](). The workflow extracts the clean version number (stripping the leading `v`) and passes it to build scripts [.github/workflows/release.yml:33-41]().

```mermaid
graph TD
    Trigger["Git Tag vX.Y.Z or workflow_dispatch"] --> DetermineVersion["Determine version step in release.yml"]
    DetermineVersion --> SetupToolchain["Setup Go 1.25.0 & Node.js 20"]
    SetupToolchain --> InstallDeps["Install system packages & Wails CLI v2.15.0"]
    InstallDeps --> NativeBuilds["Build Linux & Windows binaries via make.sh"]
    InstallDeps --> DockerBuilds["Build Docker builders (Dockerfile.appimage, Dockerfile.rpm)"]
    DockerBuilds --> PackageArtifacts["Build AppImage, .deb, .rpm, and tar/7z archives"]
    NativeBuilds --> PackageArtifacts
    PackageArtifacts --> DraftRelease["Create GitHub Release (draft: true)"]

    classDef default stroke:#000,stroke-width:1px,fill:none;
```
*Sources: [.github/workflows/release.yml:1-172](), [docker/Dockerfile.appimage:1-44]()*

### Containerized Builders and Packaging
To guarantee reproducible Linux packaging without glibc mismatch issues, the CI pipeline builds container images using `docker/Dockerfile.appimage` [docker/Dockerfile.appimage:1-44]() and Fedora-based RPM builders [.github/workflows/release.yml:114-132](). 

- **Debian/Ubuntu Builder**: Built from `ubuntu:22.04`, bundling Go 1.25.0, Node.js 20, Wails v2.15.0, and `linuxdeploy` [docker/Dockerfile.appimage:1-44](). It generates Debian-compatible AppImages and `.deb` packages [.github/workflows/release.yml:96-113]().
- **Fedora Builder**: Compiles RPM packages (.rpm) inside a Fedora container [.github/workflows/release.yml:114-132]().

---

## 2. Version Tracking & Platform Detection

GlideFTP manages its version identity in `version.go` [version.go:1-13]() and exposes runtime checks via `app_update.go` [app_update.go:1-214]().

### Version Definition and Go Backend
The core application version string is stored as a package variable in `version.go` [version.go:7]() and can be overridden at build time via linker flags (`-ldflags "-X main.appVersion=<ver>"`) [version.go:3-6]():

```go
var appVersion = "1.8.2"
```

The `App` struct exposes this version to the frontend through the Wails binding `GetAppVersion()` [version.go:9-13]():

```go
func (a *App) GetAppVersion() string {
	return appVersion
}
```
*Sources: [version.go:1-13]()*

### Installation Type Detection (`installKind`)
When checking for updates, GlideFTP inspects its running environment to determine its installation medium (`exe`, `appimage`, `deb`, `rpm`, `aur`, or generic `linux` archive) using `installKind(ver string)` [app_update.go:150-174]():

```mermaid
graph TD
    Start["installKind(ver)"] --> CheckOS{"GOOS == windows?"}
    CheckOS -- Yes --> ReturnExe["Return kind: 'exe'"]
    CheckOS -- No --> CheckEnv{"os.Getenv('APPIMAGE') != ''?"}
    CheckEnv -- Yes --> CheckArch{"Filename contains 'Arch'?"}
    CheckArch -- Yes --> ReturnArchAppImage["Return kind: 'appimage' (Arch variant)"]
    CheckArch -- No --> ReturnDebianAppImage["Return kind: 'appimage' (Debian variant)"]
    CheckEnv -- No --> CheckExec{"os.Executable() == '/usr/bin/glideftp'?"}
    CheckExec -- Yes --> CheckFiles{"Check release files in /etc/"}
    CheckFiles -- /etc/arch-release --> ReturnAUR["Return kind: 'aur' + 'yay -S glideftp-bin'"]
    CheckFiles -- /etc/debian_version --> ReturnDeb["Return kind: 'deb'"]
    CheckFiles -- /etc/redhat-release --> ReturnRPM["Return kind: 'rpm'"]
    CheckExec -- No --> ReturnLinux["Return kind: 'linux' (generic tar.gz)"]

    classDef default stroke:#000,stroke-width:1px,fill:none;
```
*Sources: [app_update.go:150-174]()*

---

## 3. In-App Update Checker & Release Notes UI

The update workflow connects GitHub API release endpoints with frontend notification components and modal dialogs.

### Backend Update Flow (`app_update.go`)
The backend queries the GitHub Releases API without authentication for public rate limits [app_update.go:27-92]():
- `CheckForUpdate()` calls `https://api.github.com/repos/Quirky1869/GlideFTP/releases/latest` [app_update.go:27-32, 113-137]().
- `isNewerVersion()` parses semver strings component-by-component to verify if the remote tag exceeds `appVersion` [app_update.go:181-212]().
- `OpenUpdateLink()` restricts browser navigation to official project release URLs to prevent arbitrary URL opening vulnerabilities [app_update.go:139-146]().

```mermaid
sequenceDiagram
    participant FE as UpdateBanner.svelte
    participant BE as app_update.go (Go Backend)
    participant GH as GitHub Releases API

    FE->>BE: CheckForUpdate()
    BE->>GH: GET /repos/Quirky1869/GlideFTP/releases/latest
    GH-->>BE: JSON Release payload (tag_name, assets, body)
    BE->>BE: isNewerVersion(latest, appVersion)
    BE->>BE: installKind(latest) -> asset name & kind
    BE-->>FE: UpdateInfo struct (available, downloadUrl, command, kind)
    Note over FE: Displays UpdateBanner if available == true
    FE->>BE: OpenUpdateLink(releaseUrl)
    BE->>BE: Validates GitHub prefix
    BE->>OS: localfs.OpenURL(url)
```
*Sources: [app_update.go:27-146](), [frontend/src/components/UpdateBanner.svelte:1-75]()*

### Frontend Notification & Release Notes Modals
- **`UpdateBanner.svelte`**: Renders a bottom-docked banner when `updateInfo` store is populated [frontend/src/components/UpdateBanner.svelte:1-75](). Supports direct download links, command copying for AUR (`yay -S glideftp-bin`), release notes triggers, and version skipping [frontend/src/components/UpdateBanner.svelte:58-73]().
- **`ReleaseNotesModal.svelte`**: Displays release notes fetched via `GetReleaseNotes(version)` [frontend/src/components/ReleaseNotesModal.svelte:1-64](), [app_update.go:100-109]().
- **`utils/releaseNotes.js`**: Parses markdown release bodies, filters out the section corresponding to the user's active locale (`notesForLocale`), strips download tables, and safely sanitizes HTML output via `renderNotes` [frontend/src/utils/releaseNotes.js:1-84]().

```mermaid
graph TD
    ModalOpen["openReleaseNotes(version)"] --> StoreUpdate["releaseNotes store updated (loading: true)"]
    StoreUpdate --> GoCall["GetReleaseNotes(version) via Wails binding"]
    GoCall --> FetchGH["fetchRelease() queries GitHub tag API"]
    FetchGH --> ReturnMarkdown["Markdown body returned to frontend"]
    ReturnMarkdown --> LocaleFilter["notesForLocale(md, locale) filters English/French"]
    LocaleFilter --> SanitizeHTML["renderNotes() escapes HTML & converts subset to tags"]
    SanitizeHTML --> SvelteRender["ReleaseNotesModal.svelte renders <html>"]

    classDef default stroke:#000,stroke-width:1px,fill:none;
```
*Sources: [frontend/src/components/ReleaseNotesModal.svelte:1-64](), [frontend/src/utils/releaseNotes.js:1-84](), [frontend/src/stores/releaseNotes.js:1-23](), [app_update.go:100-109]()*

---
