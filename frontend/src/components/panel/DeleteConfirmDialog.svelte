<script>
  // "Delete this item?" of the file panel: one name, or a "N items" badge
  // that unfolds the whole list. While the deletes run (`deleting` =
  // { done, total }) both buttons are disabled and the progress is shown.
  import { t } from '../../i18n/index.js';
  import PanelDialog from './PanelDialog.svelte';

  export let entries;          // entries to delete (1 or more)
  export let deleting = null;  // { done, total } while running
  export let onConfirm;
  export let onCancel;

  // "Delete" gets the focus on open: keys go to the dialog (Enter confirms,
  // Escape cancels) instead of the panel behind it, which kept the focus
  // before and still reacted to Enter/Delete/arrows.
  function focusOnOpen(node) {
    requestAnimationFrame(() => node.focus());
  }
</script>

<PanelDialog onBackdrop={onCancel} onKeydown={(e) => { if (e.key === 'Escape') onCancel(); }}>
  <div class="confirm-icon">
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/></svg>
  </div>
  <div class="confirm-msg">{$t('confirmDeleteFile')}</div>
  {#if entries.length === 1}
    <div class="confirm-name">{entries[0].name}</div>
  {:else}
    <!-- Collapsed "N éléments" badge, click to list every selected entry -->
    <details class="confirm-details">
      <summary class="confirm-name" title={$t('deleteShowList')}>
        <svg class="confirm-details-chevron" viewBox="0 0 24 24" fill="currentColor"><path d="M10 17l5-5-5-5v10z"/></svg>
        {entries.length} {$t('items')}
      </summary>
      <ul class="confirm-list">
        {#each entries as entry (entry.path)}
          <li class:is-dir={entry.isDir} title={entry.path}>
            <span class="file-icon">{#if entry.isDir}📁{:else}📄{/if}</span>
            <span class="confirm-list-name">{entry.name}</span>
          </li>
        {/each}
      </ul>
    </details>
  {/if}
  <div class="confirm-actions">
    <button class="confirm-del-btn" disabled={!!deleting} use:focusOnOpen on:click={onConfirm}>
      {#if deleting}
        <span class="del-spinner"></span>
        {$t('deletingProgress').replace('{done}', deleting.done).replace('{total}', deleting.total)}
      {:else}
        {$t('deleteConfirm')}
      {/if}
    </button>
    <button class="confirm-cancel-btn" disabled={!!deleting} on:click={onCancel}>{$t('cancel')}</button>
  </div>
</PanelDialog>

<style>
.confirm-details {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  max-width: 100%;
}
.confirm-details summary {
  list-style: none;
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  user-select: none;
  transition: color 0.12s;
}
.confirm-details summary::-webkit-details-marker { display: none; }
.confirm-details summary:hover { color: var(--text-primary); }
.confirm-details summary:focus-visible { outline: 1px solid var(--accent); }
.confirm-details-chevron { width: 14px; height: 14px; flex-shrink: 0; transition: transform 0.15s; }
.confirm-details[open] .confirm-details-chevron { transform: rotate(90deg); }
.confirm-list {
  list-style: none;
  width: 320px;
  max-width: 100%;
  max-height: 220px;
  overflow-y: auto;
  background: var(--bg-primary);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 4px 0;
  text-align: left;
}
.confirm-list li {
  display: flex;
  align-items: flex-start;
  padding: 3px 10px;
  font-size: 12px;
  color: var(--text-secondary);
}
.confirm-list li.is-dir { font-weight: 500; }
.confirm-list-name { min-width: 0; overflow-wrap: anywhere; line-height: 1.4; }
.file-icon { font-size: 14px; margin-right: 4px; flex-shrink: 0; }
.confirm-del-btn {
  background: var(--danger); border: none; border-radius: 5px;
  color: white; padding: 7px 18px; font-size: 13px; font-weight: 500; cursor: pointer;
  display: flex; align-items: center; gap: 7px;
}
.confirm-del-btn:hover:not(:disabled) { background: var(--danger-hover); }
.confirm-del-btn:disabled { cursor: default; opacity: 0.85; }
.del-spinner {
  width: 12px; height: 12px; flex-shrink: 0;
  border: 2px solid rgba(255,255,255,0.35); border-top-color: white; border-radius: 50%;
  animation: del-spin 0.75s linear infinite;
}
@keyframes del-spin { to { transform: rotate(360deg); } }
</style>
