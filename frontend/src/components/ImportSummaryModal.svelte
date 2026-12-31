<script>
  // Site import summary (v1.8.2 #184): what the chosen file holds, before
  // anything is created. One line per site, grouped by folder, checked by
  // default except the sites already saved (same name, protocol, host, port
  // and user: greyed, never imported twice) and the ones whose connection is
  // already saved under another name (sameAs: importable but unchecked, with
  // a small warning that only the name differs). Tags: "already saved", "no
  // password" (normal sites of a plain export: the password is typed later),
  // "not supported" (FileZilla XML, #185: a protocol or login GlideFTP lacks).
  // A folder's check box = all the sites inside it. Passwords stay in Go.
  import { t } from '../i18n/index.js';
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { dialogKeys } from '../utils/dialogKeys.js';
  import { buildSiteRows } from '../utils/siteTree.js';

  export let preview;              // { format, entries } from PreviewImport
  export let onConfirm = () => {}; // (indexes) => void
  export let onCancel = () => {};

  // siteTree works on sites with an id and a folder
  $: items = preview.entries.map(e => ({ ...e, id: 'i' + e.index }));
  $: rows = buildSiteRows(items, []);
  // Not importable: already saved, or something GlideFTP can't use (FileZilla)
  const blocked = (e) => e.duplicate || !!e.unsupported;
  $: selectable = items.filter(e => !blocked(e));

  let selected = new Set();
  let ready = false;
  $: if (!ready && items) { selected = new Set(selectable.filter(e => !e.sameAs).map(e => e.index)); ready = true; }

  const inside = (folder) => selectable.filter(e => e.folder === folder || e.folder.startsWith(folder + '/'));
  function folderState(folder, sel) {
    const list = inside(folder);
    const n = list.filter(e => sel.has(e.index)).length;
    return { empty: !list.length, all: list.length > 0 && n === list.length, partial: n > 0 && n < list.length };
  }
  function toggleSite(e) {
    if (blocked(e)) return;
    selected = new Set(selected);
    if (selected.has(e.index)) selected.delete(e.index); else selected.add(e.index);
  }
  function toggleFolder(folder) {
    const list = inside(folder);
    const all = list.every(e => selected.has(e.index));
    selected = new Set(selected);
    for (const e of list) { if (all) selected.delete(e.index); else selected.add(e.index); }
  }
  $: allChecked = selectable.length > 0 && selectable.every(e => selected.has(e.index));
  $: noneChecked = selected.size === 0;
  function toggleAll() {
    selected = allChecked ? new Set() : new Set(selectable.map(e => e.index));
  }

  $: dupCount = items.filter(e => e.duplicate).length;
  $: sameCount = items.filter(e => e.sameAs && !blocked(e)).length;
  $: noPassCount = items.filter(e => e.noPassword && !blocked(e)).length;
  $: unsupCount = items.filter(e => e.unsupported && !e.duplicate).length;
  $: summary = [
    (items.length === 1 ? $t('imFoundOne') : $t('imFoundMany').replace('{n}', items.length)),
    dupCount ? (dupCount === 1 ? $t('imDupOne') : $t('imDupMany').replace('{n}', dupCount)) : '',
    sameCount ? (sameCount === 1 ? $t('imSameOne') : $t('imSameMany').replace('{n}', sameCount)) : '',
    noPassCount ? (noPassCount === 1 ? $t('imNoPassOne') : $t('imNoPassMany').replace('{n}', noPassCount)) : '',
    unsupCount ? (unsupCount === 1 ? $t('imUnsupOne') : $t('imUnsupMany').replace('{n}', unsupCount)) : '',
  ].filter(Boolean).join(' · ');

  function confirm() {
    if (!selected.size) return;
    onConfirm([...selected].sort((a, b) => a - b));
  }
</script>

