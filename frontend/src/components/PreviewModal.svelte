<script>
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  // Quick preview window (Space in a file panel): an image, a PDF or the
  // start of a text file. Space handling is in stores/preview.js; Escape /
  // ✕ / click outside close it too.
  import { onMount, onDestroy } from 'svelte';
  import { t } from '../i18n/index.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { formatBytes } from '../stores/transfers.js';
  import { preview, closePreview } from '../stores/preview.js';
  import { openEntry } from '../stores/openfile.js';
  import PdfView from './PdfView.svelte';
  import { latched } from '../utils/latched.js';

  // Contents read from the last shown preview: the box is still on screen
  // during its closing animation, when $preview is already null (#183).
  const shown = latched(preview);

  let box;
  // Focus goes back to the file panel as soon as the preview closes (not at
  // the end of its closing animation), so the arrow keys move to the next
  // file right away (v1.8.2 #177). Right-click "Quick preview": the menu item
  // is gone, so the panel of that side is used.
  let previousFocus = null;
  let side = null;
  onMount(() => {
    previousFocus = document.activeElement;
    side = $preview?.side;
    box?.focus();
  });
  const unsubscribe = preview.subscribe((v) => {
    if (v || !box) return;
    let target = previousFocus;
    if (!target?.isConnected || target === document.body || box.contains(target)) {
      target = document.querySelector(`.browser[data-side="${side}"]`);
    }
    target?.focus({ preventScroll: true });
  });
  onDestroy(unsubscribe);

  // PDF that pdf.js could not read: shown like an unsupported file
  let pdfError = '';
  let lastEntry = null;
  $: if (p?.entry !== lastEntry) { lastEntry = p?.entry; pdfError = ''; }

  function onKeydown(e) {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      closePreview();
    }
  }

  function openWithApp() {
    const { side, entry } = $preview;
    closePreview();
    openEntry(side, entry);
  }

  $: p = $shown;
  $: r = p?.result;
</script>

<div class="pv-overlay" on:click|self={closePreview}>
  <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }}
    class="pv-box"
    bind:this={box}
    tabindex="-1"
    role="dialog"
    aria-label={$t('previewTitle')}
    use:trapFocus
    on:keydown={onKeydown}
  >
    <div class="pv-header">
      <span class="pv-name" title={p.entry.path}>{p.entry.name}</span>
      {#if r?.size || p.entry.size}<span class="pv-size">{formatBytes(r?.size || p.entry.size)}</span>{/if}
      {#if r?.truncated}<span class="pv-note">{$t('previewTruncated')}</span>{/if}
      <button class="pv-x" on:click={closePreview} title={$t('previewClose')} aria-label={$t('previewClose')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
      </button>
    </div>
    <div class="pv-body" class:is-text={r?.kind === 'text' || (r?.kind === 'pdf' && !pdfError)}>
      {#if p.state === 'loading'}
        <div class="pv-state">
          <svg class="pv-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
          {$t('previewLoading')}
        </div>
      {:else if p.state === 'error'}
        <div class="pv-state pv-error">{$t('previewError')} : {p.error}</div>
      {:else if r.kind === 'image'}
        <img src={r.data} alt={p.entry.name} />
      {:else if r.kind === 'pdf' && !pdfError}
        {#key p.entry.path}
          <PdfView data={r.data} onError={(msg) => pdfError = msg} />
        {/key}
      {:else if r.kind === 'text'}
        <pre>{r.data}</pre>
      {:else}
        <div class="pv-state">
          {pdfError ? `${$t('previewError')} : ${pdfError}` : r.kind === 'tooLarge' ? $t('previewTooLarge') : $t('previewUnsupported')}
          <button class="pv-open" on:click={openWithApp}>{$t('previewOpenWithApp')}</button>
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  .pv-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.65);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 4700; /* above Settings, under the shortcuts window (4800) */
  }
  .pv-box {
    background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box,
                var(--accent-gradient) border-box;
    border: 1px solid transparent;
    border-radius: 12px;
    width: 80vw;
    height: 80vh;
    display: flex;
    flex-direction: column;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5);
    outline: none;
    overflow: hidden;
  }
  .pv-header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 14px 10px 20px;
    border-bottom: 1px solid var(--border);
    min-width: 0;
  }
  .pv-name {
    font-size: 15px;
    font-weight: 700;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .pv-size { font-size: 12px; color: var(--text-muted); white-space: nowrap; }
  .pv-note { font-size: 12px; color: var(--accent); white-space: nowrap; }
  .pv-x {
    margin-left: auto;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    background: none;
    border: 1px solid transparent;
    border-radius: 6px;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0;
  }
  .pv-x svg { width: 18px; height: 18px; }
  .pv-x:hover, .pv-x:focus-visible { color: var(--text-primary); background: var(--bg-hover); outline: none; }
  .pv-body {
    flex: 1;
    min-height: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
    background: var(--bg-primary);
  }
  .pv-body.is-text { align-items: stretch; justify-content: stretch; padding: 0; flex-direction: column; }
  .pv-body img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    /* checkerboard behind transparent images */
    background: repeating-conic-gradient(#ffffff10 0% 25%, transparent 0% 50%) 0 0 / 16px 16px;
  }
  pre {
    flex: 1;
    margin: 0;
    padding: 14px 18px;
    overflow: auto;
    font-family: ui-monospace, 'DejaVu Sans Mono', Consolas, monospace;
    font-size: 12.5px;
    line-height: 1.5;
    color: var(--text-primary);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    user-select: text;
  }
  .pv-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
    color: var(--text-muted);
    font-size: 14px;
    text-align: center;
  }
  .pv-error { color: var(--danger); }
  .pv-spin { width: 26px; height: 26px; animation: pv-rot 0.8s linear infinite; }
  @keyframes pv-rot { to { transform: rotate(360deg); } }
  .pv-open {
    background: var(--accent-bg);
    color: white;
    border: none;
    border-radius: 6px;
    padding: 7px 16px;
    font-size: 13px;
    cursor: pointer;
  }
  .pv-open:hover { background: var(--accent-hover-bg); }
</style>
