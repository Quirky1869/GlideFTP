<script>
  // Tree view of a file panel (nodes from utils/fileTree.js). Display only:
  // every action goes back to FileBrowser through the on* callbacks.
  import { t } from '../../i18n/index.js';
  import { formatBytes } from '../../stores/transfers.js';
  import RenameField from './RenameField.svelte';

  export let nodes;                 // visible nodes, in display order
  export let side;                  // 'local' | 'remote' (drag data, arrow direction)
  export let currentPath;           // folder shown by the panel (highlighted)
  export let selectedPath = null;   // selected file
  export let holdPaths = null;      // Set of paths under the "hold Delete" bar
  export let dragOverPath = null;   // folder under a drag
  export let dupMarkPath = null;    // entry that already has the name being typed
  export let renamingPath = null;   // entry being renamed
  export let renameValue = '';      // bound: name typed in the rename field
  export let renameMsg = '';
  export let onRowClick;            // (node)
  export let onToggle;              // (index) unfold / fold a folder
  export let onTransfer;            // (node) file arrow / double-click
  export let onRowContextMenu;      // (event, node)
  export let onBackgroundContextMenu;
  export let onDragOver;            // (event, folderPath)
  export let onDragLeave;
  export let onDrop;                // (event, folderPath)
  export let onRenameInput;
  export let onRenameCommit;
  export let onRenameCancel;
</script>

