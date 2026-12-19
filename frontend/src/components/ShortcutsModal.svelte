<script>
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  // Keyboard shortcuts window (F1 or the keyboard button next to the logo).
  // The list lives in utils/shortcuts.js: 3 columns of cards (group col),
  // a count per group, keys as keycaps, mouse gestures as accent pills
  // (long ones under their label), an optional grey description line.
  import { t } from '../i18n/index.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { SHORTCUT_GROUPS } from '../utils/shortcuts.js';

  export let onClose;

  const keyLabel = (k, tr) => (/^k[A-Z]/.test(k) ? tr(k) : k);
  // Tokens shown as mouse pills in a mouse group: the gestures, never the
  // keyboard modifiers (Ctrl / Maj stay keycaps).
  const isGesture = (k) => /^k(Click|DblClick|RightClick|Drag|ClickPath)/.test(k);
  const columns = [1, 2, 3].map(c => SHORTCUT_GROUPS.filter(g => g.col === c));
</script>

<div class="sc-overlay" on:click|self={onClose}>
  <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }} class="sc-box" use:trapFocus role="dialog" aria-label={$t('shortcutsTitle')}>
    <div class="sc-header">
      <h2>{$t('shortcutsTitle')}</h2>
      <span class="sc-reopen">{$t('shortcutsReopen')} <kbd>F1</kbd></span>
      <button class="sc-x" on:click={onClose} title={$t('shortcutsClose')} aria-label={$t('shortcutsClose')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
      </button>
    </div>
    <div class="sc-body">
      {#each columns as groups}
        <div class="sc-col">
          {#each groups as group}
            <section class="sc-card">
              <div class="sc-card-head">
                <h3>{$t(group.title)}</h3>
                <span class="sc-count">{group.items.length}</span>
              </div>
              {#each group.items as item}
                <div class="sc-row" class:stack={item.stack}>
                  <div class="sc-text">
                    <span class="sc-label">{$t(item.label)}</span>
                    {#if item.desc}<span class="sc-desc">{$t(item.desc)}</span>{/if}
                  </div>
                  <span class="sc-keys">
                    {#each item.keys as combo, ci}
                      {#if ci > 0}<span class="sc-or">/</span>{/if}
                      {#each combo as k, ki}
                        {#if ki > 0}<span class="sc-plus">+</span>{/if}
                        {#if group.mouse && isGesture(k)}
                          <span class="pill">{keyLabel(k, $t)}</span>
                        {:else}
                          <kbd>{keyLabel(k, $t)}</kbd>
                        {/if}
                      {/each}
                    {/each}
                  </span>
                </div>
              {/each}
            </section>
          {/each}
        </div>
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
    background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box,
                var(--accent-gradient) border-box;
    border: 1px solid transparent;
    border-radius: 12px;
    width: 1010px;
    max-width: 95vw;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5);
  }
  .sc-header {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px 14px 13px 20px;
    border-bottom: 1px solid var(--border);
  }
  .sc-header h2 { flex: 1; margin: 0; font-size: 18px; font-weight: 600; color: var(--text-primary); }
  .sc-reopen {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12px;
    color: var(--text-muted);
  }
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
    padding: 20px 16px 18px;
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 16px;
    align-items: start;
  }
  .sc-col { display: flex; flex-direction: column; gap: 16px; min-width: 0; }
  .sc-card {
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 14px 16px 6px;
  }
  .sc-card-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    margin-bottom: 4px;
  }
  .sc-card-head h3 {
    margin: 0;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    color: var(--accent);
  }
  .sc-count { font-size: 11px; color: var(--text-muted); }

  .sc-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 9px 0;
    border-top: 1px solid var(--border-subtle);
  }
  .sc-card-head + .sc-row { border-top: none; }
  /* long gestures: their pill goes under the label */
  .sc-row.stack { flex-direction: column; align-items: flex-start; gap: 6px; }
  .sc-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .sc-label { font-size: 13px; color: var(--text-primary); line-height: 1.3; }
  .sc-desc { font-size: 11.5px; color: var(--text-muted); line-height: 1.35; }
  .sc-keys {
    display: flex;
    align-items: center;
    flex-wrap: nowrap;
    gap: 4px;
    flex-shrink: 0;
  }
  kbd {
    display: inline-block;
    min-width: 22px;
    padding: 2px 7px;
    border: 1px solid var(--border);
    border-bottom-width: 2px;
    border-radius: 6px;
    background: var(--bg-primary);
    color: var(--text-primary);
    font-family: inherit;
    font-size: 11.5px;
    font-weight: 600;
    text-align: center;
    white-space: nowrap;
  }
  /* mouse gestures: accent pills */
  .pill {
    display: inline-block;
    padding: 3px 10px;
    border-radius: 999px;
    border: 1px solid var(--accent);
    background: var(--accent-subtle-bg);
    color: var(--text-primary);
    font-size: 11.5px;
    font-weight: 600;
    white-space: nowrap;
  }
  .sc-plus, .sc-or { color: var(--text-muted); font-size: 11px; }
  .sc-or { margin: 0 2px; }

  /* narrow window: 2 then 1 column */
  @media (max-width: 900px) {
    .sc-body { grid-template-columns: repeat(2, 1fr); }
  }
  @media (max-width: 620px) {
    .sc-body { grid-template-columns: 1fr; }
  }
</style>
