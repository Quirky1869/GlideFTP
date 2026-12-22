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
