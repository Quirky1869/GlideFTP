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
