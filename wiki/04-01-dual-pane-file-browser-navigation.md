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
