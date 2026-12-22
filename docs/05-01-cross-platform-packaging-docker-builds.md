# Cross-Platform Packaging & Docker Builds

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [README.md](README.md)
- [aur.sh](aur.sh)
- [build/appicon.png](build/appicon.png)
- [build/windows/icon.ico](build/windows/icon.ico)
- [create-archive.sh](create-archive.sh)
- [docker/Dockerfile.rpm](docker/Dockerfile.rpm)
- [docker/build-appimage.sh](docker/build-appimage.sh)
- [docker/build-deb.sh](docker/build-deb.sh)
- [docker/build-rpm.sh](docker/build-rpm.sh)
- [frontend/src/components/SiteManager.svelte](frontend/src/components/SiteManager.svelte)
- [make.sh](make.sh)
- [memo/workflow-aur.md](memo/workflow-aur.md)
- [packaging/PKGBUILD](packaging/PKGBUILD)
- [packaging/glideftp.spec](packaging/glideftp.spec)

</details>



## Purpose and Scope
GlideFTP supports cross-platform deployment across Linux, Windows, and macOS by combining Wails v2 build pipelines [make.sh:57-95](), shell-based archive generators [create-archive.sh:1-51](), containerized Linux native packaging [docker/build-deb.sh:1-45](), [docker/build-appimage.sh:1-80](), [docker/build-rpm.sh:1-39](), and Arch Linux AUR publishing automation [aur.sh:1-211](). This section details the build assets, compilation flags, container environments, and distribution scripts required to produce release artefacts.

Sources: `make.sh:57-95`, `create-archive.sh:1-51`, `aur.sh:1-212`, `docker/build-deb.sh:1-46`, `docker/build-appimage.sh:1-81`, `docker/build-rpm.sh:1-40`

---

## 1. Build and Archive Orchestration (`make.sh`, `create-archive.sh`)

The root orchestration script `make.sh` controls compilation across platforms, parsing target selectors (`linux`, `windows`, `appimage`, `deb`, `rpm`, `packages`, `all`) and version strings [make.sh:27-45](). 

- **Linux Build (`build_linux`)**: Invokes `wails build` with `-tags webkit2_41` and injects the release version into `main.appVersion` via `-ldflags` [make.sh:57-64]().
- **Windows Build (`build_windows`)**: Sets `GOOS=windows`, enables CGO with MinGW cross-compiler `x86_64-w64-mingw32-gcc`, and regenerates `build/windows/icon.ico` using ImageMagick (`magick`) when `build/appicon.png` is modified [make.sh:66-95]().
- **AppImage Build (`build_appimage`)**: Downloads `linuxdeploy` and `linuxdeploy-plugin-appimage`, sets up an ephemeral `GlideFTP.AppDir` containing the binary, desktop entry, and resized icon, and packages it with `NO_STRIP=1` to support modern Arch Linux binaries [make.sh:97-163]().

The archiving script `create-archive.sh` bundles the binaries into distribution-ready compressed archives (`.tar.gz`, `.tar`, and Windows `.7z`) [create-archive.sh:6-51](), embedding bilingual prerequisites (`README.md`) inside Linux archives [create-archive.sh:132-202]().

### Diagram: Build and Archive Data Flow (Code Entity Mapping)
```mermaid
graph TD
    A["make.sh"] --> B["build_linux()"]
    A --> C["build_windows()"]
    A --> D["build_appimage()"]
    B --> E["wails_build_webkit2_41"]
    C --> F["x86_64_w64_mingw32_gcc"]
    D --> G["linuxdeploy_AppImage"]
    E --> H["build/bin/linux/GlideFTP-vX.Y.Z"]
    F --> I["build/bin/windows/GlideFTP-vX.Y.Z.exe"]
    G --> J["build/bin/linux/GlideFTP-Arch-x86_64-vX.Y.Z.AppImage"]
    H --> K["create-archive.sh"]
    J --> K
    K --> L["GlideFTP-Linux-vX.Y.Z.tar.gz"]
    K --> M["GlideFTP-Windows-vX.Y.Z.7z"]
```
Sources: `make.sh:27-163`, `create-archive.sh:6-51`

---

## 2. Dockerized Linux Packaging (`docker/`)

To guarantee reproducible builds across disparate host distributions, GlideFTP uses isolated Docker and Podman containers for Debian/Ubuntu and Fedora targets [make.sh:165-191]().

