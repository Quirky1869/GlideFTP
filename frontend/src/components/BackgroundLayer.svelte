<script>
  // Window background picture (v1.8.2 #188): a fixed layer behind the whole
  // app - the theme's colour, the picture with its effects, then the smoke
  // veil. Switching tabs crossfades from one site's picture to the other
  // (animations setting). Sets on <html>: data-bg (a picture is shown) and
  // data-bg-connected + --bg-panel-alpha (panels let it show through) and
  // --bg-card-alpha (the home screen's connection card), see the end of
  // style.css.
  import { fade } from 'svelte/transition';
  import { onDestroy } from 'svelte';
  import { activeBackground, backgroundConnected, backgroundImage } from '../stores/background.js';
  import { settings, animationsOn } from '../stores/settings.js';
  import { bgFilter, bgFit, smokeBackground } from '../utils/background.js';

  let url = '';
  let shown = null; // background whose picture is loaded
  let req = 0;
  $: load($activeBackground);
  async function load(bg) {
    const n = ++req;
    if (!bg) { url = ''; shown = null; return; }
    const u = await backgroundImage(bg.image);
    if (n !== req) return;
    url = u;
    shown = u ? bg : null;
  }

  $: fit = bgFit(shown?.fit, shown?.tile);
  $: pad = shown ? shown.blur * 2 : 0; // blurred edges stay off screen

  $: panelAlpha = $settings?.backgroundPanelOpacity ?? 85;
  $: cardAlpha = $settings?.backgroundCardOpacity ?? 100;
  $: {
    const root = document.documentElement;
    if (shown) root.setAttribute('data-bg', ''); else root.removeAttribute('data-bg');
    if (shown && $backgroundConnected) root.setAttribute('data-bg-connected', '');
    else root.removeAttribute('data-bg-connected');
    root.style.setProperty('--bg-panel-alpha', String(panelAlpha));
    root.style.setProperty('--bg-card-alpha', String(cardAlpha));
  }
  onDestroy(() => {
    document.documentElement.removeAttribute('data-bg');
    document.documentElement.removeAttribute('data-bg-connected');
  });
</script>

{#if shown}
  <div class="bg-layer" aria-hidden="true">
    {#key url}
      <div
        class="bg-pic"
        style:inset="-{pad}px"
        style:background-image="url({url})"
        style:background-size={fit.size}
        style:background-repeat={fit.repeat}
        style:background-position={fit.position}
        style:filter={bgFilter(shown)}
        style:opacity={shown.opacity / 100}
        transition:fade={{ duration: $animationsOn ? 450 : 0 }}
      ></div>
    {/key}
    {#if shown.smoke > 0}
      <div class="bg-smoke" style:background={smokeBackground(shown)} style:opacity={shown.smoke / 100}></div>
    {/if}
  </div>
{/if}

<style>
  .bg-layer {
    position: fixed;
    inset: 0;
    z-index: 0;
    overflow: hidden;
    pointer-events: none;
    background: var(--bg-solid-primary);
  }
  .bg-pic, .bg-smoke {
    position: absolute;
    inset: 0;
  }
</style>
