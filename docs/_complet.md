# Page: Overview

# Overview

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [README.md](README.md)
- [create-archive.sh](create-archive.sh)
- [frontend/src/components/SiteManager.svelte](frontend/src/components/SiteManager.svelte)
- [issues-to-github.txt](issues-to-github.txt)

</details>



GlideFTP is a cross-platform desktop FTP and SFTP client architected around a high-performance Go backend, the Wails v2 application framework, and a reactive Svelte frontend [README.md:27](). Designed primarily for Windows and Linux environments [CLAUDE.md:7](), the application provides native execution speeds, robust credential management via system keyrings, multi-threaded transfer queues, and a dual-pane file management interface.

The purpose of this wiki page is to provide a high-level technical summary of GlideFTP's architecture, key capabilities, and system structure. For detailed installation and build instructions, see [Getting Started & Build Setup](#1.1). For an in-depth breakdown of backend-frontend communication and IPC bindings, see [Architecture & Wails Bridge](#1.2).

Sources: [CLAUDE.md:7](), [README.md:27]()

---

## High-Level Architecture & Tech Stack

GlideFTP employs a decoupled architecture where the user interface runs inside a native web view rendered by Wails v2, communicating asynchronously with a Go-based core engine via auto-generated JavaScript bindings. 

```mermaid
graph TD
    subgraph Frontend["Svelte Frontend (frontend/src/)"]
        UI["App.svelte & Components"]
        Stores["Stores (connection.js, transfers.js)"]
        Bindings["Wails JS Bindings (wailsjs/go/main/App.js)"]
    end

    subgraph WailsBridge["Wails v2 IPC Bridge"]
        IPC["JSON-RPC / Method Dispatcher"]
    end

    subgraph Backend["Go Backend Core (internal/)"]
        App["App Struct (app.go, app_*.go)"]
        ConnMgr["Connection Manager (internal/connection/)"]
        TransPool["Transfer Queue (internal/transfer/)"]
        Vault["Vault & Keyring (internal/vault/, internal/keyring/)"]
        Sites["Site Persistence (internal/sites/)"]
    end

    UI --> Stores
    Stores --> Bindings
    Bindings --> IPC
    IPC --> App
    App --> ConnMgr
    App --> TransPool
    App --> Vault
    App --> Sites
```
*Figure 1: High-level architectural mapping between the Svelte frontend, Wails v2 IPC bridge, and Go backend subsystems.*

Sources: [CLAUDE.md:7](), [README.md:27](), [frontend/src/components/SiteManager.svelte:4]()

---

## Key Capabilities & Subsystems

GlideFTP integrates multiple subsystems to handle secure network file transfers, local and remote filesystem interactions, and asynchronous background tasks:

- **Connection Management**: Supports concurrent multi-tab server sessions with dedicated control connections, keepalive pings, and SSH key authentication (including PuTTY `.ppk` formats) [README.md:31-32,54]().
- **Transfer Queue & Resumption**: Worker-pool execution engine supporting byte-offset resume capabilities for both FTP (`APPE`/`REST`) and SFTP protocols [README.md:37]().
- **Security & Vault**: Dual-mode credential protection utilizing OS system keyrings or an Argon2id + AES-256-GCM master password vault [README.md:46]().
- **Dual-Pane File Browser**: Local and remote file trees featuring tree views, drag-and-drop operations, intra-panel copy/cut/paste, and sync-browsing utilities [README.md:36-38]().

Sources: [README.md:31-54]()

---

## Request & Execution Lifecycle

The following diagram illustrates how user actions in the Svelte interface invoke exposed Go methods via the Wails bridge and dispatch tasks across backend components:

```mermaid
sequenceDiagram
    participant User as "User Interface"
    participant Svelte as "Svelte Component (SiteManager.svelte)"
    participant Wails as "Wails Bridge (App.js)"
    participant GoApp as "Go Backend (app.go)"
    participant Subsystem as "Backend Subsystem (internal/connection/)"

    User->>Svelte: "Trigger action (e.g. TestConnection)"
    Svelte->>Wails: "Call TestConnection(config)"
    Wails->>GoApp: "Dispatch IPC call to App.TestConnection()"
    GoApp->>Subsystem: "Execute protocol test"
    Subsystem-->>GoApp: "Return connection result"
    GoApp-->>Wails: "Return JSON/error response"
    Wails-->>Svelte: "Resolve Promise / Update store"
    Svelte-->>User: "Render success/error state"
```
*Figure 2: Sequence flow for backend requests dispatched from Svelte components through Wails bindings.*

Sources: [frontend/src/components/SiteManager.svelte:4-89]()

---

## Related Documentation

