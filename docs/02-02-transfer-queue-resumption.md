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
