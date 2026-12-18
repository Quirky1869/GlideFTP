<script>
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  // Keyboard shortcuts window (F1 or the keyboard button next to the logo).
  // The list lives in utils/shortcuts.js.
  import { t } from '../i18n/index.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { SHORTCUT_GROUPS } from '../utils/shortcuts.js';

  export let onClose;

  const keyLabel = (k, tr) => (/^k[A-Z]/.test(k) ? tr(k) : k);
</script>

<div class="sc-overlay" on:click|self={onClose}>
  <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }} class="sc-box" use:trapFocus role="dialog" aria-label={$t('shortcutsTitle')}>
    <div class="sc-header">
      <h2>{$t('shortcutsTitle')}</h2>
      <button class="sc-x" on:click={onClose} title={$t('shortcutsClose')} aria-label={$t('shortcutsClose')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
      </button>
    </div>
    <div class="sc-body">
      {#each SHORTCUT_GROUPS as group}
        <section class="sc-group">
          <h3>{$t(group.title)}</h3>
          {#each group.items as item}
            <div class="sc-row">
              <span class="sc-keys">
                {#each item.keys as combo, ci}
                  {#if ci > 0}<span class="sc-or">/</span>{/if}
                  {#each combo as k, ki}
                    {#if ki > 0}<span class="sc-plus">+</span>{/if}
                    <kbd>{keyLabel(k, $t)}</kbd>
                  {/each}
                {/each}
              </span>
              <span class="sc-label">{$t(item.label)}</span>
            </div>
          {/each}
        </section>
      {/each}
    </div>
  </div>
</div>

<style>
  .sc-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.65);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 4800; /* above Settings, under the release notes (4900) and NotifyModal (5000) */
  }
  .sc-box {
    background: linear-gradient(var(--bg-secondary), var(--bg-secondary)) padding-box,
                var(--accent-gradient) border-box;
    border: 1px solid transparent;
    border-radius: 12px;
    width: 820px;
    max-width: 94vw;
    max-height: 86vh;
    display: flex;
    flex-direction: column;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5);
  }
  .sc-header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 14px 14px 12px 20px;
    border-bottom: 1px solid var(--border);
  }
  .sc-header h2 { flex: 1; margin: 0; font-size: 17px; color: var(--text-primary); }
  .sc-x {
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
  .sc-x svg { width: 18px; height: 18px; }
  .sc-x:hover, .sc-x:focus-visible { color: var(--text-primary); background: var(--bg-hover); outline: none; }
  .sc-body {
    overflow-y: auto;
    padding: 6px 20px 18px;
    columns: 2;
    column-gap: 28px;
  }
  /* a group never splits between the two columns */
  .sc-group { break-inside: avoid; }
  .sc-group h3 {
    margin: 0 0 6px;
    padding-top: 14px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--accent);
  }
  .sc-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 5px 0;
    border-bottom: 1px solid var(--border-subtle);
    font-size: 13px;
  }
  .sc-keys {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 3px;
    flex-shrink: 0;
    min-width: 150px;
  }
  .sc-label { color: var(--text-secondary); }
  kbd {
    display: inline-block;
    min-width: 20px;
    padding: 2px 7px;
    border: 1px solid var(--border);
    border-bottom-width: 2px;
    border-radius: 5px;
    background: var(--bg-primary);
    color: var(--text-primary);
    font-family: inherit;
    font-size: 11.5px;
    font-weight: 600;
    text-align: center;
    white-space: nowrap;
  }
  .sc-plus, .sc-or { color: var(--text-muted); font-size: 11px; }
  .sc-or { margin: 0 3px; }
</style>