For further technical details, consult the following child pages:
- **[Getting Started & Build Setup](#1.1)** — Prerequisites (`go.mod`, `frontend/package.json`), entrypoints (`main.go`), build scripts (`make.sh`), and local execution [CLAUDE.md:1-83]().
- **[Architecture & Wails Bridge](#1.2)** — Go `App` struct organization (`app.go`, `app_*.go`), auto-generated TypeScript bindings (`App.d.ts`), and runtime event channels [frontend/src/components/SiteManager.svelte:4]().

Sources: [CLAUDE.md:1-83](), [frontend/src/components/SiteManager.svelte:4]()

---

# Page: Getting Started & Build Setup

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

# Page: Architecture & Wails Bridge

# Architecture & Wails Bridge

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [app.go](app.go)
- [frontend/wailsjs/go/main/App.d.ts](frontend/wailsjs/go/main/App.d.ts)
- [frontend/wailsjs/go/main/App.js](frontend/wailsjs/go/main/App.js)
- [frontend/wailsjs/go/models.ts](frontend/wailsjs/go/models.ts)

</details>



This page details the architectural design of GlideFTP, focusing on how the Go backend (`App` struct and modularized `app_*.go` source files) exposes functionality to the Svelte frontend. It covers Wails v2 auto-generated bridge bindings (`App.js`, `App.d.ts`, `models.ts`) and bidirectional runtime event channels.

---

## 1. The Go `App` Struct and Modular Backend Layout

The core backend orchestrator is the `App` struct defined in `app.go`. Rather than keeping all application logic in a single file, GlideFTP partitions backend handlers across multiple files prefixed with `app_*.go` (e.g., `app_security.go`, `app_preview.go`, `app_dirsize.go`). 

The `App` struct manages application-level states such as active connection managers, transfer queues, site repositories, vaults, and background job contexts:

```go
type App struct {
	ctx         context.Context
	connMgr     *connection.Manager
	queue       *transfer.Queue
	siteMgr     s.Manager // and others...
}
```
*Defined in `app.go` [app.go:29-68]().*

When the Wails application starts via `startup(ctx)` [app.go:84-120](), the backend initializes worker queues, sets up speed limits, hooks up event emitters, and binds connection loss listeners [app.go:86-106](). Application shutdown cleanly flushes states and terminates background routines via `shutdown(ctx)` [app.go:132-140]().

Sources: `app.go` [app.go:1-140]()

---

## 2. Wails v2 Auto-Generated Bindings & Type Bridge

Wails v2 inspects public methods on the `App` struct during build time to generate JavaScript and TypeScript bridge code. This removes the need for manual IPC wrappers, allowing the Svelte frontend to invoke Go functions as native promises.

### Binding Artifacts
- **`App.js`**: Exposes proxy functions wrapping `window['go']['main']['App'][methodName]()` [frontend/wailsjs/go/main/App.js:1-15]().
- **`App.d.ts`**: Provides strict TypeScript signatures for all exported Go methods, referencing shared models [frontend/wailsjs/go/main/App.d.ts:1-25]().
- **`models.ts`**: Replicates Go structs (`connection.Config`, `fs.FileEntry`, `sites.Site`, etc.) into TypeScript classes with static deserialization helpers (`createFrom`) [frontend/wailsjs/go/models.ts:1-95]().

```
┌─────────────────────────┐         Wails v2 Binding Gen         ┌──────────────────────────┐
| Go Backend Methods      | ───────────────────────────────────> | frontend/wailsjs/go/     |
| (App struct in app.go)  |                                      |   ├── App.js             |
└─────────────────────────┘                                      |   ├── App.d.ts           |
             │                                                   |   └── models.ts          |
             │ runtime.EventsEmit(...)                           └──────────────────────────┘
             ▼                                                                │
┌─────────────────────────┐                                                   │ imported by Svelte
| Wails Event Dispatcher  | ──────────────────────────────────────────────────┘ components
└─────────────────────────┘
```
*Figure 1: Go-to-Frontend Binding and Event Architecture*

Sources: `frontend/wailsjs/go/main/App.js` [frontend/wailsjs/go/main/App.js:1-419](), `frontend/wailsjs/go/main/App.d.ts` [frontend/wailsjs/go/main/App.d.ts:1-217](), `frontend/wailsjs/go/models.ts` [frontend/wailsjs/go/models.ts:1-245]()

---

## 3. Runtime Event Channels and Asynchronous Push Flow

While standard RPC requests flow from Svelte to Go via `App.js`, asynchronous state changes flow from Go to Svelte via Wails runtime event emitters (`runtime.EventsEmit`).

### Key Event Channels
- **`connection:lost`**: Fired when a managed connection drops unexpectedly, carrying connection metadata [app.go:102-106]().
- **`cmdlog:lines`**: Pushes real-time raw protocol log lines to the Journal tab [app.go:107-110]().
- **Transfer Progress**: Dispatched by the transfer queue worker pool to update UI progress bars.

```
┌─────────────────────────────────┐
| Natural Language:               |
| "Go backend notifies frontend   |
|  that a connection dropped"     |
└─────────────────────────────────┘
                 │
                 ▼ maps to
┌─────────────────────────────────┐
| Code Entity Space:              |
| a.connMgr.SetOnConnectionLost(  |
|   func(id, host string) {       |
|     runtime.EventsEmit(ctx,     |
|       "connection:lost",        |
|       map[string]string{...})   |
|   }                             |
)                                 |
└─────────────────────────────────┘
```
*Figure 2: Natural Language to Code Entity Mapping for Event Dispatches*

Sources: `app.go` [app.go:84-110]()

---

## 4. Initialization and Lifecycle Management

The bootstrap sequence coordinates configuration loading, secure keyring detection, and window sizing.

```
┌─────────────────────────────────┐
| Natural Language:               |
| "Application Bootstrap &        |
|  Startup Sequence"              |
└─────────────────────────────────┘
                 │
                 ▼ maps to
┌─────────────────────────────────┐
| Code Entity Space:              |
| NewApp()                        |
|   ├── settings.Load()           |
|   └── keyring.NewManager()      |
| startup(ctx)                    |
|   ├── transfer.NewQueue(...)    |
|   ├── connMgr.SetOnConnLost(...)│
|   └── connection.SetLogSink(...)│
└─────────────────────────────────┘
```
*Figure 3: Initialization Flow Code Entities*

Sources: `app.go` [app.go:70-120]()

---

# Page: Core Backend Subsystems

# Core Backend Subsystems

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [app.go](app.go)

</details>



## Purpose and Scope

This page provides a high-level overview of GlideFTP's Go backend architecture, centered around the root `App` struct (`app.go`) and the modular subsystems housed under the `internal/` directory. The backend coordinates multi-threaded FTP/SFTP networking, concurrent asynchronous file transfers, local and remote filesystem interactions, and real-time state synchronization with the Svelte frontend via Wails v2 bindings. 

Because this is a parent page, detailed implementation specifics are delegated to dedicated child pages covering connection management, transfer execution, and filesystem operations.

Sources:
- `app.go:29-82`

---

## Backend Architecture Overview

The backend is anchored by the `App` struct defined in `app.go`, which acts as the central orchestrator and dependency injection container for the application runtime [app.go:29-68]. During application startup (`startup`), the Go runtime wires up core subsystem managers—including `connection.Manager`, `transfer.Queue`, `sites.Manager`, `vault`, and `searchindex`—and binds event emitters to push real-time updates across the Wails bridge [app.go:84-120].

```mermaid
graph TD
    subgraph "Wails Frontend"
        UI["Svelte UI & Wails Bindings"]
    end
    subgraph "Core App Orchestrator (app.go)"
        AppStruct["App Struct"]
    end
    subgraph "Backend Subsystems (internal/)"
        ConnMgr["connection.Manager"]
        Queue["transfer.Queue"]
        FsLocal["internal/fs (local.go)"]
        Vault["internal/vault & keyring"]
    end
    UI --> AppStruct
    AppStruct --> ConnMgr
    AppStruct --> Queue
    AppStruct --> FsLocal
    AppStruct --> Vault
```
*Figure 1: High-level relationship between the Wails frontend, the central `App` orchestrator, and core backend subsystems.*

Sources:
- `app.go:29-120`

---

## 2.1 Connection Management & Protocols

The connection subsystem manages remote server sessions, supporting multi-tab active switching, background keepalive loops, and distinct connection profiles for FTP and SFTP protocols. Handled primarily through `connection.Manager`, each active session maintains thread isolation with dedicated control connections and protocol-specific clients (`FTPClient` and `SFTPClient`).

For deep technical details on session pinning, PuTTY (`.ppk`) private key parsing, thread safety, and the real-time Command Log journal (`cmdlog:lines`), see [Connection Management & Protocols](#2.1).

Sources:
- `app.go:31`
- `app.go:102-110`

---

## 2.2 Transfer Queue & Resumption

Transfer orchestration is managed by `transfer.Queue` [app.go:32], which runs a worker-pool model capable of concurrency-limited file uploads and downloads. Transfers are pinned to specific session identifiers (`ConnID`) via a custom resolver to ensure jobs execute on their originating connection rather than an arbitrary active tab [app.go:91-97]. 

The subsystem handles byte-offset resumption (using FTP `APPE`/`REST` and SFTP `OpenFile`/`Seek`), state persistence to disk (`queue.json`), and graceful recovery of interrupted jobs across application restarts [app.go:98-101, 133-134].

For details on worker execution pools, byte-offset resume logic, and post-queue triggers, see [Transfer Queue & Resumption](#2.2).

Sources:
- `app.go:32`
- `app.go:91-101`
- `app.go:133-134`

---

## 2.3 Local & Remote Filesystem Operations

Filesystem interactions span local disk operations via `internal/fs/local.go` and remote protocol-agnostic directory traversals. The backend provides helper utilities for OS-specific places, file recycling/trash handling, asynchronous directory size calculations (`app_dirsize.go`), and search indexing (`searchindex.Manager`). Additionally, the `openfile` watcher tracks files opened with default external applications [app.go:44].

For details on local filesystem abstractions, search indexers, quick previews, and opened-file watchers, see [Local & Remote Filesystem Operations](#2.3).

Sources:
- `app.go:16`
- `app.go:43-65`
- `app.go:112-113`

---

## Subsystem Interaction Flow

The following diagram illustrates how user actions in the frontend flow through `App` method handlers to coordinate connections, execute queued transfers, and interact with the filesystem:

```mermaid
sequenceDiagram
    participant UI as "Svelte Frontend"
    participant App as "App (app.go)"
    participant CM as "connection.Manager"
    participant TQ as "transfer.Queue"
    participant FS as "internal/fs (local.go)"

    UI->>App: "ConnectToSite(siteID)"
    App->>CM: "Connect()"
    CM-->>App: "Client Connected (ConnID)"
    
    UI->>App: "QueueTransfer(src, dst, ConnID)"
    App->>TQ: "AddJob(src, dst, resolver)"
    TQ->>CM: "ClientByID(ConnID)"
    TQ->>FS: "Read/Write Chunks"
    TQ-->>UI: "EventsEmit(transfer:progress)"
```
*Figure 2: Execution flow mapping frontend requests through `App` handlers to `connection.Manager`, `transfer.Queue`, and local filesystem modules.*

Sources:
- `app.go:31-32`
- `app.go:84-106`

---

# Page: Connection Management & Protocols

# Connection Management & Protocols

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [internal/connection/cmdlog.go](internal/connection/cmdlog.go)
- [internal/connection/cmdlog_test.go](internal/connection/cmdlog_test.go)
- [internal/connection/ftp.go](internal/connection/ftp.go)
- [internal/connection/manager.go](internal/connection/manager.go)
- [internal/connection/ppk.go](internal/connection/ppk.go)
- [internal/connection/sftp.go](internal/connection/sftp.go)
- [internal/connection/types.go](internal/connection/types.go)

</details>



This page covers the core connection and communication subsystem of GlideFTP, located under `internal/connection/`. It details multi-tab remote connection management (`Manager`), protocol-specific client thread isolation (`FTPClient`), secure shell file transfer handling (`SFTPClient`), PuTTY private key (`.ppk`) parsing, and the real-time wire-level Command Log journal.

---

## 1. Connection Manager & Multi-Tab Sessions

The `Manager` struct in `internal/connection/manager.go:29-35` coordinates multiple concurrent remote server connections. It maintains a slice of active connection entries (`connEntry`, `internal/connection/manager.go:21-27`), tracks the active session via `activeID`, and ensures thread-safe switching, connection replacement, and background keepalive monitoring.

Each session entry links a unique UUID identifier to a `Client` interface (`internal/connection/types.go:59-75`), configuration (`Config`), and current working directory (`cwd`).

```mermaid
graph TD
    subgraph "Go Entity Space"
        M["Manager (internal/connection/manager.go)"] -->|"conns []*connEntry"| CE["connEntry (internal/connection/manager.go)"]
        CE -->|"client"| CLI["Client Interface (internal/connection/types.go)"]
        CLI -->|"FTP"| FTP["FTPClient (internal/connection/ftp.go)"]
        CLI -->|"SFTP"| SFTP["SFTPClient (internal/connection/sftp.go)"]
        M -->|"startKeepalive"| KA["Ticker (60s) Loop"]
        KA -->|"Keepalive()"| CLI
    end
```
*Figure 1: `Manager` and connection entry architecture.*

### Key Operations & Functions
* **`NewManager()`**: Initializes an empty connection manager [internal/connection/manager.go:37-39]().
* **`Connect()`**: Replaces the currently active connection with a newly established one while leaving other background connections open [internal/connection/manager.go:79-114]().
* **`ConnectNew()`**: Establishes a new connection alongside existing ones, automatically switching the active tab to the new session [internal/connection/manager.go:118-142]().
* **`SwitchTo(id)`**: Switches the active session context without re-establishing network connections [internal/connection/manager.go:283-293]().
* **Keepalive Loop**: Runs a background goroutine via `startKeepalive` [internal/connection/manager.go:186-230]() that pings the remote server every 60 seconds. If `Client.Keepalive()` fails, the session is pruned and the `onLost` callback is triggered [internal/connection/manager.go:210-226]().

Sources: `internal/connection/manager.go:1-294`, `internal/connection/types.go:59-75`

---

## 2. FTP Protocol Client & Thread Isolation

The `FTPClient` struct (`internal/connection/ftp.go:20-25`) implements the `Client` interface for FTP and FTPS protocols using `github.com/jlaffaye/ftp`. It guarantees thread safety via `sync.Mutex` (`c.mu`) protecting the underlying control connection (`c.conn`).

```mermaid
graph TD
    subgraph "FTPClient Execution Flow"
        OP["Client Operation ListDir/Delete"] --> MUTEX["c.mu sync.Mutex"]
        MUTEX --> EXEC["Run on c.conn"]
        EXEC -->|Error Check| CONN_LOST{"isConnLost()?"}
        CONN_LOST -->|Yes| RECONN["reconnectLocked()"]
        RECONN --> RETRY["Retry Operation on New c.conn"]
        CONN_LOST -->|No| DONE["Return Result"]
    end
```
*Figure 2: `FTPClient` control loop and automatic reconnection mechanism.*

### Thread Isolation and Robustness Features
* **Dedicated Control Connection**: The primary connection receives an inactivity deadline via `idleTimeoutConn` (`internal/connection/ftp.go:113-126`), preventing stalled commands from blocking `c.mu` indefinitely [internal/connection/ftp.go:51-55]().
* **Automatic Reconnection (`control`)**: When an operation fails due to network termination or server timeout (`isConnLost`, `internal/connection/ftp.go:147-171`), `control()` automatically executes `reconnectLocked()` and retries the command once [internal/connection/ftp.go:194-211]().
* **Non-Blocking Watchdog Bypass**: `FTPClient.BoundedIO()` returns `true`, informing the manager that operations are bounded by connection deadlines [internal/connection/ftp.go:130]().

Sources: `internal/connection/ftp.go:1-215`

---

## 3. SFTP Protocol Client & Authentication

The `SFTPClient` struct (`internal/connection/sftp.go:18-23`) manages Secure Shell (SSH) and SFTP sessions using `golang.org/x/crypto/ssh` and `github.com/pkg/sftp`.

### Authentication and Connection Flow
* **Authentication Methods**: `buildAuthMethods()` (`internal/connection/sftp.go:105-152`) constructs SSH auth strategies depending on `AuthType`:
  * `AuthSSHKey`: Loads PEM or PuTTY `.ppk` private keys with optional passphrases [internal/connection/sftp.go:109-129](). Also probes the local SSH agent via `SSH_AUTH_SOCK` [internal/connection/sftp.go:131-136]().
  * `AuthInteractive`: Handles keyboard-interactive prompts [internal/connection/sftp.go:138-146]().
  * `AuthPassword`: Falls back to standard password authentication [internal/connection/sftp.go:148]().
* **Host Key Verification**: Logs host key fingerprints via `gossh.ClientConfig.HostKeyCallback` [internal/connection/sftp.go:75-78]().
* **Keepalive**: Sends OpenSSH keepalive packets (`keepalive@openssh.com`) using `c.ssh.SendRequest` [internal/connection/sftp.go:156-162]().

Sources: `internal/connection/sftp.go:1-253`

---

## 4. PuTTY Private Key (`.ppk`) Parsing

GlideFTP includes a native parser for PuTTY `.ppk` private key files in `internal/connection/ppk.go`, eliminating external binary dependencies for legacy key formats.

```mermaid
graph TD
    subgraph "PPK Parsing Pipeline"
        DATA["Raw .ppk File Bytes"] --> CHECK["isPPKFile()"]
        CHECK -->|Valid Header| DECODE["decodePPK()"]
        DECODE --> V_CHECK{Check Encryption}
        V_CHECK -->|"encryption == none"| TYPE_CHECK{Check Key Type}
        TYPE_CHECK -->|"ssh-rsa"| RSA["buildRSASigner()"]
        TYPE_CHECK -->|"ssh-ed25519"| ED["buildEd25519Signer()"]
        RSA --> SIGNER["gossh.Signer"]
        ED --> SIGNER
    end
```
*Figure 3: PuTTY key decoding and SSH signer construction.*

### Parsing Implementation Details
* **Format Detection**: `isPPKFile()` verifies the `"PuTTY-User-Key-File-"` header prefix [internal/connection/ppk.go:16-23]().
* **Blob Decoding**: `decodePPK()` parses key metadata fields (`Encryption`, `Public-Lines`, `Private-Lines`) and decodes Base64 blocks into binary blobs [internal/connection/ppk.go:62-146]().
* **SSH Wire Reader**: `sshWire` decodes big-endian length-prefixed fields (`mpint`, strings, byte arrays) to reconstruct standard `rsa.PrivateKey` and `ed25519.PrivateKey` structures [internal/connection/ppk.go:149-236]().

Sources: `internal/connection/ppk.go:1-244`

---

## 5. Command Log Journal

The Command Log subsystem (`internal/connection/cmdlog.go`) records wire traffic exchanged with remote servers, exposing it in real-time to the frontend "Journal" tab.

### Core Log Components
* **`LogLine` Struct**: Represents a single logged event with sequence numbering, Unix millisecond timestamps, connection ID, host tag, and `Kind` (`cmd`, `reply`, `error`, `info`) [internal/connection/cmdlog.go:19-31]().
* **`ftpWire` Interceptor**: Implements `io.Writer` via `DialWithDebugOutput` to capture raw FTP control byte streams [internal/connection/cmdlog.go:201-207](). It parses multi-line replies (`NNN-` to `NNN`), identifies data listing phases, and automatically masks sensitive credentials (`PASS`, `ACCT`) via `maskFTPCommand` [internal/connection/cmdlog.go:225-262]().
* **`sessionLog` & Batch Flushing**: Buffers lines per session. `quietCopy()` allows search workers and batch operations to keep lines in memory and discard them on success, publishing them only if an operation fails [internal/connection/cmdlog.go:79-102](). Bursts are throttled and flushed in batches using a 200ms timer (`logFlushDelay`) [internal/connection/cmdlog.go:41-77]().

Sources: `internal/connection/cmdlog.go:1-297`, `internal/connection/cmdlog_test.go:1-94`

---

# Page: Transfer Queue & Resumption

# Transfer Queue & Resumption

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [frontend/src/components/TransferQueue.svelte](frontend/src/components/TransferQueue.svelte)
- [frontend/src/stores/transfers.js](frontend/src/stores/transfers.js)
- [internal/transfer/queue.go](internal/transfer/queue.go)
- [issues-to-github.txt](issues-to-github.txt)

</details>



## Purpose and Scope
This page documents the internal architecture of GlideFTP's asynchronous transfer subsystem. It details worker-pool transfer execution managed by `internal/transfer/queue.go`, session pinning via connection identifiers (`ConnID`), byte-offset resumption strategies for FTP (`APPE`/`REST`) and SFTP (`OpenFile`/`Seek`), queue persistence mechanisms (`queue.json`), and post-queue event lifecycles tied to the Svelte frontend (`frontend/src/stores/transfers.js` and `frontend/src/components/TransferQueue.svelte`).

Sources: `internal/transfer/queue.go`, `frontend/src/stores/transfers.js`, `frontend/src/components/TransferQueue.svelte`

---

## 1. Worker-Pool Transfer Execution & Architecture
GlideFTP executes concurrent uploads and downloads through a buffered semaphore channel inside `internal/transfer/queue.go`. The core `Queue` struct maintains a worker pool bounded by a configurable concurrency limit (`workers` and `sem`) [internal/transfer/queue.go:91-110]().

When jobs are submitted via `Queue.Add` [internal/transfer/queue.go:135-139]() or generated via recursive directory walkers using `Queue.AddForGeneration` [internal/transfer/queue.go:152-154](), they are appended to the internal `jobs` slice under a mutex lock (`q.mu`), marked as `StatusPending`, and dispatched asynchronously to goroutines [internal/transfer/queue.go:156-186]().

```mermaid
graph TD
    subgraph "Queue Submission"
        A["Queue.Add"] --> B["Queue.add"]
        C["Queue.AddForGeneration"] --> B
    end
    subgraph "Worker Concurrency Control"
        B --> D["Queue.run"]
        D --> E["sem <- struct{}{}"]
        E --> F["Check Job Status"]
        F --> G["Executor.UploadFrom / DownloadFrom"]
    end
    style A fill:none,stroke:#000,stroke-width:2px
    style G fill:none,stroke:#000,stroke-width:2px
```
*Figure 1: Queue Worker-Pool Execution Architecture mapping natural submission entrypoints to `Queue.run` and semaphore management.*

Sources: `internal/transfer/queue.go:91-212`

---

## 2. Session Pinning (`ConnID`) and Resolution
To ensure data integrity and avoid cross-session data leaks, each transfer `Job` is bound to a specific connection instance via its `ConnID` and server `Account` key (`protocol://user@host:port`) [internal/transfer/queue.go:32-43](). 

When a worker executes a job, it resolves the target connection's active transport client through the `Resolver` function signature (`func(connID string) Executor`) [internal/transfer/queue.go:84-86](). If the connection has been terminated or closed, the `Resolver` returns `nil`, triggering an `ErrConnectionClosed` (`connection_closed`) status [internal/transfer/queue.go:87-89]().

```mermaid
graph TD
    subgraph "Execution Context"
        J["Job struct (ConnID, Account)"] --> R["Queue.resolve(ConnID)"]
    end
    subgraph "Transport Layer"
        R -->|Active| E["Executor Interface (UploadFrom / DownloadFrom)"]
        R -->|Closed| C["ErrConnectionClosed"]
    end
    style J fill:none,stroke:#000,stroke-width:2px
    style E fill:none,stroke:#000,stroke-width:2px
```
*Figure 2: Mapping `Job` execution through `Queue.resolve` to the `Executor` interface using `ConnID` session pinning.*

Sources: `internal/transfer/queue.go:32-90`, `internal/transfer/queue.go:123-127`

---

## 3. Byte-Offset Resume & Protocol Handling
Resumption relies on validating source modification times (`SrcModTime`) and file sizes against partial destinations. 

- **FTP Resumption**: Utilizes standard FTP restart commands (`REST`) combined with append operations (`APPE`) or offset-adjusted data storage. When `Job.Resume` is true and `BytesDone > 0`, GlideFTP queries the remote file size or sets an explicit transfer offset.
- **SFTP Resumption**: Leverages `sftp.Client.OpenFile` with write flags combined with `Seek` offsets to append data directly to the existing partial file on the remote or local disk.

If a file changes on disk or mod-times mismatch prior to a restart without explicit resume flags, the transfer restarts from zero to prevent data corruption.

Sources: `internal/transfer/queue.go:51-66`, `internal/transfer/queue.go:135-139`

---

## 4. Queue Persistence (`queue.json`)
Unfinished jobs (pending, running, or paused) are serialized and persisted to disk in `queue.json` to allow session restoration across application restarts. 

- **Dirty Flags**: The `Queue` tracks modifications using the `dirty` boolean flag [internal/transfer/queue.go:107-108]().
- **Save Mutual Exclusion**: A dedicated mutex (`saveMu`) serializes persistence writes to avoid race conditions between periodic background flushes and application shutdown hooks [internal/transfer/queue.go:109]().

Sources: `internal/transfer/queue.go:105-110`

---

## 5. Post-Queue Actions, Notifications, and Frontend Bindings
The Go backend communicates transfer progress and state changes to the Svelte frontend via Wails runtime event channels (`transfer:added`, `transfer:update`, `transfer:progress`, `transfer:stopped`, `transfer:requeued`) [frontend/src/stores/transfers.js:58-113]().

The frontend store (`frontend/src/stores/transfers.js`) watches transfer lists to track batch draining. Once all active jobs complete, `queueFinished()` plays notification sounds, displays completion bubbles, and triggers configured post-queue actions (such as closing the app or executing custom scripts) [frontend/src/stores/transfers.js:30-48]().

```mermaid
graph TD
    subgraph "Go Backend"
        Q["Queue Execution"] -->|Wails Event| E["transfer:update / transfer:progress"]
    end
    subgraph "Svelte Frontend"
        E --> S["transfers store (frontend/src/stores/transfers.js)"]
        S --> UI["TransferQueue.svelte Component"]
        S --> QF["queueFinished() Batch Check"]
    end
    style Q fill:none,stroke:#000,stroke-width:2px
    style UI fill:none,stroke:#000,stroke-width:2px
```
*Figure 3: Event-driven data flow from Go transfer workers to Svelte stores and UI components.*

Sources: `frontend/src/stores/transfers.js:1-113`, `frontend/src/components/TransferQueue.svelte:1-170`

---

# Page: Local & Remote Filesystem Operations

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

# Page: Security, Credentials & Site Management

# Security, Credentials & Site Management

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [README.md](README.md)
- [create-archive.sh](create-archive.sh)
- [frontend/src/components/SiteManager.svelte](frontend/src/components/SiteManager.svelte)

</details>



## Purpose and Scope

GlideFTP implements a robust, defense-in-depth security model designed to safeguard sensitive user credentials, SSH keys, saved server configurations, and master passphrases. The security architecture bridges the Go backend—handling OS keychain bindings, cryptographic operations, and site serialization—with the Svelte frontend, which provides interactive modal interfaces, auto-lock timers, and credential prompting.

This parent page provides a high-level overview of GlideFTP's credential protection model, encryption-at-rest mechanisms, and saved server management. For comprehensive technical details, implementation specifics, and data flows, refer to the following child pages:
- **Vault, Master Password & System Keyring**: [Vault, Master Password & System Keyring](#3.1)
- **Site Manager & Encrypted Exports**: [Site Manager & Encrypted Exports](#3.2)

```mermaid
graph TD
    subgraph "Frontend UI Space"
        SM["SiteManager.svelte"]
        LS["LockScreen.svelte"]
    end
    subgraph "Go Backend Binding Space"
        AS["app_security.go"]
        AF["app_favorites.go"]
    end
    subgraph "Core Internal Packages"
        V["internal/vault"]
        K["internal/keyring"]
        S["internal/sites/sites.go"]
        C["internal/crypto/crypto.go"]
        F["internal/favorites/favorites.go"]
    end
    SM --> AS
    LS --> AS
    AS --> V
    AS --> K
    SM --> S
    SM --> C
    SM --> AF
    AF --> F
```
*Sources: [frontend/src/components/SiteManager.svelte:4-10](), [internal/sites/sites.go:1-20]()*, [internal/crypto/crypto.go:1-15]()*

---

## Credential Protection & Vault Architecture

GlideFTP provides dual modes for protecting stored credentials (passwords and sensitive tokens): **Mode A** (a secure master password protected by Argon2id key derivation and AES-256-GCM encryption) and **Mode B** (built-in obfuscation for lightweight environments). These mechanisms rely on OS-level secret stores via `internal/keyring` and internal vault serialization via `internal/vault`, exposed to the Svelte layer through binding APIs defined in `app_security.go`.

When users leave the application unattended, auto-lock timers trigger the `LockScreen.svelte` overlay, demanding re-authentication before sensitive operations or site connections can proceed.

```mermaid
graph TD
    subgraph "UI Component Space"
        LS_UI["LockScreen.svelte"]
        SM_UI["SiteManager.svelte"]
    end
    subgraph "Backend Bridge Space"
        BIND["app_security.go"]
    end
    subgraph "Backend Crypto & Keyring Space"
        VLT["internal/vault"]
        KR["internal/keyring"]
    end
    LS_UI --> BIND
    SM_UI --> BIND
    BIND --> VLT
    BIND --> KR
```
*Sources: [frontend/src/components/SiteManager.svelte:27-30](), [internal/vault](), [internal/keyring]()*

For deep architectural details on encryption primitives, key derivation functions, auto-lock state machines, and keyring integration, see [Vault, Master Password & System Keyring](#3.1).

---

## Site Management, Favorites & Encrypted Exports

Saved servers, connection parameters, and metadata are managed persistently via `internal/sites/sites.go`. Users can organize their infrastructure using per-site favorites (`internal/favorites/favorites.go`, bound via `app_favorites.go`), reorder entries, duplicate configurations, and execute real-time connection checks directly from the user interface.

To support secure configuration backups and cross-machine portability, GlideFTP implements an encrypted export/import format (`.gfe`) powered by `internal/crypto/crypto.go`. Users can export selected profiles or complete server inventories protected by a custom passphrase.

```mermaid
graph TD
    subgraph "Frontend Interface Space"
        SM_CMP["SiteManager.svelte"]
    end
    subgraph "Backend Bridge Space"
        AF_GO["app_favorites.go"]
    end
    subgraph "Storage and Crypto Space"
        SITES_GO["internal/sites/sites.go"]
        CRYPTO_GO["internal/crypto/crypto.go"]
        FAV_GO["internal/favorites/favorites.go"]
    end
    SM_CMP --> SITES_GO
    SM_CMP --> CRYPTO_GO
    SM_CMP --> AF_GO
    AF_GO --> FAV_GO
```
*Sources: [frontend/src/components/SiteManager.svelte:4-10](), [internal/sites/sites.go:1-25](), [internal/crypto/crypto.go:1-20](), [internal/favorites/favorites.go:1-15]()*, [app_favorites.go:1-13]()*

For full technical specifications on JSON site serialization, `.gfe` encryption structures, connection testing routines, and UI workflows, see [Site Manager & Encrypted Exports](#3.2).

---

# Page: Vault, Master Password & System Keyring

# Vault, Master Password & System Keyring

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [app_security.go](app_security.go)
- [frontend/src/components/LockScreen.svelte](frontend/src/components/LockScreen.svelte)
- [frontend/src/stores/security.js](frontend/src/stores/security.js)
- [internal/keyring/keyring.go](internal/keyring/keyring.go)
- [issues-to-github.txt](issues-to-github.txt)

</details>



This page details GlideFTP's credential protection model implemented under `internal/vault` [app_security.go:7-7]() and `internal/keyring` [internal/keyring/keyring.go:1-44](). It covers Mode A (Argon2id key derivation combined with AES-256-GCM encryption under a master password), Mode B (built-in fallback obfuscation when no master password is set), inactivity auto-lock timers, Wails bindings exposed through `app_security.go` [app_security.go:1-94](), and the frontend `LockScreen.svelte` component [frontend/src/components/LockScreen.svelte:1-169]().

---

## 1. Credential Protection Architecture: Vault & System Keyring

GlideFTP stores sensitive site credentials (such as FTP and SFTP passwords) using a dual-mode protection architecture. Depending on whether a user has configured a master password, the application switches between **Mode A** and **Mode B** for local persistence, optionally interfacing with operating system keyrings (`internal/keyring/keyring.go`) where available [internal/keyring/keyring.go:17-21]().

* **Mode A (Master Password Enabled)**: Credentials are encrypted at rest using AES-256-GCM. The encryption key is derived from the user's master password using **Argon2id** (utilizing 64 MB of memory per derivation attempt) [app_security.go:27-28](). When locked, the derived data key is completely wiped from RAM [app_security.go:14-17](). Active transfers and open connections continue to run because they hold their own instantiated credentials in memory, but no new passwords can be read or decrypted until the master password is re-entered [app_security.go:14-17]().
* **Mode B (Master Password Disabled)**: Credentials rely on built-in obfuscation or the system credential store (via `zalando/go-keyring` under the service name `GlideFTP`) [internal/keyring/keyring.go:6-9](). If the system keyring daemon is reachable (`IsAvailable()`), site passwords are offloaded to the native OS credential vault [internal/keyring/keyring.go:17-21]().

```mermaid
graph TD
    subgraph "Backend Go Space"
      A["App.GetSecurityStatus"] --> B["vault.Manager.Status"]
      C["App.Unlock"] --> D["vault.Manager.Unlock"]
      E["App.Lock"] --> F["vault.Manager.Lock"]
      G["App.ResetMasterPassword"] --> H["vault.Manager.Reset"]
    end

    subgraph "Storage & Protection Space"
      B --> I{{"Mode A / Mode B"}}
      D --> I
      I -->|Mode A| J["Argon2id + AES-256-GCM"]
      I -->|Mode B| K["internal/keyring/keyring.go"]
    end

    Sources: app_security.go:30-94, internal/keyring/keyring.go:17-44
```

Sources: `app_security.go:30-94`, `internal/keyring/keyring.go:17-44`

---

## 2. Security Backend & Wails Bindings (`app_security.go`)

The file `app_security.go` acts as the bridge between the Wails frontend runtime and the internal vault package [app_security.go:1-94](). It manages concurrency via `unlockMu` to ensure that CPU-intensive Argon2id hashing operations do not thrash system memory or overlap [app_security.go:27-28]().

### Core Go Functions

* `GetSecurityStatus()`: Returns a `SecurityStatus` struct indicating whether security is enabled, locked, if the system keyring is available, and the minimum password length requirement (`vault.MinPasswordLen`) [app_security.go:20-38]().
* `Unlock(password string)`: Validates the master password [app_security.go:42-45](). If a wrong password is supplied, a deliberate `1s` sleep is injected (`time.Sleep(time.Second)`) to mitigate brute-force guessing attacks [app_security.go:46-48](). Upon successful unlock, entries written while the master password was disabled are normalized/re-encrypted (`a.vault.Normalize`) [app_security.go:51-54]().
* `Lock()`: Clears the session keys from memory immediately [app_security.go:57-60]().
* `EnableMasterPassword(password string)` / `DisableMasterPassword(current string)` / `ChangeMasterPassword(current, next string)`: Manage lifecycle transitions of the vault [app_security.go:62-86]().
* `ResetMasterPassword()`: Wipes all stored site passwords and disables the master password entirely, functioning as a fallback recovery path [app_security.go:88-94]().

```mermaid
sequenceDiagram
    participant FE as "LockScreen.svelte"
    participant WAILS as "App (app_security.go)"
    participant VLT as "internal/vault"

    FE->>WAILS: Unlock(password)
    activate WAILS
    WAILS->>WAILS: unlockMu.Lock()
    WAILS->>VLT: Unlock(password)
    alt Invalid Password
        VLT-->>WAILS: err == vault.ErrWrongPassword
        WAILS->>WAILS: time.Sleep(1 * time.Second)
        WAILS-->>FE: Return Error
    else Success
        VLT-->>WAILS: nil
        WAILS->>VLT: Normalize(siteIDs)
        WAILS-->>FE: Return nil (Unlocked)
    end
    deactivate WAILS

    Sources: app_security.go:42-55, frontend/src/components/LockScreen.svelte:46-60
```

Sources: `app_security.go:42-55`, `frontend/src/components/LockScreen.svelte:46-60`

---

## 3. Frontend Store & Inactivity Auto-Lock (`security.js`)

The Svelte store at `frontend/src/stores/security.js` manages the reactive state of the lock mechanism and drives inactivity timers [frontend/src/stores/security.js:1-95]().

### State Management and Event Capture

* **`security` Writable Store**: Tracks `loaded`, `enabled`, `locked`, `keyringAvailable`, and `minLength` [frontend/src/stores/security.js:10-16](). At startup, `loaded` is set to `false` so that `LockScreen` blocks rendering of the underlying UI until authentication state is resolved [frontend/src/stores/security.js:8-10]().
* **Inactivity Watcher (`startSecurityWatch`)**: Subscribes to window-level events (`mousedown`, `mouseup`, `click`, `keydown`, `wheel`, `contextmenu`, `touchstart`, `dragstart`) in the **capture phase** (`{ capture: true, passive: false }`) [frontend/src/stores/security.js:76-82](). 
* When the inactivity threshold (calculated via `autoLockMs()` using settings values for minutes/hours) is breached, the incoming user action is intercepted (`e.preventDefault()`, `e.stopImmediatePropagation()`), and `lockApp()` is invoked [frontend/src/stores/security.js:63-70]().
* A background `setInterval` runs every 10 seconds to catch sleeping or idle sessions based on elapsed timestamps (`Date.now() - lastActivity >= ms`) [frontend/src/stores/security.js:53-58,88]().

```mermaid
graph TD
    subgraph "Event Interception (security.js)"
      A["Window Event (click, keydown, etc.)"] --> B["onActivity(e)"]
      B --> C{"delayPassed()?"}
      C -->|Yes| D["e.preventDefault() & stopImmediatePropagation()"]
      D --> E["lockApp()"]
      C -->|No| F["lastActivity = Date.now()"]
    end

    Sources: frontend/src/stores/security.js:63-72
```

Sources: `frontend/src/stores/security.js:63-72`

---

## 4. Lock Screen Interface & Credential Flow (`LockScreen.svelte`)

The component `frontend/src/components/LockScreen.svelte` renders an opaque overlay (`z-index: 9000`) that completely masks the application workspace whenever `security.locked` is true [frontend/src/components/LockScreen.svelte:2-5,147-150]().

### UI Controls and Safeguards

* **Key Guarding (`guardKeys`)**: A global `keydown` event listener in the capture phase traps stray keystrokes directed at elements underneath the lock screen, forcing focus back to the password input field (`inputEl`) [frontend/src/components/LockScreen.svelte:33-44]().
* **Focus Trapping (`use:trapFocus`)**: Ensures keyboard navigation loops strictly within the lock dialog box (`role="dialog"`, `aria-modal="true"`) [frontend/src/components/LockScreen.svelte:11,90]().
* **Password Visibility Toggle**: Allows toggling the input type between `password` and `text` via an eye icon button while maintaining input focus [frontend/src/components/LockScreen.svelte:100-117]().
* **Forgot Master Password Flow**: Provides a reset path (`doReset`) that invokes `ResetMasterPassword()` to clear corrupted or forgotten vaults, accompanied by confirmation dialog steps [frontend/src/components/LockScreen.svelte:69-81,130-141]().

```mermaid
graph TD
    subgraph "LockScreen UI Flow"
      A["User types master password"] --> B["submit()"]
      B --> C{"unlockApp(password)"}
      C -->|Success| D["Clear password string & unlock UI"]
      C -->|Wrong Password| E["Catch 'wrong_password' error"]
      E --> F["Display $t('masterWrong')"]
      F --> G["Focus inputEl & reset busy state"]
    end

    Sources: frontend/src/components/LockScreen.svelte:46-60
```

Sources: `frontend/src/components/LockScreen.svelte:46-60`

---

# Page: Site Manager & Encrypted Exports

# Site Manager & Encrypted Exports

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [.claude/settings.json](.claude/settings.json)
- [README.md](README.md)
- [app_favorites.go](app_favorites.go)
- [create-archive.sh](create-archive.sh)
- [frontend/src/components/SiteManager.svelte](frontend/src/components/SiteManager.svelte)
- [frontend/src/stores/favorites.js](frontend/src/stores/favorites.js)
- [internal/crypto/crypto.go](internal/crypto/crypto.go)
- [internal/favorites/favorites.go](internal/favorites/favorites.go)
- [internal/sites/sites.go](internal/sites/sites.go)

</details>



## Purpose & Scope
This page details GlideFTP's server persistence layer (`internal/sites/sites.go`), the encrypted `.gfe` export and import architecture (`internal/crypto/crypto.go`), the frontend connection testing and authentication workflows in `SiteManager.svelte`, and the per-panel/per-site favorites management system (`internal/favorites/favorites.go`, `app_favorites.go`, and `frontend/src/stores/favorites.js`).

---

## 1. Saved Server Persistence (`internal/sites/sites.go`)
The `internal/sites` package manages saved server configurations (`Site`) and persists them to the user configuration directory.

### Data Models & Path Resolution
Saved server profiles are structured via the `Site` struct, containing connection parameters such as protocol, host, port, authentication type, and encryption settings [internal/sites/sites.go:30-43](). The persistence layer is governed by the `Manager` struct which holds an in-memory slice of sites [internal/sites/sites.go:45-47](). 

The file path is resolved via `os.UserConfigDir()` to `GlideFTP/sites.json` [internal/sites/sites.go:49-55](). When `NewManager()` is instantiated, it initializes the manager and immediately invokes `load()` to read from disk [internal/sites/sites.go:57-61]().

```
[UserConfigDir] --> ["GlideFTP/sites.json"]
                           |
                     [Manager.load()]
                           |
               [internal/sites/sites.go]
```

### Security Considerations during Persistence
To prevent credential leaks, the internal `save()` method explicitly strips plaintext passwords by setting `s.Password = ""` before serializing the site list to JSON [internal/sites/sites.go:75-94](). Passwords are instead delegated to the OS keyring (see Section 3.1). Files are written with restricted file permissions (`0600`) via `os.WriteFile()` [internal/sites/sites.go:93]().

CRUD operations (`Create`, `Update`, `Delete`, and `Reorder`) automatically trigger `save()` to maintain synchronization between memory and disk [internal/sites/sites.go:108-158](). Specifically, `Reorder()` accepts an ordered list of IDs from the frontend, ensuring that any missing IDs are preserved and appended to prevent accidental data loss [internal/sites/sites.go:134-158]().

Sources: [internal/sites/sites.go:1-167]()

---

## 2. Encrypted `.gfe` Export & Import Format (`internal/crypto/crypto.go`)
GlideFTP supports selective or bulk site exports into an encrypted binary file format with the `.gfe` extension.

### Binary Layout Specification
The `.gfe` file format follows a strict binary layout designed for authenticated encryption:
1. **Magic Header**: 4 bytes containing `"GFEX"` [internal/crypto/crypto.go:14-18]()
2. **Version**: 1 byte specifying the format version (`0x01`) [internal/crypto/crypto.go:19]()
3. **Salt**: 32 bytes of cryptographically secure random data [internal/crypto/crypto.go:20]()
4. **Nonce**: 12 bytes for AES-GCM [internal/crypto/crypto.go:21]()
5. **Ciphertext + Tag**: Variable-length encrypted payload and authentication tag [internal/crypto/crypto.go:15]()

```mermaid
graph TD
    sub:CodeEntity["internal/crypto/crypto.go"]
    sub:Format["GFE Binary Layout"]
    
    Magic["4B magic 'GFEX'"] --> Version["1B formatVersion (0x01)"]
    Version --> Salt["32B cryptographic salt"]
    Salt --> Nonce["12B AES-GCM nonce"]
    Nonce --> Ciphertext["N B ciphertext + GCM tag"]

    style sub:CodeEntity fill:none,stroke:#000,stroke-width:1px
    style sub:Format fill:none,stroke:#000,stroke-width:1px
```
Sources: [internal/crypto/crypto.go:14-28]()

### Key Derivation and Cryptographic Operations
Encryption uses **AES-256-GCM** combined with **Argon2id** key derivation [internal/crypto/crypto.go:30-31](). 
* The `DeriveKey` function (and internal `deriveKey`) executes Argon2id with OWASP-recommended parameters (`argonTime = 3`, `argonMemory = 64 * 1024`, `argonThreads = 4`, `keyLen = 32`) [internal/crypto/crypto.go:24-28, 105-114]().
* `Encrypt()` generates random salt and nonce via `crypto/rand`, derives the key, initializes `cipher.NewGCM`, and seals the payload [internal/crypto/crypto.go:32-61]().
* `Decrypt()` validates the magic header and version byte, parses salt and nonce, derives the key, and opens the GCM ciphertext [internal/crypto/crypto.go:64-98](). If the passphrase is incorrect or data is tampered with, it returns a decryption error [internal/crypto/crypto.go:94-96]().

Sources: [internal/crypto/crypto.go:1-114]()

---

## 3. Site Manager UI, Connection Testing & Auth Flows (`SiteManager.svelte`)
The Svelte component `SiteManager.svelte` acts as the frontend controller for server profiles, testing connections, and handling imports/exports.

### Connection Testing Architecture
Before saving or when explicitly requested, users can verify parameters using `TestConnection` [frontend/src/components/SiteManager.svelte:4, 68-91](). 

```mermaid
graph TD
    sub:UI["SiteManager.svelte"]
    sub:Wails["Wails Bridge App.js"]
    sub:Backend["Go Backend Handler"]

    UserClick["User clicks Test Connection"] --> TestFn["testConnection()"]
    TestFn --> WailsCall["TestConnection(form)"]
    WailsCall --> GoBridge["App.TestConnection()"]
    GoBridge --> Result{Connection OK?}
    Result -- Yes --> StateSuccess["testState = 'success'"]
    Result -- No --> StateError["testState = 'error' & msg"]

    style sub:UI fill:none,stroke:#000,stroke-width:1px
    style sub:Wails fill:none,stroke:#000,stroke-width:1px
    style sub:Backend fill:none,stroke:#000,stroke-width:1px
```
Sources: [frontend/src/components/SiteManager.svelte:4, 68-91]()

The component monitors form reactivity via reactive statements (`$: testKey = ...`) to automatically reset testing status if parameters change [frontend/src/components/SiteManager.svelte:60-66](). `GetKeyringStatus()` queries backend keyring availability upon initialization, rendering warnings if keyring daemons are missing [frontend/src/components/SiteManager.svelte:27-29]().

Sources: [frontend/src/components/SiteManager.svelte:1-94]()

---

## 4. Per-Site Favorites (`internal/favorites/favorites.go`, `app_favorites.go`)
The `internal/favorites` package maintains pinned directories and files for each panel.

### Data Storage & Scoping
Favorites are saved in `~/.config/GlideFTP/favorites.json` [internal/favorites/favorites.go:24-30](). The JSON map groups favorite items by a composite key (`key string`), separating local disk favorites (`"local"`, shared across all servers) from remote server favorites [internal/favorites/favorites.go:1-5, frontend/src/stores/favorites.js:1-6]().

* `Favorite` struct: Contains `Path` (`string`) and `IsDir` (`bool`) [internal/favorites/favorites.go:14-17]().
* `Manager`: Uses a mutex (`sync.Mutex`) to safeguard concurrent reads and writes to `lists map[string][]Favorite` [internal/favorites/favorites.go:19-22, 45-76]().

### Wails Bridge & Frontend Store Synchronization
The Go backend methods `GetFavorites` and `SetFavorites` are exposed to the frontend via `app_favorites.go` [app_favorites.go:7-13](). 

The Svelte store (`frontend/src/stores/favorites.js`) manages state mutations:
* `favKey(side, cfg)`: Generates the unique key string (`local` or protocol/user/host/port combination) [frontend/src/stores/favorites.js:17-21]().
* `favoritesRenamed()` and `favoritesDeleted()`: Automatically update or purge favorite paths when files are manipulated within the application [frontend/src/stores/favorites.js:51-65]().

Sources: [internal/favorites/favorites.go:1-76](), [app_favorites.go:1-13](), [frontend/src/stores/favorites.js:1-65]()

---

# Page: Frontend Architecture & User Interface

# Frontend Architecture & User Interface

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [frontend/src/App.svelte](frontend/src/App.svelte)
- [frontend/src/stores/connection.js](frontend/src/stores/connection.js)

</details>



The Svelte frontend located under `frontend/src/` provides the graphical user interface for GlideFTP, communicating with the Go backend through auto-generated Wails v2 bindings and asynchronous event channels. The root layout, lifecycle initialization, global keyboard shortcut routing, and master password security locking are coordinated within `frontend/src/App.svelte`. State is managed reactively across the application using Svelte stores (`frontend/src/stores/`), decoupling UI components from backend asynchronous operations such as directory listings, file transfers, and connection pooling.

Sources: `frontend/src/App.svelte:1-114` [frontend/src/App.svelte:1-114](), `frontend/src/stores/connection.js:1-37` [frontend/src/stores/connection.js:1-37]()

```mermaid
graph TD
  sub5[""Code Entity Space""]
  App[""App.svelte:1-114""] --> ConnStore[""stores/connection.js:1-37""]
  App --> TransferStore[""stores/transfers.js""]
  App --> FileBrowser[""components/FileBrowser.svelte""]
  App --> TransferQueue[""components/TransferQueue.svelte""]
  App --> Settings[""components/SettingsPanel.svelte""]
  ConnStore --> WailsBind[""wailsjs/go/main/App.js""]

  sub4[""Natural Language Space""]
  UIRoot[""Root Layout & Lifecycle""] --> PaneMgr[""Dual-Pane Navigation""]
  UIRoot --> TransferUI[""Transfer Queue & Journal""]
```
*Diagram 1: Frontend Architecture Mapping (Natural Language Space to Code Entity Space)*

Sources: `frontend/src/App.svelte:1-114` [frontend/src/App.svelte:1-114](), `frontend/src/stores/connection.js:1-37` [frontend/src/stores/connection.js:1-37]()

---

## 4.1 Dual-Pane File Browser & Navigation

The file browsing interface utilizes a split-pane layout driven by `frontend/src/components/FileBrowser.svelte` and `frontend/src/components/TreeView.svelte`. It supports local filesystem navigation alongside remote FTP and SFTP sessions. Features include drag-and-drop file transfers, OS-level file drops, rubber-band selection, hold-to-delete flows, conflict resolution dialogs, synchronized directory browsing (`frontend/src/stores/syncBrowse.js`), and side-by-side panel comparison (`frontend/src/stores/compare.js`).

For full implementation details, see [Dual-Pane File Browser & Navigation](#4.1).

Sources: `frontend/src/App.svelte:26-26` [frontend/src/App.svelte:26-26](), `frontend/src/stores/connection.js:25-86` [frontend/src/stores/connection.js:25-86]()

---

## 4.2 Transfer Queue UI, Command Log & Modals

Transfer monitoring and execution status are controlled via `frontend/src/components/TransferQueue.svelte` backed by `frontend/src/stores/transfers.js`. Real-time protocol interaction is logged to the Journal via `frontend/src/stores/cmdlog.js`. The UI also includes safety modals such as `TransferGuardModal.svelte`, `ResumeBanner.svelte`, quick preview handlers (`PreviewModal.svelte`, `app_preview.go`), and the opened-file watcher interface (`OpenedFileModal.svelte`).

For full implementation details, see [Transfer Queue UI, Command Log & Modals](#4.2).

Sources: `frontend/src/App.svelte:21-49` [frontend/src/App.svelte:21-49](), `frontend/src/stores/connection.js:1-10` [frontend/src/stores/connection.js:1-10]()

---

## 4.3 Settings, Themes, Motion & Audio

User preferences and runtime styling are configured through `frontend/src/components/SettingsPanel.svelte` using the `internal/settings/settings.go` backend store. The application supports Dark, Light, and Glass CSS themes (`frontend/src/style.css`), Jelly spring animations (`frontend/src/utils/motion.js`), and notification audio triggers (`frontend/src/utils/sound.js`).

For full implementation details, see [Settings, Themes, Motion & Audio](#4.3).

Sources: `frontend/src/App.svelte:2-8` [frontend/src/App.svelte:2-8](), `frontend/src/stores/settings.js:1-10` [frontend/src/stores/settings.js:1-10]()

---

## 4.4 Internationalization & Keyboard Shortcuts

Multi-language support relies on localization dictionaries (`frontend/src/i18n/en.js` and `frontend/src/i18n/fr.js`), accessed via the `t` store helper. Global keyboard shortcuts are managed by `frontend/src/utils/shortcuts.js` and presented via `ShortcutsModal.svelte`, while focus trapping utilities (`frontend/src/utils/focusTrap.js`) ensure accessibility compliance across modal dialogs.

For full implementation details, see [Internationalization & Keyboard Shortcuts](#4.4).

Sources: `frontend/src/App.svelte:6-47` [frontend/src/App.svelte:6-47](), `frontend/src/utils/focusTrap.js:1-10` [frontend/src/utils/focusTrap.js:1-10]()

---

```mermaid
graph TD
  sub3[""Frontend Lifecycle & Store Initialization""]
  Start[""App.svelte onMount:86""] --> Security[""refreshSecurity() & startSecurityWatch()""]
  Start --> Settings[""loadSettings() & initLocalDir()""]
  Start --> Subsystems[""initCmdLog(), initTransfers(), loadFavorites()""]
  Subsystems --> WailsEvents[""EventsOn('connection:lost') & EventsOn('app:quitWithTransfers')""]
```
*Diagram 2: App Initialization and Event Binding Lifecycle*

Sources: `frontend/src/App.svelte:86-114` [frontend/src/App.svelte:86-114]()

---

# Page: Dual-Pane File Browser & Navigation

# Dual-Pane File Browser & Navigation

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [frontend/src/components/CompareLegend.svelte](frontend/src/components/CompareLegend.svelte)
- [frontend/src/components/FileBrowser.svelte](frontend/src/components/FileBrowser.svelte)
- [frontend/src/components/HintButton.svelte](frontend/src/components/HintButton.svelte)
- [frontend/src/components/SyncMissingModal.svelte](frontend/src/components/SyncMissingModal.svelte)
- [frontend/src/components/panel/ConflictDialog.svelte](frontend/src/components/panel/ConflictDialog.svelte)
- [frontend/src/components/panel/DeleteConfirmDialog.svelte](frontend/src/components/panel/DeleteConfirmDialog.svelte)
- [frontend/src/components/panel/FileContextMenu.svelte](frontend/src/components/panel/FileContextMenu.svelte)
- [frontend/src/components/panel/NewItemTargetDialog.svelte](frontend/src/components/panel/NewItemTargetDialog.svelte)
- [frontend/src/components/panel/RenameField.svelte](frontend/src/components/panel/RenameField.svelte)
- [frontend/src/components/panel/TreeView.svelte](frontend/src/components/panel/TreeView.svelte)
- [frontend/src/stores/compare.js](frontend/src/stores/compare.js)
- [frontend/src/stores/fileDrop.js](frontend/src/stores/fileDrop.js)
- [frontend/src/stores/syncBrowse.js](frontend/src/stores/syncBrowse.js)
- [frontend/src/utils/compare.js](frontend/src/utils/compare.js)
- [frontend/src/utils/fileTree.js](frontend/src/utils/fileTree.js)
- [frontend/src/utils/sortNames.js](frontend/src/utils/sortNames.js)

</details>



GlideFTP's dual-pane file browser architecture provides a high-performance, responsive interface for navigating both local filesystems and remote FTP/SFTP servers. Managed primarily via Svelte components and reactive state stores, the browser supports multi-mode viewing (List vs. Tree), advanced selection paradigms (rubber-band selection, hold-to-delete), native OS drag-and-drop operations, robust conflict resolution, synchronized directory browsing, and FileZilla-style panel comparisons.

---

## 1. Dual-Pane Layout & Navigation Modes

The file browsing interface splits the application viewport into two independent panels (`local` and `remote`), each instantiated via `frontend/src/components/FileBrowser.svelte` [frontend/src/components/FileBrowser.svelte:34-48](). Each panel can toggle between a traditional flat list view and a hierarchical `TreeView.svelte` component [frontend/src/components/panel/TreeView.svelte:1-29]().

The hierarchical tree view relies on the tree state engine implemented in `frontend/src/utils/fileTree.js`, which maintains a flat, visible array of nodes representing directories and files (`createFileTree`) [frontend/src/utils/fileTree.js:1-166]().

```mermaid
graph TD
    UserAction[""User Interaction""] --> FileBrowser[""FileBrowser.svelte (side='local'|'remote')""]
    FileBrowser --> ModeCheck{"TreeView Mode Enabled?"}
    ModeCheck -- "Yes" --> TreeView[""TreeView.svelte""]
    ModeCheck -- "No" --> ListView[""Flat List Rendering""]
    TreeView --> FileTreeUtil[""createFileTree() in fileTree.js""]
    FileTreeUtil --> FetchChildren[""fetchChildren(dirPath)""]
    FetchChildren --> StoreUpdate[""store.set(nodes)""]

    subCode[""Code Entity Mapping""]
    subCode --> FB[""FileBrowser.svelte:34-48""]
    subCode --> TV[""TreeView.svelte:1-29""]
    subCode --> FT[""fileTree.js:20-60""]

    Sources: frontend/src/components/FileBrowser.svelte:34-48, frontend/src/components/panel/TreeView.svelte:1-29, frontend/src/utils/fileTree.js:20-60
```

Sources: `frontend/src/components/FileBrowser.svelte:34-48()`, `frontend/src/components/panel/TreeView.svelte:1-29()`, `frontend/src/utils/fileTree.js:20-60()`

---

## 2. Selection Mechanics & Hold-to-Delete

Rows within the file browser support multi-selection, keyboard navigation, and a secure **Hold-to-Delete** paradigm designed to prevent accidental data loss. 

When a user triggers a deletion, rows enter a hold state where a CSS animation fills a red progress indicator across the row. Cancelling before completion aborts the deletion, while completion invokes `DeleteConfirmDialog.svelte` [frontend/src/components/panel/DeleteConfirmDialog.svelte:1-56](). For multi-file deletions, the dialog unfolds an expandable summary list (`<details class="confirm-details">`) detailing all selected targets [frontend/src/components/panel/DeleteConfirmDialog.svelte:30-44]().

Sources: `frontend/src/components/panel/DeleteConfirmDialog.svelte:1-56()`

---

## 3. Drag-and-Drop & OS File Drops

GlideFTP handles both internal drag-and-drop actions between panels and external drops from operating system file managers. The OS drop listener (`frontend/src/stores/fileDrop.js`) abstracts platform-specific behaviors—such as `text/uri-list` MIME parsing under WebKitGTK Linux versus native `OnFileDrop` callbacks under Windows WebView2 [frontend/src/stores/fileDrop.js:1-99]().

```mermaid
graph TD
    OSDrop[""OS File Manager Drop""] --> EventListen[""window.addEventListener('drop')""]
    EventListen --> CheckType[""isOsFileDrop(dt)""]
    CheckType -- "text/uri-list" --> UriParser[""pathsFromUriList(text)""]
    CheckType -- "Wails Hook" --> WailsDrop[""OnFileDrop(x, y, paths)""]
    UriParser --> AcceptDrop[""fileDrop.set({ x, y, paths, ts })""]
    WailsDrop --> PairCheck{"Paired within PAIR_MS?"}
    PairCheck -- "Yes" --> AcceptDrop

    subCode[""Code Entity Mapping""]
    subCode --> FD[""fileDrop.js:35-95""]

    Sources: frontend/src/stores/fileDrop.js:35-95
```

Sources: `frontend/src/stores/fileDrop.js:35-95()`

---

## 4. Conflict Resolution

When transferring or copying files that already exist at the destination, GlideFTP interrupts execution and renders `frontend/src/components/panel/ConflictDialog.svelte` [frontend/src/components/panel/ConflictDialog.svelte:1-71](). 

The dialog operates in two primary modes:
1. **`choose` mode**: Offers options for partial transfer resumption (`resumeTransfer`), overwriting (`conflictReplace`), renaming the target (`conflictRenameServer`/`Host`), or renaming the source prior to transfer [frontend/src/components/panel/ConflictDialog.svelte:22-47]().
2. **`rename` mode**: Guides the user through sequential inline renaming for batch conflicts using an index counter (`state.index + 1 / state.total`) backed by `selectBaseName` [frontend/src/components/panel/ConflictDialog.svelte:49-70]().

Sources: `frontend/src/components/panel/ConflictDialog.svelte:1-71()`

---

## 5. Synchronized Browsing

Synchronized browsing allows simultaneous navigation across both local and remote panes. Handled via `frontend/src/stores/syncBrowse.js`, when a user navigates in one panel, GlideFTP calculates a corresponding path transformation for the opposite panel.

If a target synchronization directory does not exist on the peer side, GlideFTP triggers `frontend/src/components/SyncMissingModal.svelte`, prompting the user to create the missing folder locally/remotely, always create missing folders, or disable synchronized browsing [frontend/src/components/SyncMissingModal.svelte:1-60]().

Sources: `frontend/src/components/SyncMissingModal.svelte:1-60()`

---

## 6. Panel Comparison & Row Alignment

Panel comparison (`frontend/src/utils/compare.js`) implements FileZilla-style differential marking and row synchronization [frontend/src/utils/compare.js:1-63]().

- **Differential Marking (`compareEntries`)**: Analyzes lists to flag items as `'only'` (yellow - missing on peer), `'newer'` (green - newer modification timestamp), or `'size'` (red - differing byte size) [frontend/src/utils/compare.js:25-42]().
- **Row Alignment (`alignEntries`)**: Merges both panel lists into a synchronized sequence of rows, inserting gap placeholders (`{ gap: true }`) for missing entries so that identical names align perfectly across horizontal axes [frontend/src/utils/compare.js:51-63]().

Sources: `frontend/src/utils/compare.js:1-64()`

---

# Page: Transfer Queue UI, Command Log & Modals

# Transfer Queue UI, Command Log & Modals

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [app_preview.go](app_preview.go)
- [app_preview_test.go](app_preview_test.go)
- [frontend/src/components/MasterPasswordModal.svelte](frontend/src/components/MasterPasswordModal.svelte)
- [frontend/src/components/OpenedFileModal.svelte](frontend/src/components/OpenedFileModal.svelte)
- [frontend/src/components/PdfView.svelte](frontend/src/components/PdfView.svelte)
- [frontend/src/components/PreviewModal.svelte](frontend/src/components/PreviewModal.svelte)
- [frontend/src/components/QueueDoneBubble.svelte](frontend/src/components/QueueDoneBubble.svelte)
- [frontend/src/components/QueueDoneCountdown.svelte](frontend/src/components/QueueDoneCountdown.svelte)
- [frontend/src/components/ResumeBanner.svelte](frontend/src/components/ResumeBanner.svelte)
- [frontend/src/components/SearchIndexModal.svelte](frontend/src/components/SearchIndexModal.svelte)
- [frontend/src/components/SendDiffModal.svelte](frontend/src/components/SendDiffModal.svelte)
- [frontend/src/components/TransferGuardModal.svelte](frontend/src/components/TransferGuardModal.svelte)
- [frontend/src/components/TransferQueue.svelte](frontend/src/components/TransferQueue.svelte)
- [frontend/src/stores/cmdlog.js](frontend/src/stores/cmdlog.js)
- [frontend/src/stores/transfers.js](frontend/src/stores/transfers.js)
- [internal/transfer/queue.go](internal/transfer/queue.go)

</details>



This page covers the implementation details of GlideFTP's background transfer management interface (`TransferQueue.svelte`), backend transfer queue logic (`internal/transfer/queue.go`), real-time command logging (`stores/cmdlog.js`), safety and state verification modals (`TransferGuardModal`, `ResumeBanner`, `QueueDoneCountdown`, `QueueDoneBubble`), the quick preview subsystem (`PreviewModal`, `PdfView`, `app_preview.go`), and the external file modification watcher UI (`OpenedFileModal`).

---

## 1. Transfer Queue State Management & UI Component

The transfer queue subsystem coordinates asynchronous file uploads and downloads across multiple concurrent worker goroutines, tracking state transitions via reactive Svelte stores and Wails runtime event channels.

### Backend Queue Mechanics (`internal/transfer/queue.go`)
The Go backend coordinates jobs using `Queue` and `Job` structs [internal/transfer/queue.go:32-66]. Each `Job` maintains:
- `ID`: A unique UUID string generated via `uuid.New().String()` [internal/transfer/queue.go:158].
- `Direction`: Either `Upload` or `Download` [internal/transfer/queue.go:18-20].
- `ConnID` and `Account`: Used for session pinning (`ConnID`) and account-level resumption across disconnections (`Account` string formatting: `protocol://user@host:port`) [internal/transfer/queue.go:38-43].
- `Status`: Job lifecycle states including `StatusPending`, `StatusRunning`, `StatusDone`, `StatusFailed`, `StatusCancelled`, and `StatusPaused` [internal/transfer/queue.go:22-30].

Workers are regulated through a semaphore channel (`sem`) sized according to the concurrency limit (`workers`) [internal/transfer/queue.go:94-96].

### Frontend Store (`stores/transfers.js`)
The Svelte store initializes by calling `GetTransfers()` and listens to Wails runtime events (`transfer:added`, `transfer:update`, `transfer:progress`, `transfer:cancelledAll`, `transfer:stopped`, `transfer:requeued`, `transfer:cleared`, `transfer:removed`) [frontend/src/stores/transfers.js:52-113]. 

Speed tracking is computed reactively inside `TransferQueue.svelte` by measuring delta bytes (`db`) over delta time (`dt`) at intervals greater than 250 milliseconds for jobs marked with `status === 'running'` [frontend/src/components/TransferQueue.svelte:27-46].

```mermaid
graph TD
    subgraph "Go Backend"
        A["internal/transfer/queue.go:Queue"] -->|"wails.Emitter('transfer:progress', job)"| B["Wails Runtime Event Bridge"]
    end
    subgraph "Svelte Frontend Stores"
        B -->|"EventsOn('transfer:progress')"| C["frontend/src/stores/transfers.js:transfers"]
        C -->|"Reactive Subscription"| D["frontend/src/components/TransferQueue.svelte"]
    end
    subgraph "UI Presentation"
        D -->|"Compute Speeds & Pct"| E["Transfer Progress Bars & Speed Stats"]
    end

    classDef default stroke:#333,fill:#fff;
```
*Sources: [frontend/src/components/TransferQueue.svelte:27-46](), [frontend/src/stores/transfers.js:50-113](), [internal/transfer/queue.go:91-121]()*

---

## 2. Real-Time Journal & Command Log Subsystem

GlideFTP maintains a live journal of protocol commands and responses (FTP/SFTP transactions) streamed from the backend connections to the UI command log tab in `TransferQueue.svelte`.

### Implementation (`stores/cmdlog.js`)
- `stores/cmdlog.js` aggregates log entries, tracking line severity (`isLogError`), timestamps (`logTime`), and host tags.
- In `TransferQueue.svelte`, log filtering allows users to toggle between viewing all logs (`'all'`) or restricting lines to the active connection (`'active'`) when multiple tabs are open [frontend/src/components/TransferQueue.svelte:130-139].
- Auto-scrolling behavior (`logFollow`) tracks incoming log lines unless the user manually scrolls up to inspect historical entries, re-engaging when scrolled back to the bottom [frontend/src/components/TransferQueue.svelte:141-153].

```mermaid
graph TD
    subgraph "Backend Connection Layers"
        A["FTP/SFTP Protocol Clients"] -->|"Log Event Emit"| B["frontend/src/stores/cmdlog.js"]
    end
    subgraph "UI Filtering & Scrolling"
        B --> C{"logFilter === 'active'?"}
        C -->|Yes| D["Filter by activeConnectionId"]
        C -->|No| E["All Connection Logs"]
        D --> F["TransferQueue.svelte (Log Tab)"]
        E --> F
        F --> G{"User Scrolled Up?"}
        G -->|Yes| H["Pause Auto-Scroll (logFollow = false)"]
        G -->|No| I["Auto-scroll to bottom (scrollTop = scrollHeight)"]
    end

    classDef default stroke:#333,fill:#fff;
```
*Sources: [frontend/src/components/TransferQueue.svelte:130-170]()*

---

## 3. Transfer Guards, Resume Banners & Completion Feedback

GlideFTP guards active transfers against abrupt application termination or server disconnection, providing UI recovery mechanisms and batch completion notifications.

### Key Components
- **`TransferGuardModal.svelte`**: Intercepts application close or connection teardown when active transfers are running (`stores/transferGuard.js`), prompting the user to either pause jobs (`'pause'`) for later resumption or abort them (`'stop'`) [frontend/src/components/TransferGuardModal.svelte:4-35].
- **`ResumeBanner.svelte`**: Evaluates connected server accounts against paused jobs remaining from previous sessions or unexpected network closures, displaying a banner offering to resume them [frontend/src/components/ResumeBanner.svelte:12-42].
- **`QueueDoneBubble.svelte` & `QueueDoneCountdown.svelte`**: Triggered when a batch queue finishes draining. `QueueDoneBubble` presents completion stats (success, failure, paused counts) [frontend/src/components/QueueDoneBubble.svelte:11-38], while `QueueDoneCountdown` manages timed automated actions such as system shutdown or application exit [frontend/src/components/QueueDoneCountdown.svelte:5-51].

```mermaid
graph TD
    subgraph "Trigger Event"
        A["Queue Drained / App Close / Connection Drop"] --> B{"Event Type"}
    end
    subgraph "Modals & Banners"
        B -->|Active Transfers on Close| C["TransferGuardModal.svelte"]
        B -->|Paused Jobs on Connect| D["ResumeBanner.svelte"]
        B -->|Queue Drained| E["QueueDoneBubble.svelte / QueueDoneCountdown.svelte"]
    end
    subgraph "User Action / Resolution"
        C -->|"answerTransferGuard('pause' | 'stop')"| F["Backend Queue Action"]
        D -->|"resumePausedTransfers(connId)"| G["Requeue & Resume Jobs"]
        E -->|"Show Queue / Dismiss"| H["State Reset"]
    end

    classDef default stroke:#333,fill:#fff;
```
*Sources: [frontend/src/components/TransferGuardModal.svelte:1-41](), [frontend/src/components/ResumeBanner.svelte:1-56](), [frontend/src/components/QueueDoneBubble.svelte:1-39](), [frontend/src/components/QueueDoneCountdown.svelte:1-53]()*

---

## 4. Quick Preview Subsystem

The quick preview subsystem allows users to inspect file contents instantly by pressing the Space bar within either file browser panel.

### Architecture & Components
- **`PreviewModal.svelte`**: Manages the overlay container, trapping focus and handling keyboard navigation (`Escape` to close) [frontend/src/components/PreviewModal.svelte:7-35].
- **`PdfView.svelte`**: Renders PDF document structures embedded within the preview pane.
- **`app_preview.go`**: Provides backend data retrieval supporting text truncation, image encoding, and PDF stream segment reading.

```mermaid
graph TD
    subgraph "User Interaction"
        A["User Presses Space on File Entry"] --> B["frontend/src/stores/preview.js"]
    end
    subgraph "Backend Fetch"
        B -->|Wails Call| C["app_preview.go"]
        C -->|Read Stream / Metadata| D["Return Preview Result (Text / Image / PDF)"]
    end
    subgraph "Frontend Presentation"
    D --> E["PreviewModal.svelte"]
        E --> F{"Result Kind"}
        F -->|Image| G["img tag with checkerboard background"]
        F -->|PDF| H["PdfView.svelte"]
        F -->|Text| I["preformatted text block"]
        F -->|Unsupported| J["Prompt 'Open with default app'"]
    end

    classDef default stroke:#333,fill:#fff;
```
*Sources: [frontend/src/components/PreviewModal.svelte:1-83](), [frontend/src/components/PdfView.svelte](), [app_preview.go]()*

---

## 5. Opened File Watcher & Modal (`OpenedFileModal.svelte`)

GlideFTP supports opening remote or local files using default host operating system applications, tracking file modifications to prompt automatic re-uploading.

### Implementation Details
- **`OpenedFileModal.svelte`**: Mounted globally in `App.svelte`, this component governs download progress indicators, modification conflict prompts, and missing application handlers (`noAppPrompt`) [frontend/src/components/OpenedFileModal.svelte:4-106].
- **Data Flow (`stores/openfile.js`)**: When a user selects "Open with default application", GlideFTP downloads the file to a temporary staging cache, launches it via OS bindings (`app_openfile.go`), and monitors modification timestamps. If the local file is modified post-launch, a prompt asks the user whether to upload the changes back to the remote server.

```mermaid
graph TD
    subgraph "Trigger"
        A["User Selects 'Open' on Entry"] --> B["frontend/src/stores/openfile.js"]
    end
    subgraph "Backend & Staging"
        B -->|Download to Temp Cache| C["app_openfile.go"]
        C -->|Launch OS Default App| D["File Watcher Active"]
    end
    subgraph "Modification Detection"
        D -->|File Modified on Disk| E["OpenedFileModal.svelte Prompt"]
        E -->|User Confirms 'Yes'| F["Automatic Upload Back to Remote Server"]
    end

    classDef default stroke:#333,fill:#fff;
```
*Sources: [frontend/src/components/OpenedFileModal.svelte:1-111]()*

---

# Page: Settings, Themes, Motion & Audio

# Settings, Themes, Motion & Audio

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [frontend/src/components/ColorPicker.svelte](frontend/src/components/ColorPicker.svelte)
- [frontend/src/components/ConnectionBar.svelte](frontend/src/components/ConnectionBar.svelte)
- [frontend/src/components/SettingsPanel.svelte](frontend/src/components/SettingsPanel.svelte)
- [frontend/src/components/SoundTrimmer.svelte](frontend/src/components/SoundTrimmer.svelte)
- [frontend/src/components/ThemeSelect.svelte](frontend/src/components/ThemeSelect.svelte)
- [frontend/src/stores/queueDone.js](frontend/src/stores/queueDone.js)
- [frontend/src/stores/settings.js](frontend/src/stores/settings.js)
- [frontend/src/style.css](frontend/src/style.css)
- [frontend/src/utils/motion.js](frontend/src/utils/motion.js)
- [frontend/src/utils/sound.js](frontend/src/utils/sound.js)
- [frontend/src/utils/sounds.generated.js](frontend/src/utils/sounds.generated.js)
- [internal/settings/settings.go](internal/settings/settings.go)
- [scripts/generate_notification_sounds.py](scripts/generate_notification_sounds.py)
- [v1.8.2.md](v1.8.2.md)

</details>



This technical document covers the architecture and implementation details of GlideFTP's settings persistence layer, CSS-driven theme system, Jelly spring physics animation engine, and base64-encoded notification audio subsystem with waveform trimming.

---

## 1. Settings Persistence & Instant-Save Form

The settings infrastructure spans a Go backend configuration manager (`internal/settings/settings.go`) and a reactive Svelte frontend form (`frontend/src/components/SettingsPanel.svelte`). 

The Go backend defines the schema in `Settings` and manages reading/writing JSON files to the OS user configuration directory (`os.UserConfigDir()`) via `Load()` and `Save()` functions [internal/settings/settings.go:11-88](). Defaults are initialized through `Default()` [internal/settings/settings.go:90-127]().

The frontend provides an instant-save mechanism (`SettingsPanel.svelte`) utilizing debouncing (`SAVE_DELAY_MS = 300`) to persist changes automatically on field blur or switch toggle without requiring an explicit save button [frontend/src/components/SettingsPanel.svelte:52-85](). Text inputs and typing states are tracked to prevent saving mid-edit [frontend/src/components/SettingsPanel.svelte:64-67]().

```mermaid
graph TD
    subgraph "Frontend Code Space"
        SP["SettingsPanel.svelte"] -->|Form Change / Blur| Sched["schedulePass() (300ms debounce)"]
        Sched -->|JSON Snapshot| StStore["stores/settings.js saveSettings()"]
    end
    subgraph "Wails Bridge"
        StStore -->|IPC Call| WailsGo["App.SaveSettings()"]
    end
    subgraph "Backend Code Space"
        WailsGo -->|Write JSON| GoSet["internal/settings/settings.go"]
        GoSet -->|Persist| OS["OS UserConfigDir()/GlideFTP/settings.json"]
    end

    style SP fill:#f9f9f9,stroke:#333,stroke-width:2px
    style GoSet fill:#f9f9f9,stroke:#333,stroke-width:2px
```
*Figure 1: Settings Save Data Flow bridging Svelte UI components to the Go backend JSON store.*

Sources: `frontend/src/components/SettingsPanel.svelte:1-86`, `internal/settings/settings.go:11-135`, `frontend/src/stores/settings.js:21-45`

---

## 2. Themes & CSS Variable Architecture

GlideFTP supports four built-in themes: Dark, Light, Night Glass (`glass`), and Day Glass (`glass-light`) [v1.8.2.md:17-18](). The active theme is controlled via `data-theme` attributes on the root HTML element [frontend/src/style.css:4-169]().

### CSS Variables & Glassmorphism
The `style.css` stylesheet defines CSS custom properties for surfaces (`--bg-primary`, `--bg-secondary`, `--bg-input`, `--bg-hover`), typography (`--text-primary`, `--text-secondary`, `--text-muted`), borders, and status colors [frontend/src/style.css:4-169](). Glass themes apply translucency paired with backdrop filters, creating frosted glass effects over a multi-stop radial accent gradient background [frontend/src/style.css:85-169]().

### Accent Colors and Dynamic Gradients
Dynamic accent configuration is managed in `frontend/src/stores/settings.js`. The `applyAccentColor()` function calculates secondary colors, glow opacities, and angles to inject custom CSS properties (`--accent`, `--accent-2`, `--accent-gradient`, `--accent-bg`) into the document root at runtime [frontend/src/stores/settings.js:70-114]().

### UI Components (`ThemeSelect.svelte` & `ColorPicker.svelte`)
* **`ThemeSelect.svelte`**: Renders a compact menu with live color swatches and descriptive text. It opens via an unrolling transition (`unroll`) and handles keyboard navigation (`ArrowDown`, `ArrowUp`, `Escape`) [frontend/src/components/ThemeSelect.svelte:15-121]().
* **`ColorPicker.svelte`**: Implements a dual-tab interface (`solid` hue wheel and `gradient` dual-color angle mapper), color history persistence in `localStorage`, and color channel inputs [frontend/src/components/ColorPicker.svelte:23-111]().

```mermaid
graph TD
    subgraph "Theme Components Code Space"
        TS["ThemeSelect.svelte"] -->|Pick Theme ID| StJS["stores/settings.js applyTheme()"]
        CP["ColorPicker.svelte"] -->|Color / Gradient Params| StJS2["stores/settings.js applyAccentColor()"]
    end
    subgraph "DOM Stylesheet Space"
        StJS -->|Set attribute| RootDOM["document.documentElement [data-theme]"]
        StJS2 -->|Inject CSS Vars| RootVars["document.documentElement.style.setProperty()"]
        RootDOM --> CSS["style.css Variable Resolution"]
        RootVars --> CSS
    end

    style TS fill:#f9f9f9,stroke:#333,stroke-width:2px
    style CP fill:#f9f9f9,stroke:#333,stroke-width:2px
    style StJS fill:#f9f9f9,stroke:#333,stroke-width:2px
```
*Figure 2: Theme and Accent Color Propagation from Svelte UI pickers to the DOM and CSS variables.*

Sources: `frontend/src/style.css:4-169`, `frontend/src/stores/settings.js:57-114`, `frontend/src/components/ThemeSelect.svelte:15-121`, `frontend/src/components/ColorPicker.svelte:23-111`, `v1.8.2.md:17-18`

---

## 3. Motion Engine & Spring Physics

Interface animations and spring physics are implemented in `frontend/src/utils/motion.js`. The engine respects the global `animations` setting via `html[data-no-anim]` toggles and Svelte transition parameters [frontend/src/utils/motion.js:1-3]().

Key physics functions and Svelte actions include:
* **`jellyEase(t, a)`**: Core easing function modeling spring oscillations. It scales from `0` to `1 + a` over the first 60% of duration, followed by a damped cosine wave back to `1` [frontend/src/utils/motion.js:6-13]().
* **`jellyRise`**: Svelte transition for bottom-anchored panels (e.g., Transfer Queue), expanding height with a subtle bounce [frontend/src/utils/motion.js:15-39]().
* **`jellyZoom`**: Svelte transition for centered popups and modals, scaling from a center coordinate point with independent axis wobbles [frontend/src/utils/motion.js:41-63]().
* **`jellySlide`**: Svelte transition for side panels (e.g., SettingsPanel), translating horizontally across the viewport with a matching drop shadow [frontend/src/utils/motion.js:65-78]().
* **`slidingPill`**: Svelte action for segmented tab groups. Measures active DOM button dimensions and smoothly translates an absolute-positioned highlight pill using DOM mutation and resize observers [frontend/src/utils/motion.js:81-140]().

Sources: `frontend/src/utils/motion.js:1-140`, `frontend/src/stores/settings.js:47-55`

---

## 4. Notification Audio, Data-URI Caching & Trimming

GlideFTP embeds notification sounds as base64 data URIs within `frontend/src/utils/sounds.generated.js` (generated by `scripts/generate_notification_sounds.py`) [frontend/src/utils/sound.js:1-9](). 

### WebKitGTK & GStreamer Constraints
WebKitGTK's `<audio>` element rejects custom URI schemes such as Wails' internal `wails://` protocol unless standard schemes (`data:`, `file:`, `http:`) are used [frontend/src/utils/sound.js:1-8](). Embedding audio data directly as `data:` URIs bypasses this scheme validation entirely [frontend/src/utils/sound.js:1-8]().

### Sound Playback (`sound.js`)
* **`audioCache`**: Caches a single `Audio` instance per sound ID in memory to prevent premature garbage collection by the WebKit JS engine [frontend/src/utils/sound.js:56-69]().
* **`playNotificationSound(id, volumePct, segment)`**: Resolves sound data URIs, applies system/app volume scaling (capped at `1.0`), enforces a maximum sound duration (`MAX_SOUND_SECONDS = 5`), and triggers automated fade-outs (`FADE_MS = 400`) [frontend/src/utils/sound.js:13-21, 148-162]().
* **`probeSound(url)`**: Validates data URIs asynchronously using `loadedmetadata` events [frontend/src/utils/sound.js:95-111]().

### Sound Trimming (`SoundTrimmer.svelte`)
`SoundTrimmer.svelte` permits custom sound clipping [frontend/src/components/SoundTrimmer.svelte:4-7](). It uses an `OfflineAudioContext` to decode audio data payloads at low sample rates (8 kHz) to generate normalized visualization peak arrays (`PEAKS_PER_SEC = 400`) without high memory overhead [frontend/src/components/SoundTrimmer.svelte:11-17, 106-135]().

Sources: `frontend/src/utils/sound.js:1-162`, `frontend/src/components/SoundTrimmer.svelte:1-171`, `frontend/src/utils/sounds.generated.js:1-1`

---

# Page: Internationalization & Keyboard Shortcuts

# Internationalization & Keyboard Shortcuts

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [frontend/src/components/ShortcutsModal.svelte](frontend/src/components/ShortcutsModal.svelte)
- [frontend/src/i18n/en.js](frontend/src/i18n/en.js)
- [frontend/src/i18n/fr.js](frontend/src/i18n/fr.js)
- [frontend/src/utils/focusTrap.js](frontend/src/utils/focusTrap.js)
- [frontend/src/utils/shortcuts.js](frontend/src/utils/shortcuts.js)

</details>



## Purpose and Scope
This page documents the localization infrastructure, global keyboard shortcut definitions, interactive shortcut modal, and accessibility focus-trapping utilities implemented in GlideFTP's Svelte frontend. It covers the English and French dictionary files (`i18n/en.js`, `i18n/fr.js`), the structured shortcut definitions (`utils/shortcuts.js`), the rendered dialog (`ShortcutsModal.svelte`), and the accessibility helper (`focusTrap.js`).

---

## 1. Localization Dictionaries (i18n)

GlideFTP supports multi-language UI rendering through static JavaScript dictionary files located under `frontend/src/i18n/`. The core locales are English (`frontend/src/i18n/en.js`) and French (`frontend/src/i18n/fr.js`).

Each dictionary exports a flat JavaScript object mapping string keys to translated template strings. Templates support parameter interpolation using bracketed placeholders (e.g., `{name}`, `{host}`, `{n}`, `{error}`).

```
+-------------------------------------------------------+
|                Natural Language Space                 |
|   (User facing strings: English & French UI text)     |
+-------------------------------------------------------+
                           |
                           v
+-------------------------------------------------------+
|                  Code Entity Space                    |
|  - frontend/src/i18n/en.js (Default Dictionary)       |
|  - frontend/src/i18n/fr.js (French Dictionary)        |
|  - $t(key, params) (Translation Lookup Function)      |
+-------------------------------------------------------+
```

*Title: Localization Natural Language to Code Entity Mapping*
```mermaid
graph TD
    subgraph NaturalLanguage["Natural Language Space"]
        EN["English User Interface"]
        FR["French User Interface"]
    end

    subgraph CodeSpace["Code Entity Space"]
        ENFile["frontend/src/i18n/en.js"]
        FRFile["frontend/src/i18n/fr.js"]
        Resolver["$t() Translation Function"]
    end

    EN -->|"Defines strings"| ENFile
    FR -->|"Defines strings"| FRFile
    ENFile -->|"Indexed by key"| Resolver
    FRFile -->|"Indexed by key"| Resolver
```
Sources: `frontend/src/i18n/en.js:1-182` [frontend/src/i18n/en.js:1-182](), `frontend/src/i18n/fr.js:1-166` [frontend/src/i18n/fr.js:1-166]()

---

## 2. Keyboard Shortcut Definitions (`utils/shortcuts.js`)

All keyboard shortcuts and mouse gestures available in GlideFTP are centralized in `frontend/src/utils/shortcuts.js` under the exported constant `SHORTCUT_GROUPS`. This registry populates the interactive help modal (`ShortcutsModal.svelte`).

The array groups shortcuts into functional categories: navigation, file operations, panel management, application-level commands, and mouse interactions.

```javascript
// Example structural extract from frontend/src/utils/shortcuts.js
export const SHORTCUT_GROUPS = [
  {
    title: 'scGroupNavigation',
    items: [
      { keys: [['↑'], ['↓']], label: 'scMove' },
      { keys: [['kEnter']], label: 'scOpen' },
      // ...
    ]
  }
];
```

Each item specifies an array of key combinations (`keys`) and an internationalization key (`label`). Tokens starting with an uppercase letter following a `k` prefix (e.g., `kEnter`, `kSpace`, `kEsc`, `kTab`) are treated as i18n lookup keys and translated dynamically at render time. Literal keys (e.g., `Ctrl`, `F5`, `↑`) are rendered directly.

*Title: Shortcut Definition to UI Rendering Pipeline*
```mermaid
graph TD
    subgraph DefinitionSpace["Shortcut Definition Space"]
        Registry["frontend/src/utils/shortcuts.js:SHORTCUT_GROUPS"]
    end

    subgraph UISpace["UI Rendering Space"]
        Modal["frontend/src/components/ShortcutsModal.svelte"]
        KeyLabel["keyLabel() Token Parser"]
        Trap["frontend/src/utils/focusTrap.js:trapFocus"]
    end

    Registry -->|"Provides groups and keys"| Modal
    Modal -->|"Evaluates k* tokens"| KeyLabel
    Modal -->|"Enforces modal accessibility"| Trap
```
Sources: `frontend/src/utils/shortcuts.js:1-60` [frontend/src/utils/shortcuts.js:1-60](), `frontend/src/components/ShortcutsModal.svelte:1-45` [frontend/src/components/ShortcutsModal.svelte:1-45]()

---

## 3. Keyboard Shortcuts Modal (`ShortcutsModal.svelte`)

The `ShortcutsModal.svelte` component renders the shortcut reference dialog triggered by pressing `F1` or clicking the keyboard icon.

### Key Implementation Details
- **Spring Animations**: Uses `jellyZoom` from `frontend/src/utils/motion.js` gated by the `$animationsOn` store state [frontend/src/components/ShortcutsModal.svelte:2-16]().
- **Accessibility & Focus Trapping**: Integrates `use:trapFocus` and sets `role="dialog"` with `aria-label` bound to the localized title [frontend/src/components/ShortcutsModal.svelte:16]().
- **Token Resolution**: The helper function `keyLabel(k, tr)` checks whether a key token starts with `k` followed by an uppercase letter, delegating to the `$t()` translation store if true [frontend/src/components/ShortcutsModal.svelte:12]().

Sources: `frontend/src/components/ShortcutsModal.svelte:1-143` [frontend/src/components/ShortcutsModal.svelte:1-143]()

---

## 4. Accessibility & Focus Trapping Utilities (`focusTrap.js`)

To ensure keyboard accessibility and modal dialog compliance (conforming to WCAG guidelines), GlideFTP provides a focus-trap utility in `frontend/src/utils/focusTrap.js`.

### Mechanism
The `trapFocus(node)` Svelte action scans the target DOM node for focusable elements matching the CSS selector:
```javascript
const FOCUSABLE = 'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';
```

It intercepts `keydown` events. Specifically, it watches for `Tab` and `ISO_Left_Tab` (vital for WebKitGTK / Linux platforms where Shift+Tab may register under alternate identifiers) [frontend/src/utils/focusTrap.js:5-6](). 

When `Shift+Tab` is pressed while focused on the first element, focus wraps around to the last focusable element. Conversely, pressing `Tab` on the last element wraps focus back to the first element.

```
+-------------------------------------------------------+
|                 DOM Element Container                 |
|                   (e.g., Dialog Modal)                |
+-------------------------------------------------------+
                           |
                           v  trapFocus(node)
+-------------------------------------------------------+
|                Event Listeners Added                  |
|          - Listens for 'Tab' / 'ISO_Left_Tab'         |
+-------------------------------------------------------+
                           |
        +------------------+------------------+
        | Tab (Forward)                       | Shift+Tab (Backward)
        v                                     v
+-----------------------+             +-----------------------+
| If on Last Element    |             | If on First Element   |
| -> Focus First Element|             | -> Focus Last Element |
+-----------------------+             +-----------------------+
```

*Title: Focus Trap Event Flow*
```mermaid
sequenceDiagram
    participant User as User Keyboard
    participant Trap as frontend/src/utils/focusTrap.js
    participant DOM as Modal DOM Node

    User->>Trap: Press Tab / Shift+Tab (or ISO_Left_Tab)
    Trap->>DOM: Query all FOCUSABLE elements
    alt Shift + Tab on First Element
        Trap->>DOM: e.preventDefault() & last.focus()
    else Tab on Last Element
        Trap->>DOM: e.preventDefault() & first.focus()
    end
```
Sources: `frontend/src/utils/focusTrap.js:1-26` [frontend/src/utils/focusTrap.js:1-26]()

---

# Page: Build, Packaging & Release Infrastructure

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

# Page: Cross-Platform Packaging & Docker Builds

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

# Page: CI/CD Workflows & In-App Updates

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

# Page: Glossary

# Glossary

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [frontend/src/components/ThemeSelect.svelte](frontend/src/components/ThemeSelect.svelte)
- [frontend/src/i18n/en.js](frontend/src/i18n/en.js)
- [frontend/src/style.css](frontend/src/style.css)
- [frontend/src/utils/motion.js](frontend/src/utils/motion.js)
- [issues-to-github.txt](issues-to-github.txt)
- [v1.8.2.md](v1.8.2.md)

</details>



## Purpose and Scope
This page serves as the definitive reference for GlideFTP-specific terminology, domain concepts, architectural jargon, and abbreviations used across the codebase and user interface. It maps high-level user-facing features to their underlying Go backend implementations, Wails bridge bindings, and Svelte frontend components.

---

## 1. Security & Vault Concepts

### Mode A Vault
The high-security credential storage mode leveraging an Argon2id key derivation function combined with AES-256-GCM encryption. It requires a user-defined master password to unlock saved site configurations.
* **Implementation:** `internal/vault` [CLAUDE.md:1-83]()

### Mode B Vault
The fallback credential storage mode utilizing built-in obfuscation when a system keyring is unavailable or the user chooses not to configure a master password.
* **Implementation:** `internal/vault` [CLAUDE.md:1-83]()

### .gfe Export
An encrypted archive format (`.gfe`) used for backing up and migrating saved server configurations and credentials securely between GlideFTP installations.
* **Implementation:** `internal/crypto/crypto.go` [CLAUDE.md:1-83]()

### Lock Screen
The security overlay that prompts the user for their master password when the vault is locked or an auto-lock timer expires.
* **Implementation:** `frontend/src/components/LockScreen.svelte` [v1.8.2.md:1-54]()

---

## 2. Filesystem & Navigation Concepts

### Synchronized Browsing
A navigation feature that mirrors directory changes across both local and remote file panels when enabled, allowing parallel directory traversal.
* **Implementation:** `frontend/src/utils/syncBrowse.js` [CLAUDE.md:1-83]()

### Panel Comparison
A diffing mechanism (inspired by FileZilla) that visually highlights discrepancies in file sizes, modification dates, or presence between the local and remote active directories using color-coded rows.
* **Implementation:** `frontend/src/style.css:27-34` [frontend/src/style.css:27-34]()

### Search Index
The caching mechanism that stores directory structures and search results locally to accelerate subsequent queries across server subtrees.
* **Implementation:** `internal/fs/` [CLAUDE.md:1-83]()

### Opened File Watcher
A background process that tracks files opened locally with external applications via GlideFTP, detecting modifications and prompting the user to upload changes back to the remote server.
* **Implementation:** `app_openfile.go` [issues-to-github.txt:1-138]()

### Hold-to-Delete
A safety interaction pattern requiring the user to hold down a delete action or confirm via a progressive prompt to prevent accidental data destruction.
* **Implementation:** `FileBrowser.svelte` [issues-to-github.txt:71-108]()

---

## 3. UI, Motion & Theming Concepts

### Jelly Animations
Custom spring and bounce easing functions (`jellyEase`, `jellyRise`, `jellyZoom`, `jellySlide`) that give panels, windows, and queues a characteristic physical wobble effect upon opening and closing.
* **Implementation:** `frontend/src/utils/motion.js:1-79` [frontend/src/utils/motion.js:1-79]()

### Sliding Pill
A Svelte action that manages a moving background indicator ("pill") sliding between active buttons in tab groups or settings navigation with smooth spring physics.
* **Implementation:** `frontend/src/utils/motion.js:90-140` [frontend/src/utils/motion.js:90-140]()

### Flashbang Mode
A colloquial term for the warning prompt or visual consideration triggered when switching from a dark theme to a bright light or glass-light theme in settings.
* **Implementation:** `frontend/src/components/ThemeSelect.svelte` [frontend/src/components/ThemeSelect.svelte:1-210]()

---

## 4. Transfer & Network Concepts

### ConnID Pinning
The architectural pattern that binds an active transfer task to a specific connection session ID (`ConnID`), ensuring operations execute over the correct dedicated control/data channel.
* **Implementation:** `internal/transfer/queue.go` [CLAUDE.md:1-83]()

### Command Log / Journal
A real-time protocol trace recorder that logs raw commands sent to remote servers and their corresponding replies, formatting errors in red while scrubbing passwords.
* **Implementation:** `frontend/src/stores/cmdlog.js` [frontend/src/i18n/en.js:120-138]()

### FTPClient Thread Isolation
The concurrency model ensuring FTP commands and data streams run in dedicated, isolated threads per client instance to prevent cross-stream pollution.
* **Implementation:** `internal/connection/client.go` [CLAUDE.md:1-83]()

---

## Architecture-to-Code Mapping Diagrams

### Security and Vault Entity Map
The following diagram links natural language security concepts to their underlying Go backend structures and Svelte presentation components.

```mermaid
graph TD
    subgraph NaturalLanguage["Natural Language Space"]
        A["Mode A Vault"]
        B["Mode B Vault"]
        C["Master Password Lock"]
    end

    subgraph CodeSpace["Code Entity Space"]
        D["internal/vault"] -->|Argon2id+AES| E["vault.Manager"]
        F["internal/keyring"] -->|OS Keyring| E
        G["frontend/src/components/LockScreen.svelte"] -->|Unlocks| E
        H["app_security.go"] -->|Wails Bindings| G
    end

    A --> D
    B --> F
    C --> G
    C --> H

    classDef default fill:#fff,stroke:#333,stroke-width:2px;
```
*Sources: [CLAUDE.md:1-83](), [v1.8.2.md:1-54]() *

### Motion and Theming Entity Map
The following diagram illustrates how interface animation primitives and theme selectors map to frontend utility modules and stylesheet declarations.

```mermaid
graph TD
    subgraph NaturalLanguage["Natural Language Space"]
        A["Jelly Animations"]
        B["Sliding Pill"]
        C["Theme Selection"]
    end

    subgraph CodeSpace["Code Entity Space"]
        D["frontend/src/utils/motion.js"] -->|jellyEase / jellyRise| E["Jelly Transitions"]
        F["frontend/src/utils/motion.js"] -->|slidingPill Action| G["Tabs & Pills"]
        H["frontend/src/components/ThemeSelect.svelte"] -->|Theme Pickers| I["frontend/src/style.css"]
    end

    A --> D
    B --> F
    C --> H
    C --> I

    classDef default fill:#fff,stroke:#333,stroke-width:2px;
```
*Sources: [frontend/src/style.css:1-205](), [frontend/src/utils/motion.js:1-140](), [frontend/src/components/ThemeSelect.svelte:1-210]()*

---

## Summary Table of Key Domain Terms

| Term / Jargon | Domain Category | Core File Pointer | Description |
| :--- | :--- | :--- | :--- |
| **Mode A Vault** | Security | `internal/vault` | Argon2id + AES-256-GCM encrypted storage. |
| **.gfe Export** | Credential Mgmt | `internal/crypto/crypto.go` | Encrypted container for site profiles. |
| **ConnID Pinning** | Transfer / Network | `internal/transfer/queue.go` | Session ID binding for active file transfers. |
| **Synchronized Browsing** | Navigation | `frontend/src/utils/syncBrowse.js` | Mirrored parallel folder navigation. |
| **Panel Comparison** | UI / Diffing | `frontend/src/style.css` | FileZilla-style differential color coding. |
| **Jelly Animations** | UI / Motion | `frontend/src/utils/motion.js` | Spring physics easing for panel transitions. |
| **Sliding Pill** | UI / Motion | `frontend/src/utils/motion.js` | Animated background indicator for tab navigation. |
| **Command Log** | Diagnostics | `frontend/src/stores/cmdlog.js` | Real-time FTP/SFTP protocol traffic journal. |
| **Opened File Watcher**| Filesystem | `app_openfile.go` | Local edit tracking and auto-upload daemon. |

*Sources: [CLAUDE.md:1-83](), [frontend/src/style.css:1-205](), [frontend/src/utils/motion.js:1-140](), [frontend/src/i18n/en.js:120-138]() *