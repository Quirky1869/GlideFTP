# Build, Packaging & Release Infrastructure

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [.github/workflows/release.yml](.github/workflows/release.yml)
- [docker/Dockerfile.appimage](docker/Dockerfile.appimage)
- [docker/Dockerfile.rpm](docker/Dockerfile.rpm)
- [docker/build-appimage.sh](docker/build-appimage.sh)
- [docker/build-deb.sh](docker/build-deb.sh)
- [docker/build-rpm.sh](docker/build-rpm.sh)
- [make.sh](make.sh)
- [memo/memo.txt](memo/memo.txt)

</details>



This page provides an overview of GlideFTP's build system, cross-platform packaging pipelines, automated CI/CD workflows, and runtime update verification mechanisms. GlideFTP integrates Go backend compilation, Wails v2 frontend embedding, Dockerized Linux packaging environments, and GitHub Actions orchestration to deliver native binaries, AppImages, Debian packages, and RPMs.

For detailed documentation on specific build scripts, container configurations, and release workflows, refer to the child pages:
- [Cross-Platform Packaging & Docker Builds](#5.1)
- [CI/CD Workflows & In-App Updates](#5.2)

---

## 1. Build Orchestration & Cross-Platform Compilation

GlideFTP uses the shell script `make.sh` as the central orchestrator for compiling native binaries and managing containerized packaging targets [make.sh:1-191](). It coordinates Wails v2 builds (`wails build`), targets specific operating systems via environment variables (`GOOS=windows`, `CGO_ENABLED=1`), and integrates cross-compilers like `x86_64-w64-mingw32-gcc` for Windows builds [make.sh:66-95](). 

For Linux distributions with varying GLIBC requirements and packaging formats, `make.sh` delegates execution to isolated Docker environments defined under `docker/` [docker/Dockerfile.appimage:1-44](), producing standardized AppImages, `.deb` packages [docker/build-deb.sh:1-45](), and `.rpm` specs [docker/build-rpm.sh:1-39](). Once binaries and packages are compiled, `create-archive.sh` packages distribution archives (`.tar.gz`, `.7z`) for GitHub Releases.

```mermaid
graph TD
    User["UserCLI"] --> MakeScript["make.sh"]
    MakeScript -->|Linux| LinuxBuild["build_linux"]
    MakeScript -->|Windows| WinBuild["build_windows"]
    MakeScript -->|AppImage| AppImgBuild["build_appimage"]
    MakeScript -->|DebianDocker| DebBuild["docker/build-deb.sh"]
    MakeScript -->|RpmDocker| RpmBuild["docker/build-rpm.sh"]
    LinuxBuild --> ArchiveScript["create-archive.sh"]
    WinBuild --> ArchiveScript
    DebBuild --> ArchiveScript
    RpmBuild --> ArchiveScript
```
*Figure 5.1: Build and packaging execution flow bridging shell scripts and container tasks.*

**Sources:** `make.sh:1-191]`, `[docker/Dockerfile.appimage:1-45]`, `[docker/build-deb.sh:1-46]`, `[docker/build-rpm.sh:1-39]()`

---

## 2. CI/CD Pipeline & Update Verification

Automated compilation and distribution are driven by GitHub Actions workflows [`.github/workflows/release.yml:1-173`](). Triggered via semantic version tags (`vX.Y.Z`) or manual workflow dispatches, the release pipeline sets up Go [`.github/workflows/release.yml:44-50`] and Node.js toolchains [`.github/workflows/release.yml:51-57`], installs system WebKit2GTK and MinGW dependencies [`.github/workflows/release.yml:58-69`], and executes containerized multi-architecture builds [`.github/workflows/release.yml:83-132`].

Client-side version awareness and update management bridge the release infrastructure with the running application. The Go backend tracks runtime versions and queries GitHub release endpoints, exposing update availability to the Svelte presentation layer via Wails bindings (`app_update.go`, `UpdateBanner.svelte`, and `ReleaseNotesModal.svelte`).

```mermaid
graph TD
    GitTag["GitTagPush"] --> GhWorkflow[".github/workflows/release.yml"]
    GhWorkflow --> GoSetup["Setup Go & Node"]
    GoSetup --> RunMake["make.sh linux windows"]
    GhWorkflow --> DockerBuild["docker/Dockerfile.appimage"]
    DockerBuild --> DebRpmBuild["docker/build-deb.sh / build-rpm.sh"]
    RunMake --> GhRelease["softprops/action-gh-release"]
    DebRpmBuild --> GhRelease
    
    Runtime["AppRuntime"] --> UpdateChecker["app_update.go"]
    UpdateChecker --> Banner["UpdateBanner.svelte"]
    Banner --> ReleaseModal["ReleaseNotesModal.svelte"]
```
*Figure 5.2: CI/CD workflow lifecycle and client-side update checking architecture.*

**Sources:** `[.github/workflows/release.yml:1-172]()`

---

## Related Child Pages

- **[Cross-Platform Packaging & Docker Builds](#5.1)** — Detailed breakdowns of `make.sh`, `create-archive.sh`, Dockerfile specifications for AppImage and RPM builds, and Arch AUR submission assets.
- **[CI/CD Workflows & In-App Updates](#5.2)** — Technical documentation on GitHub Actions release configurations, version tracking structures (`version.go`), and client update notification components.

---
