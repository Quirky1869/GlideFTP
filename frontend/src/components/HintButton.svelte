<script>
  // Round "?" of the Settings: hover / focus shows the hint text (i18n key)
  // in SettingsPanel's shared tooltip. "?" always means hover help, never a
  // click (the base round look, .help-btn, is global in style.css).
  import { getContext } from 'svelte';
  import { t } from '../i18n/index.js';

  export let key;              // i18n key of the hint text
  export let vars = undefined; // {name: value} replacing {name} in the text

  const { openHint, closeHint } = getContext('settings');
  const open = (e) => openHint(e, key, vars);
</script>

<button
  type="button"
  class="help-btn hint-btn"
  aria-label={$t(key)}
  on:mouseenter={open}
  on:mouseleave={closeHint}
  on:focus={open}
  on:blur={closeHint}
>?</button>

<style>
.hint-btn { cursor: help; }
</style>
