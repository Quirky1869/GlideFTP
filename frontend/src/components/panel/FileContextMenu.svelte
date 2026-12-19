<script>
  // Right-click menu of a file panel. Three variants: a favourite row, the
  // empty area of the list, or an entry (list, tree or search result).
  // FileBrowser keeps the logic: `act` holds its actions, already bound to
  // the right-clicked entry or the selection containing it.
  import { t } from '../../i18n/index.js';
  import { settings } from '../../stores/settings.js';

  export let x;
  export let y;
  export let side;                  // 'local' | 'remote'
  export let favorite = null;       // right-clicked favourite
  export let empty = false;         // right-click on the empty area
  export let entry = null;          // right-clicked entry
  export let fromSearch = false;    // entry is a search result
  export let compare = false;       // panel comparison on (Ctrl+O)
  export let diffCount = 0;         // entries marked by the comparison
  export let favKey = null;         // favourites list of this panel (null = none)
  export let isFav = false;         // entry is a favourite
  export let canPaste = false;      // clipboard holds entries of this side
  export let act;
</script>

<div
  class="context-menu"
  style="left: {x}px; top: {y}px"
  on:click|stopPropagation
>
  {#if favorite}
    <button on:click={() => act.openFavorite(favorite)}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><polyline points="12 10 15 13 12 16"/><line x1="8" y1="13" x2="15" y2="13"/></svg>
      {favorite.isDir ? $t('openFolderLocation') : $t('goToFileLocation')}
    </button>
    <button on:click={() => act.copyFavoritePath(favorite)}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
      {$t('copyPath')}
    </button>
    <hr class="menu-sep" />
    <button class="danger" on:click={() => act.removeFavorite(favorite)}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
      {$t('removeFavorite')}
    </button>
  {:else if empty}
    <button on:click={() => act.newItem('folder')}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><line x1="12" y1="11" x2="12" y2="17"/><line x1="9" y1="14" x2="15" y2="14"/></svg>
      {$t('newFolder')}
    </button>
    <button on:click={() => act.newItem('file')}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="12" x2="12" y2="18"/><line x1="9" y1="15" x2="15" y2="15"/></svg>
      {$t('newTextFile')}
    </button>
    {#if compare}
      <hr class="menu-sep" />
      <button on:click={act.sendDiff} disabled={!diffCount} title={diffCount ? null : $t('sendDiffNoneHint')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="7" height="16" rx="1"/><rect x="14" y="4" width="7" height="16" rx="1"/>{#if side === 'local'}<polyline points="9 9 12 12 9 15"/>{:else}<polyline points="15 9 12 12 15 15"/>{/if}</svg>
        {side === 'local' ? $t('sendDiffMenuUpload') : $t('sendDiffMenuDownload')}{#if !diffCount}&nbsp;{$t('sendDiffNone')}{/if}
      </button>
    {/if}
  {:else}
    {#if fromSearch}
      <!-- Search results only: jump to / copy the result's location -->
      <button on:click={() => act.goToResult(entry)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><polyline points="12 10 15 13 12 16"/><line x1="8" y1="13" x2="15" y2="13"/></svg>
        {entry?.isDir ? $t('openFolderLocation') : $t('goToFileLocation')}
      </button>
      <button on:click={() => act.copyResultPath(entry)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
        {$t('copyPath')}
      </button>
      <hr class="menu-sep" />
    {/if}
    {#if entry?.isDir}
      <button on:click={act.dirSize}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21.21 15.89A10 10 0 1 1 8 2.83"/><path d="M22 12A10 10 0 0 0 12 2v10z"/></svg>
        {$t('computeDirSize')}
      </button>
      <hr class="menu-sep" />
    {/if}
    {#if !entry?.isDir}
      <!-- Open with the system's default application (stores/openfile.js) -->
      <button on:click={act.open}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
        {$t('openFile')}
      </button>
      <button on:click={act.preview} title={$t($settings?.previewSpaceMode === 'mixed' ? 'previewMenuHintMixed' : 'previewMenuHintHold')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
        {$t('previewMenu')}
      </button>
      <hr class="menu-sep" />
    {/if}
    {#if favKey}
      <button on:click={() => act.toggleFavorite(isFav)}>
        <svg viewBox="0 0 24 24" fill="{isFav ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
        {isFav ? $t('removeFavorite') : $t('addFavorite')}
      </button>
      <hr class="menu-sep" />
    {/if}
    <button on:click={act.rename}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
      {$t('rename')}
    </button>
    <button class="accent" on:click={act.transfer}>
      {#if side === 'local'}
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>
      {:else}
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
      {/if}
      <span class="ctx-label">{$t('transfer')}</span>
    </button>
    <!-- Scheduled start (v1.8.2 #174): the whole queue, these files included -->
    <button on:click={act.transferLater}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="13" r="8"/><polyline points="12 9 12 13 14.5 15"/></svg>
      {$t('schedTransferLater')}
    </button>
    {#if compare && !fromSearch}
      <button on:click={act.sendDiff} disabled={!diffCount} title={diffCount ? null : $t('sendDiffNoneHint')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="7" height="16" rx="1"/><rect x="14" y="4" width="7" height="16" rx="1"/>{#if side === 'local'}<polyline points="9 9 12 12 9 15"/>{:else}<polyline points="15 9 12 12 15 15"/>{/if}</svg>
        {side === 'local' ? $t('sendDiffMenuUpload') : $t('sendDiffMenuDownload')}{#if !diffCount}&nbsp;{$t('sendDiffNone')}{/if}
      </button>
    {/if}
    <button on:click={() => act.newItemIn('folder')}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><line x1="12" y1="11" x2="12" y2="17"/><line x1="9" y1="14" x2="15" y2="14"/></svg>
      {$t('newFolder')}
    </button>
    <button on:click={() => act.newItemIn('file')}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="12" x2="12" y2="18"/><line x1="9" y1="15" x2="15" y2="15"/></svg>
      {$t('newTextFile')}
    </button>
    <hr class="menu-sep" />
    <button on:click={act.cut}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="6" cy="20" r="2"/><circle cx="6" cy="4" r="2"/><line x1="6" y1="6" x2="6" y2="18"/><line x1="6" y1="12" x2="18" y2="4"/><line x1="6" y1="12" x2="18" y2="20"/></svg>
      {$t('cut')}
    </button>
    <button on:click={act.copy}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
      {$t('copy')}
    </button>
    {#if canPaste}
      <button on:click={act.paste}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><rect x="8" y="2" width="8" height="4" rx="1"/></svg>
        {$t('pasteHere')}
      </button>
    {/if}
    <hr class="menu-sep" />
    <button class="danger" on:click={act.delete}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/></svg>
      {$t('delete')}
    </button>
  {/if}
</div>

<style>
.context-menu {
  position: fixed;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 6px;
  box-shadow: 0 8px 24px rgba(0,0,0,0.3);
  z-index: 1000;
  overflow: hidden;
  min-width: 160px;
}
.context-menu button {
  display: flex; align-items: center; gap: 8px;
  width: 100%; background: none; border: none;
  color: var(--text-primary); padding: 8px 14px;
  font-size: 13px; text-align: left; cursor: pointer;
  transition: background 0.1s;
}
.context-menu button:hover:not(:disabled) { background: var(--bg-hover); }
.context-menu button:disabled { opacity: 0.45; cursor: default; }
.context-menu button svg { width: 14px; height: 14px; flex-shrink: 0; }
.context-menu button.danger { color: var(--danger); }
/* Transfer = the main action of the menu: accent colour (icon solid, label in
   gradient text when the gradient accent is on - never on the button itself,
   -webkit-text-fill-color would hide the SVG). */
.context-menu button.accent { color: var(--accent); font-weight: 600; }
.context-menu button.accent:hover { background: var(--accent-subtle-bg); }
:global(html[data-accent-gradient]) .context-menu button.accent .ctx-label {
  background: var(--accent-gradient);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}
.menu-sep { border: none; border-top: 1px solid var(--border); margin: 3px 0; }
</style>
