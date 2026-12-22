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
