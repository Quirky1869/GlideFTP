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
