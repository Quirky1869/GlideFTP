<script>
  // Name conflict when transferring (FileBrowser's conflictState):
  //  - mode 'choose': Resume (partial copy) / Replace / rename on the target /
  //    rename the source first / Cancel
  //  - mode 'rename': new name for one entry at a time ("1 / N" counter);
  //    the input is re-created per entry ({#key}) so the name gets selected.
  // `state` is bound: the rename input writes state.inputVal.
  import { t } from '../../i18n/index.js';
  import { formatBytes } from '../../stores/transfers.js';
  import { selectBaseName } from '../../utils/selectBaseName.js';
  import PanelDialog from './PanelDialog.svelte';

  export let state;
  export let onResolve;        // ('resume' | 'replace' | 'rename' | 'renameSource')
  export let onConfirmRename;
  export let onSkipRename;
  export let onClose;          // backdrop / Escape (ignored while busy)
  export let onCancel;         // "Cancel" button of the choice
</script>

<PanelDialog onBackdrop={onClose}>
  {#if state.mode === 'choose'}
    <div class="conflict-warn-icon">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
    </div>
    <div class="confirm-msg">{$t('conflictTitle')}</div>
    <div class="confirm-name">
      {#if state.conflicts.length === 1}
        {state.conflicts[0].name}
      {:else}
        {state.conflicts.length} {$t('items')}
      {/if}
    </div>
    {#if state.partial}
      <div class="conflict-partial">
        {$t('conflictPartial').replace('{size}', formatBytes(state.partial.size)).replace('{total}', formatBytes(state.partial.total))}
      </div>
    {/if}
    <div class="conflict-actions">
      {#if state.partial}
        <button class="conflict-replace-btn" title={$t('conflictResumeHint')} on:click={() => onResolve('resume')}>{$t('resumeTransfer')}</button>
      {/if}
      <button class={state.partial ? 'conflict-rename-btn' : 'conflict-replace-btn'} on:click={() => onResolve('replace')}>{$t('conflictReplace')}</button>
      <button class="conflict-rename-btn" on:click={() => onResolve('rename')}>{$t(state.target.upload ? 'conflictRenameServer' : 'conflictRenameHost')}</button>
      <button class="conflict-rename-btn" on:click={() => onResolve('renameSource')}>{$t(state.target.upload ? 'conflictRenameLocalThenUpload' : 'conflictRenameServerThenDownload')}</button>
      <button class="confirm-cancel-btn" on:click={onCancel}>{$t('cancel')}</button>
    </div>

  {:else if state.mode === 'rename'}
    <div class="confirm-msg">{$t('conflictRenameTitle')}</div>
    {#if state.total > 1}
      <div class="conflict-progress">{state.index + 1} / {state.total}</div>
    {/if}
    {#key state.index}
      <input
        class="conflict-rename-input"
        type="text"
        bind:value={state.inputVal}
        on:keydown={(e) => { if (e.key === 'Enter') onConfirmRename(); if (e.key === 'Escape') onClose(); }}
        use:selectBaseName={state.entry?.isDir}
      />
    {/key}
    {#if state.error}
      <div class="conflict-error">{state.error}</div>
    {/if}
    <div class="confirm-actions">
      <button class="conflict-replace-btn" on:click={onConfirmRename} disabled={state.busy}>{$t('save')}</button>
      <button class="confirm-cancel-btn" on:click={onSkipRename} disabled={state.busy}>{$t('conflictSkip')}</button>
    </div>
  {/if}
</PanelDialog>

<style>
.conflict-warn-icon svg { width: 36px; height: 36px; color: #f59e0b; }
.conflict-error {
  font-size: 12px;
  color: var(--danger);
  text-align: center;
}
.conflict-progress {
  font-size: 12px;
  color: var(--text-muted);
  margin-top: -4px;
}
.conflict-rename-input {
  width: 100%;
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 5px;
  color: var(--text-primary);
  font-size: 13px;
  padding: 6px 10px;
  outline: none;
  box-sizing: border-box;
}
.conflict-partial {
  font-size: 12px;
  color: var(--text-secondary);
  text-align: center;
  margin-top: -4px;
}
</style>