<div class="im-overlay">
  <div
    class="im-box"
    role="dialog"
    aria-modal="true"
    aria-label={$t('imTitle')}
    use:trapFocus
    use:dialogKeys={{ onEscape: onCancel, focus: false }}
    in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }}
    out:jellyZoom|global={{ enabled: $animationsOn }}
  >
    <div class="im-head">
      <div class="im-title">{$t('imTitle')}</div>
      <span class="im-format">{$t('imFormat_' + preview.format.replace('-', '_'))}</span>
    </div>
    <div class="im-summary">{summary}</div>

    <button type="button" class="im-all" disabled={!selectable.length} on:click={toggleAll}>
      <span class="im-check" class:checked={allChecked} class:partial={!allChecked && !noneChecked}>
        {#if allChecked}<svg viewBox="0 0 12 12" fill="none" stroke="white" stroke-width="2.5"><polyline points="2,6 5,9 10,3"/></svg>{/if}
      </span>
      {$t('exportSelectAll')}
    </button>

    <div class="im-list">
      {#each rows as row (row.kind === 'folder' ? 'f:' + row.path : 's:' + row.site.id)}
        {#if row.kind === 'folder'}
          {@const fs = folderState(row.path, selected)}
          <button type="button" class="im-row im-folder" style="padding-left: {10 + row.depth * 16}px" disabled={fs.empty} on:click={() => toggleFolder(row.path)}>
            <span class="im-check" class:checked={fs.all} class:partial={fs.partial}>
              {#if fs.all}<svg viewBox="0 0 12 12" fill="none" stroke="white" stroke-width="2.5"><polyline points="2,6 5,9 10,3"/></svg>{/if}
            </span>
            <svg class="im-folder-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>
            <span class="im-name">{row.name}</span>
            <span class="im-count">{row.count}</span>
          </button>
        {:else}
          {@const e = row.site}
          <button type="button" class="im-row" class:dup={blocked(e)} style="padding-left: {10 + row.depth * 16}px" disabled={blocked(e)} on:click={() => toggleSite(e)}>
            <span class="im-check" class:checked={selected.has(e.index)}>
              {#if selected.has(e.index)}<svg viewBox="0 0 12 12" fill="none" stroke="white" stroke-width="2.5"><polyline points="2,6 5,9 10,3"/></svg>{/if}
            </span>
            <span class="im-proto">{(e.protocol || 'ftp').toUpperCase()}</span>
            <span class="im-site">
              <span class="im-name">{e.name || e.host}</span>
              <span class="im-host">{e.user ? e.user + '@' : ''}{e.host}:{e.port}</span>
              {#if e.sameAs && !blocked(e)}
                <span class="im-same">{$t('imSameNote').replace('{name}', e.sameAs)}</span>
              {/if}
            </span>
            {#if e.duplicate}
              <span class="im-tag" title={$t('imDupHint')}>{$t('imTagDup')}</span>
            {:else if e.sameAs && !e.unsupported}
              <span class="im-tag warn" title={$t('imSameHint').replace('{name}', e.sameAs)}>{$t('imTagSame')}</span>
            {:else if e.unsupported}
              <span class="im-tag" title={$t('imUnsup_' + e.unsupported)}>{$t('imTagUnsup')}</span>
            {:else if e.noPassword}
              <span class="im-tag warn" title={$t('imNoPassHint')}>{$t('imTagNoPass')}</span>
            {/if}
          </button>
        {/if}
      {/each}
    </div>

    <div class="im-actions">
      <button type="button" class="im-cancel" on:click={onCancel}>{$t('cancel')}</button>
      <button type="button" class="im-ok" disabled={!selected.size} on:click={confirm}>
        {selected.size === 1 ? $t('imImportOne') : $t('imImportMany').replace('{n}', selected.size)}
      </button>
    </div>
  </div>
</div>

<style>
  .im-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.65);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 650;
  }
  .im-box {
    width: 520px;
    max-width: 94vw;
    max-height: 82vh;
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 20px 22px 16px;
    display: flex;
    flex-direction: column;
    gap: 10px;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5);
  }
  .im-head { display: flex; align-items: center; gap: 10px; }
  .im-title { font-size: 15px; font-weight: 600; color: var(--text-primary); flex: 1; }
  .im-format {
    font-size: 11px;
    font-weight: 600;
    color: var(--accent);
    background: var(--accent-subtle-bg);
    border-radius: 10px;
    padding: 3px 9px;
    white-space: nowrap;
  }
  .im-summary { font-size: 12.5px; color: var(--text-secondary); }
  .im-all, .im-row {
    display: flex;
    align-items: center;
    gap: 9px;
    width: 100%;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 13px;
    text-align: left;
    cursor: pointer;
  }
  .im-all { padding: 6px 10px; color: var(--accent); font-weight: 500; border-bottom: 1px solid var(--border); }
  .im-all:disabled { opacity: 0.5; cursor: default; }
  .im-list {
    overflow-y: auto;
    min-height: 60px;
    border: 1px solid var(--border-subtle, var(--border));
    border-radius: 8px;
    padding: 4px 0;
  }
  .im-row { padding: 7px 10px; border-radius: 0; }
  .im-row:hover:not(:disabled) { background: var(--bg-hover); }
  .im-row:disabled { cursor: default; }
  .im-row.dup { opacity: 0.55; }
  .im-folder { font-weight: 600; }
  .im-folder:disabled { opacity: 0.55; }
  .im-folder-icon { width: 15px; height: 15px; color: var(--accent); flex-shrink: 0; }
  .im-check {
    width: 16px;
    height: 16px;
    border-radius: 3px;
    border: 2px solid var(--border);
    background: var(--bg-input);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }
  .im-check.checked { background: var(--accent-bg) border-box; border-color: transparent; }
  .im-check.partial { border-color: var(--accent); }
  .im-check.partial::after { content: ''; width: 8px; height: 2px; border-radius: 1px; background: var(--accent); }
  .im-check svg { width: 10px; height: 10px; }
  .im-proto {
    font-size: 10px;
    font-weight: 700;
    background: var(--accent-bg);
    color: white;
    padding: 2px 5px;
    border-radius: 3px;
    flex-shrink: 0;
  }
  .im-site { display: flex; flex-direction: column; flex: 1; min-width: 0; }
  .im-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; flex: 1; min-width: 0; }
  .im-host { font-size: 11px; color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .im-count {
    font-size: 11px;
    color: var(--text-muted);
    background: var(--bg-button);
    border-radius: 8px;
    padding: 1px 7px;
    font-weight: 400;
  }
  .im-tag {
    font-size: 10.5px;
    color: var(--text-muted);
    border: 1px solid var(--border);
    border-radius: 9px;
    padding: 1px 7px;
    white-space: nowrap;
    flex-shrink: 0;
  }
  .im-tag.warn { color: #e0a030; border-color: currentColor; }
  .im-same { font-size: 11px; color: #e0a030; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .im-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 4px; }
  .im-cancel, .im-ok { border-radius: 6px; font-size: 13px; padding: 7px 14px; cursor: pointer; }
  .im-cancel { background: var(--bg-button); border: 1px solid var(--border); color: var(--text-secondary); }
  .im-cancel:hover { background: var(--bg-button-hover); }
  .im-ok { background: var(--accent-bg); border: 1px solid transparent; color: white; font-weight: 600; }
  .im-ok:hover:not(:disabled) { background: var(--accent-hover-bg); }
  .im-ok:disabled { opacity: 0.45; cursor: default; }
</style>