<div class="tree-list" on:contextmenu={onBackgroundContextMenu}>
  {#if nodes.length === 0}
    <div class="tree-loading">
      <svg class="tree-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
    </div>
  {/if}
  {#each nodes as node, i (node.path)}
    <div
      class="tree-row"
      class:renaming={renamingPath === node.path}
      class:has-msg={renamingPath === node.path && !!renameMsg}
      class:rename-dup={dupMarkPath === node.path}
      class:tree-active={node.isDir && node.path === currentPath}
      class:tree-selected={!node.isDir && node.path === selectedPath}
      class:hold-delete={holdPaths?.has(node.path)}
      class:tree-file-row={!node.isDir}
      class:drag-target={node.isDir && dragOverPath === node.path}
      style="padding-left: {8 + node.depth * 16}px"
      draggable={true}
      on:click={() => onRowClick(node)}
      on:dblclick={() => { if (!node.isDir) onTransfer(node); }}
      on:dragstart={(e) => { e.dataTransfer.effectAllowed = 'copy'; e.dataTransfer.setData('application/glideftp', JSON.stringify({ entries: [{ path: node.path, name: node.name, isDir: node.isDir }], fromSide: side })); }}
      on:dragover={node.isDir ? (e) => onDragOver(e, node.path) : null}
      on:dragleave={node.isDir ? onDragLeave : null}
      on:drop={node.isDir ? (e) => onDrop(e, node.path) : null}
      on:contextmenu|stopPropagation={(e) => onRowContextMenu(e, node)}
      title={node.path}
    >
      {#if node.isDir}
        <button
          class="tree-toggle"
          on:click|stopPropagation={() => onToggle(i)}
          tabindex="-1"
        >
          {#if node.loading}
            <svg class="tree-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
          {:else if node.leaf}
            <span class="tree-leaf-dot">·</span>
          {:else if node.expanded}
            <svg viewBox="0 0 24 24" fill="currentColor"><path d="M7 10l5 5 5-5z"/></svg>
          {:else}
            <svg viewBox="0 0 24 24" fill="currentColor"><path d="M10 17l5-5-5-5v10z"/></svg>
          {/if}
        </button>
      {:else}
        <span class="tree-toggle-spacer"></span>
      {/if}
      <span class="file-icon">{node.isDir ? '📁' : '📄'}</span>
      <span class="tree-name">
        {#if renamingPath === node.path}
          <RenameField
            tree
            bind:value={renameValue}
            msg={renameMsg}
            isDir={node.isDir}
            onInput={onRenameInput}
            onCommit={onRenameCommit}
            onCancel={onRenameCancel}
          />
        {:else}
          {node.name}
        {/if}
      </span>
      {#if !node.isDir}
        <span class="tree-file-size">{formatBytes(node.size || 0)}</span>
        <button class="tree-transfer-btn" on:click|stopPropagation={() => onTransfer(node)} title={$t('transfer')}>
          {#if side === 'local'}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>
          {:else}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
          {/if}
        </button>
      {/if}
    </div>
  {/each}
</div>

<style>
.tree-row.drag-target {
  background: var(--accent-subtle-bg);
  outline: 1px solid var(--accent);
  outline-offset: -1px;
}
/* Hold Delete to delete (v1.8.1 #162): red bar filling the row from left
   to right during the hold (same as the list rows in FileBrowser). */
.tree-row.hold-delete { position: relative; }
.tree-row.hold-delete::after {
  content: '';
  position: absolute;
  inset: 0;
  background: var(--danger);
  opacity: 0.35;
  transform-origin: left center;
  transform: scaleX(0);
  animation: hold-delete-fill var(--hold-ms, 2000ms) linear forwards;
  pointer-events: none;
}
@keyframes hold-delete-fill {
  to { transform: scaleX(1); }
}
.file-icon { font-size: 14px; margin-right: 4px; flex-shrink: 0; }

.tree-list {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  user-select: none;
}

.tree-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 32px;
  color: var(--text-muted);
}
/* Unsized inline SVGs fill their container under WebKit-GTK */
.tree-loading svg { width: 22px; height: 22px; flex-shrink: 0; }

.tree-row {
  display: flex;
  align-items: center;
  gap: 4px;
  height: 26px;
  padding-right: 10px;
  font-size: 13px;
  cursor: pointer;
  border-bottom: 1px solid var(--border-subtle);
  color: var(--text-primary);
  transition: background 0.08s;
  white-space: nowrap;
  overflow: hidden;
}
.tree-row:hover { background: var(--bg-hover); }
.tree-row.tree-active {
  background: var(--accent-subtle-bg);
  color: var(--accent);
  font-weight: 600;
}

.tree-toggle {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: none;
  border: none;
  color: var(--text-muted);
  cursor: pointer;
  padding: 0;
  border-radius: 3px;
  transition: color 0.1s, background 0.1s;
}
.tree-toggle:hover { color: var(--text-primary); background: var(--bg-button-hover); }
.tree-toggle svg { width: 14px; height: 14px; }
.tree-active .tree-toggle { color: var(--accent); }

.tree-leaf-dot {
  font-size: 16px;
  line-height: 1;
  color: var(--border);
}

.tree-name {
  overflow: hidden;
  text-overflow: ellipsis;
  flex: 1;
}

/* Renaming: the message under the field overflows the row, which grows */
.tree-row.renaming { overflow: visible; }
.tree-row.renaming .tree-name { overflow: visible; position: relative; }
.tree-row.has-msg { height: 52px; padding-bottom: 26px; }
/* Entry that already has the name being typed */
.tree-row.rename-dup {
  outline: 1px dashed var(--danger);
  outline-offset: -2px;
}

.tree-toggle-spacer {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.tree-file-row { color: var(--text-secondary); }
.tree-file-row:hover { color: var(--text-primary); }
.tree-file-row:hover .tree-transfer-btn { opacity: 1; }
.tree-selected { background: var(--accent-subtle-bg); color: var(--accent); }
.tree-selected .tree-transfer-btn { opacity: 1; }

.tree-file-size {
  font-size: 11px;
  color: var(--text-muted);
  flex-shrink: 0;
  margin-left: auto;
  padding-right: 4px;
}

.tree-transfer-btn {
  flex-shrink: 0;
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: none;
  border: none;
  color: var(--accent);
  cursor: pointer;
  border-radius: 3px;
  padding: 0;
  opacity: 0;
  transition: opacity 0.15s, background 0.1s;
}
.tree-transfer-btn svg { width: 14px; height: 14px; }
.tree-transfer-btn:hover { background: var(--accent-subtle-bg); }

.tree-spin {
  animation: tree-spin-anim 0.8s linear infinite;
  transform-origin: center;
}
@keyframes tree-spin-anim {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