- **Debian AppImage (`docker/build-appimage.sh`)**: Runs inside an Ubuntu 22.04 container (`glideftp-debian-builder`), compiles the Wails binary, bundles WebKit2GTK helper processes (`WebKitNetworkProcess`, `WebKitWebProcess`) into `usr/lib/webkit2gtk-4.1`, and patches `AppRun` to export `WEBKIT_EXEC_PATH` dynamically [docker/build-appimage.sh:1-80]().
- **Debian Package (`docker/build-deb.sh`)**: Assembles a `.deb` structure with `dpkg-deb`, declaring runtime dependencies on `libwebkit2gtk-4.1-0` and metadata in `DEBIAN/control` [docker/build-deb.sh:1-45]().
- **RPM Package (`docker/build-rpm.sh`)**: Sets up an rpmbuild tree inside a Fedora container, interpolates `@VERSION@` and changelog dates into `packaging/glideftp.spec`, and executes `rpmbuild -bb` [docker/build-rpm.sh:1-39]().

### Diagram: Containerized Packaging Pipeline
```mermaid
graph TD
    A["make.sh_appimage_debian"] --> B["docker/Dockerfile.appimage"]
    B --> C["glideftp_debian_builder"]
    C --> D["docker/build-appimage.sh"]
    C --> E["docker/build-deb.sh"]
    D --> F["GlideFTP-Debian-x86_64-vX.Y.Z.AppImage"]
    E --> G["GlideFTP-Linux-vX.Y.Z.deb"]
    H["make.sh_rpm"] --> I["docker/Dockerfile.rpm"]
    I --> J["glideftp_rpm_builder"]
    J --> K["docker/build-rpm.sh"]
    K --> L["GlideFTP-Linux-vX.Y.Z.rpm"]
```
Sources: `make.sh:165-191`, `docker/build-appimage.sh:1-81`, `docker/build-deb.sh:1-46`, `docker/build-rpm.sh:1-40`

---

## 3. Arch AUR Packaging (`packaging/PKGBUILD`, `aur.sh`)

Arch Linux users are supported via the `glideftp-bin` AUR package [packaging/PKGBUILD:1-23](). The automation script `aur.sh` bridges GitHub releases to the AUR [aur.sh:1-211]().

- **PKGBUILD Specification**: Declares architecture (`x86_64`), dependencies (`webkit2gtk-4.1`), and remote sources pointing to GitHub release archives [packaging/PKGBUILD:1-18](). The `package()` function installs the binary to `/usr/bin/glideftp`, the desktop file to `/usr/share/applications/`, and the icon to hicolor icon themes [packaging/PKGBUILD:19-23]().
- **AUR Automation (`aur.sh`)**: Downloads the published GitHub release archive `GlideFTP-Linux-v<version>.tar.gz`, computes its SHA256 sum, updates `packaging/PKGBUILD`, clones or pulls the AUR git repository (`aur.archlinux.org/glideftp-bin.git`), regenerates `.SRCINFO` via `makepkg --printsrcinfo`, and pushes the release [aur.sh:109-194]().

### Diagram: AUR Release Automation Workflow
```mermaid
graph TD
    A["aur.sh"] --> B["Download_GitHub_Tarball"]
    B --> C["Compute_SHA256_Sum"]
    C --> D["Update_PKGBUILD"]
    D --> E["Clone_AUR_Repo"]
    E --> F["Copy_PKGBUILD"]
    F --> G["makepkg_printsrcinfo"]
    G --> H["Git_Commit_Push_AUR"]
```
Sources: `packaging/PKGBUILD:1-24`, `aur.sh:1-212`, `memo/workflow-aur.md:1-144`

---

## 4. Windows & macOS Build Assets (`build/`)

Cross-platform compilation relies on static assets located in the `build/` directory:
- **Windows Executable & 7z**: Compiled with `x86_64-w64-mingw32-gcc`, producing `GlideFTP.exe` [make.sh:66-95]() and packed into `.7z` archives alongside raw executable distributions [create-archive.sh:26-33]().
- **Application Icons**: Source graphics (`build/appicon.png`) are processed via ImageMagick during Windows builds to generate multi-resolution ICO files (`build/windows/icon.ico`) containing 16x16 up to 256x256 layers [make.sh:75-86]().

Sources: `make.sh:66-95`, `create-archive.sh:26-33`

---
