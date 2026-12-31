<script>
  // Round "?": hover / focus shows the hint text (i18n key). In the Settings
  // it uses SettingsPanel's shared tooltip; elsewhere (Sites window, v1.8.2
  // #188) its own, moved to <body> so no scrolling box clips it and no
  // transformed / blurred parent shifts its fixed position. Same placement:
  // beside the "?", never under the pointer. "?" always means hover help,
  // never a click (the base round look, .help-btn, is global in style.css).
  import { getContext, onDestroy } from 'svelte';
  import { t } from '../i18n/index.js';

  export let key;              // i18n key of the hint text
  export let vars = undefined; // {name: value} replacing {name} in the text

  const ctx = getContext('settings');
  let tip = null;

  const GAP = 36;
  const MAX_W = 320;
  function open(e) {
    if (ctx) return ctx.openHint(e, key, vars);
    const r = e.currentTarget.getBoundingClientRect();
    const above = r.top > window.innerHeight / 2;
    const left = r.right + GAP + MAX_W > window.innerWidth - 8;
    let text = $t(key);
    for (const [k, v] of Object.entries(vars || {})) text = text.replace(`{${k}}`, v);
    tip = { text, x: left ? r.left - GAP : r.right + GAP, y: above ? r.bottom + 6 : r.top - 6, above, left };
  }
  function close() {
    if (ctx) return ctx.closeHint();
    tip = null;
  }

  function toBody(node) {
    document.body.appendChild(node);
    return { destroy() { node.remove(); } };
  }
  onDestroy(() => { tip = null; });
</script>

<button
  type="button"
  class="help-btn hint-btn"
  aria-label={$t(key)}
  on:mouseenter={open}
  on:mouseleave={close}
  on:focus={open}
  on:blur={close}
>?</button>

{#if tip}
  <div use:toBody class="hint-tip own-hint-tip" class:above={tip.above} class:left={tip.left} style="left: {tip.x}px; top: {tip.y}px">{tip.text}</div>
{/if}

<style>
.hint-btn { cursor: help; }
.own-hint-tip {
  position: fixed;
  z-index: 6000;
  max-width: 320px;
  background: var(--bg-secondary);
  border: 1px solid var(--accent);
  border-radius: 6px;
  box-shadow: 0 6px 24px rgba(0,0,0,0.35);
  padding: 8px 12px;
  font-size: 12px;
  font-weight: 400;
  line-height: 1.5;
  color: var(--text-primary);
  white-space: pre-line;
  text-align: left;
  pointer-events: none;
}
.own-hint-tip.above { transform: translateY(-100%); }
.own-hint-tip.left { transform: translateX(-100%); }
.own-hint-tip.left.above { transform: translate(-100%, -100%); }
</style>
