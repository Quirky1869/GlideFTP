<script>
  // PDF pages of the quick preview, drawn by pdf.js (loaded only when a PDF
  // is previewed). Pages one under the other, fitted to the width.
  import { onMount, onDestroy } from 'svelte';
  import { t } from '../i18n/index.js';

  export let data;                 // the PDF, base64
  export let onError = () => {};   // (message) the PDF can't be read

  const MAX_PAGES = 100;
  let container;
  let pages = 0;
  let loading = true;
  let doc = null;
  let destroyed = false;

  onMount(async () => {
    try {
      const pdfjs = await import('pdfjs-dist/legacy/build/pdf.mjs');
      const workerUrl = (await import('pdfjs-dist/legacy/build/pdf.worker.min.mjs?url')).default;
      pdfjs.GlobalWorkerOptions.workerSrc = workerUrl;
      const bin = atob(data);
      const bytes = new Uint8Array(bin.length);
      for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
      // isEvalSupported: false = no generated code for fonts; pdf.js never
      // runs the scripts of a PDF anyway.
      doc = await pdfjs.getDocument({ data: bytes, isEvalSupported: false }).promise;
      if (destroyed) { doc.destroy(); return; }
      pages = doc.numPages;
      loading = false;
      const dpr = window.devicePixelRatio || 1;
      const width = Math.max(200, Math.min(900, container.clientWidth - 40));
      for (let i = 1; i <= Math.min(pages, MAX_PAGES); i++) {
        if (destroyed) return;
        const page = await doc.getPage(i);
        const base = page.getViewport({ scale: 1 });
        const scale = Math.min(width / base.width, 2);
        const vp = page.getViewport({ scale: scale * dpr });
        const canvas = document.createElement('canvas');
        canvas.width = Math.floor(vp.width);
        canvas.height = Math.floor(vp.height);
        canvas.style.width = Math.floor(vp.width / dpr) + 'px';
        canvas.style.height = Math.floor(vp.height / dpr) + 'px';
        container.appendChild(canvas);
        await page.render({ canvasContext: canvas.getContext('2d'), viewport: vp }).promise;
      }
    } catch (e) {
      if (!destroyed) onError(String(e?.message || e));
    }
  });

  onDestroy(() => {
    destroyed = true;
    doc?.destroy();
  });
</script>

<div class="pdf-pages" bind:this={container}>
  {#if loading}<div class="pdf-state">{$t('previewLoading')}</div>{/if}
</div>
{#if pages > MAX_PAGES}<div class="pdf-note">{$t('previewPdfPages').replace('{n}', MAX_PAGES).replace('{total}', pages)}</div>{/if}

<style>
  .pdf-pages {
    flex: 1;
    min-height: 0;
    overflow: auto;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
    padding: 18px 20px;
  }
  .pdf-pages :global(canvas) {
    flex-shrink: 0;
    background: white;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4);
  }
  .pdf-state { color: var(--text-muted); font-size: 14px; margin: auto; }
  .pdf-note {
    padding: 8px 16px;
    border-top: 1px solid var(--border);
    color: var(--text-muted);
    font-size: 12px;
    text-align: center;
  }
</style>
