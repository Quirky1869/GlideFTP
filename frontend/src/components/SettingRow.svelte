<script>
  // One row of the Settings: label, "?" hint, ↺ reset, then its control.
  //   <SettingRow setting="showHiddenFiles" value={form.showHiddenFiles} toggle />
  //   <SettingRow setting="defaultPort" value={form.defaultPort}> ...stepper... </SettingRow>
  //   <SettingRow label="releaseNotes"> ...button... </SettingRow>   (no ↺)
  // `setting` = the form key: gives the label, the hint ("<label>Hint"), the ↺
  // (shown while value ≠ default) and the switch. SettingsPanel provides
  // openHint / closeHint / resetSetting / toggle / DEFAULTS by context.
  import { getContext } from 'svelte';
  import { t } from '../i18n/index.js';
  import HintButton from './HintButton.svelte';

  export let setting = null;         // form key; null = no ↺ / switch
  export let label = setting;        // i18n key of the label
  export let hint = undefined;       // i18n key; default "<label>Hint"; false = no "?"
  export let hintVars = undefined;   // {n: 8} for a hint text holding {n}
  export let value = undefined;      // current value of `setting`
  export let changed = undefined;    // overrides "value ≠ default" for the ↺
  export let onReset = undefined;    // overrides resetSetting(setting)
  export let reset = true;           // false = never a ↺
  export let toggle = false;         // on/off switch bound to `setting`
  export let sub = false;            // depends on the row above: indented
  export let disabled = false;       // greyed, not clickable

  const ctx = getContext('settings');

  $: hintKey = hint === false ? null : (hint || `${label}Hint`);
  $: hasReset = reset && !!(onReset || setting);
  $: isChanged = changed !== undefined ? changed : value !== ctx.DEFAULTS[setting];

  function doReset() {
    if (onReset) onReset();
    else ctx.resetSetting(setting);
  }
</script>

<div class="setting-row" class:sub-row={sub} class:row-disabled={disabled}>
  <!-- |self|preventDefault: clicking the text must not "click" the ? or ↺ inside -->
  <label on:click|self|preventDefault>{$t(label)}{#if $$slots.label}{' '}<slot name="label" />{/if}{#if hintKey}{' '}<HintButton key={hintKey} vars={hintVars} />{/if}<slot name="after-hint" />{#if hasReset}{' '}<button class="reset-btn" hidden={!isChanged} on:click|stopPropagation={doReset} title={$t('resetToDefault')}>↺</button>{/if}</label>
  {#if toggle}
    <button
      type="button"
      class="sw"
      class:on={value}
      on:click={() => ctx.toggle(setting)}
      aria-pressed={value}
    ><span class="sw-knob"></span></button>
  {/if}
  <slot />
</div>

<style>
.setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  min-height: 52px;
  padding: 10px 16px;
  box-sizing: border-box;
  border-top: 1px solid var(--border);
}
.setting-row.sub-row { padding-left: 32px; }

.setting-row label:first-child {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  flex: 1;
}
.setting-row.sub-row label:first-child { font-weight: 500; }

.row-disabled { opacity: 0.4; pointer-events: none; }

.reset-btn {
  background: none;
  border: none;
  color: var(--text-muted);
  cursor: pointer;
  font-size: 13px;
  padding: 0 3px;
  opacity: 0.45;
  transition: opacity 0.1s, color 0.1s;
  vertical-align: middle;
  line-height: 1;
}
.reset-btn:hover { opacity: 1; color: var(--accent); }

/* ── Toggle switch ── */
.sw {
  position: relative;
  width: 42px;
  height: 24px;
  border-radius: 24px;
  background: var(--border);
  border: none;
  cursor: pointer;
  flex-shrink: 0;
  padding: 0;
  transition: background 0.2s;
  outline: none;
}
.sw.on { background: var(--accent-bg); }
.sw:focus-visible { box-shadow: 0 0 0 2px var(--accent); }

.sw-knob {
  position: absolute;
  width: 18px;
  height: 18px;
  background: white;
  border-radius: 50%;
  top: 3px;
  left: 3px;
  transition: transform 0.2s;
  pointer-events: none;
}
.sw.on .sw-knob { transform: translateX(18px); }
</style>
