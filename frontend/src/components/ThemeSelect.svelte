<script>
  // Theme choice of the Settings (v1.8.2 #171): a compact button showing the
  // current theme, opening a list with a small preview, the name and a short
  // description of each theme. onPick(theme) = SettingsPanel's pickTheme
  // (which shows the "flashbang" warning for light themes). The list unrolls
  // from the top down, without the jelly effect (user's choice).
  import { tick } from 'svelte';
  import { t } from '../i18n/index.js';
  import { unroll } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';

  export let value = 'dark';
  export let onPick = () => {};
  // Layer of the list (fixed position): above the window it is shown in
  export let zIndex = 800;

  const THEMES = [
    { id: 'dark', label: 'themeDark', desc: 'themeDarkDesc' },
    { id: 'light', label: 'themeLight', desc: 'themeLightDesc' },
    { id: 'glass', label: 'themeGlass', desc: 'themeGlassDesc' },
    { id: 'glass-light', label: 'themeGlassLight', desc: 'themeGlassLightDesc' },
    { id: 'relief', label: 'themeRelief', desc: 'themeReliefDesc' },
    { id: 'relief-light', label: 'themeReliefLight', desc: 'themeReliefLightDesc' },
  ];

  let open = false;
  let btn;
  let menu;
  let pos = { top: 0, right: 0 };
  let highlighted = 0;

  $: current = THEMES.find(th => th.id === value) || THEMES[0];

  // Fixed position under the button: the Settings card clips overflow.
  async function openMenu() {
    const r = btn.getBoundingClientRect();
    pos = { top: r.bottom + 6, right: window.innerWidth - r.right };
    highlighted = Math.max(0, THEMES.findIndex(th => th.id === value));
    open = true;
    await tick();
    // A parent with backdrop-filter / transform (glass themes: the first
    // steps window, #182) becomes the reference of position: fixed, so the
    // list landed offset: measure where it really is and shift it back.
    if (menu) {
      const m = menu.getBoundingClientRect();
      const dx = (window.innerWidth - pos.right) - m.right;
      const dy = pos.top - m.top;
      if (Math.abs(dx) > 0.5 || Math.abs(dy) > 0.5) pos = { top: pos.top + dy, right: pos.right - dx };
    }
    menu?.querySelectorAll('.theme-opt')[highlighted]?.focus();
  }

  function close(focusButton = true) {
    open = false;
    if (focusButton) btn?.focus();
  }

  function pick(id) {
    close();
    onPick(id);
  }

  function onKeydown(e) {
    if (!open) {
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); openMenu(); }
      return;
    }
    // Escape closes the list only, never Settings behind it
    if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); close(); return; }
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const n = THEMES.length;
      highlighted = (highlighted + (e.key === 'ArrowDown' ? 1 : -1) + n) % n;
      menu?.querySelectorAll('.theme-opt')[highlighted]?.focus();
    } else if (e.key === 'Tab') {
      close(false);
    }
  }

  function onWindowDown(e) {
    if (open && !menu?.contains(e.target) && !btn?.contains(e.target)) close(false);
  }
</script>

<svelte:window on:mousedown={onWindowDown} on:resize={() => open && close(false)} on:scroll|capture={(e) => { if (open && !menu?.contains(e.target)) close(false); }} />

<div class="theme-select" on:keydown={onKeydown}>
  <button
    type="button"
    class="theme-btn"
    class:open
    bind:this={btn}
    aria-haspopup="listbox"
    aria-expanded={open}
    on:click={() => (open ? close() : openMenu())}
  >
    <span class="swatch sw-{current.id}" aria-hidden="true"></span>
    <span class="theme-name">{$t(current.label)}</span>
    <svg class="chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="6 9 12 15 18 9"/></svg>
  </button>

  {#if open}
    <div
      class="theme-menu"
      role="listbox"
      bind:this={menu}
      style="top: {pos.top}px; right: {pos.right}px; z-index: {zIndex}"
      in:unroll={{ enabled: $animationsOn, duration: 260 }}
      out:unroll={{ enabled: $animationsOn, duration: 200 }}
    >
      {#each THEMES as th, i (th.id)}
        <button
          type="button"
          class="theme-opt"
          class:selected={th.id === value}
          class:hl={i === highlighted}
          role="option"
          aria-selected={th.id === value}
          on:mouseenter={() => (highlighted = i)}
          on:click={() => pick(th.id)}
        >
          <span class="swatch big sw-{th.id}" aria-hidden="true"></span>
          <span class="opt-text">
            <span class="opt-name">{$t(th.label)}{#if th.id === 'dark'}<span class="opt-default">{$t('themeDefaultTag')}</span>{/if}</span>
            <span class="opt-desc">{$t(th.desc)}</span>
          </span>
          {#if th.id === value}
            <svg class="check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="5 12.5 10 17.5 19 7"/></svg>
          {/if}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
.theme-select { position: relative; }

.theme-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 210px;
  padding: 6px 10px 6px 8px;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 8px;
  color: var(--text-primary);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: border-color 0.12s, background 0.12s;
}
.theme-btn:hover { background: var(--bg-hover); }
.theme-btn.open, .theme-btn:focus-visible { border-color: var(--accent); outline: none; }
.theme-name { flex: 1; text-align: left; }
.chevron {
  width: 16px;
  height: 16px;
  color: var(--text-muted);
  transition: transform 0.2s;
}
.theme-btn.open .chevron { transform: rotate(180deg); }

/* Small previews of each theme. The glass ones use the accent colours, so
   they look like what the theme will really show. */
.swatch {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  flex-shrink: 0;
  border: 1px solid rgba(128, 128, 160, 0.35);
}
.swatch.big { width: 34px; height: 26px; border-radius: 7px; }
.sw-dark { background: linear-gradient(160deg, #1E1E2C, #12121A); }
.sw-light { background: linear-gradient(160deg, #FFFFFF, #ECECF4); }
.sw-glass {
  background:
    radial-gradient(circle at 20% 25%, var(--accent-glow), transparent 70%),
    radial-gradient(circle at 85% 80%, var(--accent-glow-2), transparent 70%),
    linear-gradient(160deg, #1A1530, #0B0B14);
}
.sw-glass-light {
  background:
    radial-gradient(circle at 20% 25%, var(--accent-glow), transparent 70%),
    radial-gradient(circle at 85% 80%, var(--accent-glow-2), transparent 70%),
    linear-gradient(160deg, #FAFAFF, #E4E3F2);
}

/* raised button on its own background, like the theme */
.sw-relief {
  background: #1E2025;
  border-color: transparent;
  box-shadow: inset 2px 2px 3px #2E313A, inset -2px -2px 4px #121317;
}
.sw-relief-light {
  background: #E4E6EB;
  border-color: transparent;
  box-shadow: inset 2px 2px 3px #FFFFFF, inset -2px -2px 4px #B9BEC9;
}

.theme-menu {
  position: fixed;
  z-index: 800;
  width: 280px;
  padding: 5px;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.35);
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.theme-opt {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 7px 10px 7px 7px;
  background: transparent;
  border: none;
  border-radius: 7px;
  color: var(--text-primary);
  text-align: left;
  cursor: pointer;
}
.theme-opt.hl { background: var(--bg-hover); }
.theme-opt.selected { background: var(--accent-subtle-bg); }
.theme-opt:focus-visible { outline: 1px solid var(--accent); outline-offset: -1px; }
.opt-text { flex: 1; display: flex; flex-direction: column; gap: 1px; min-width: 0; }
.opt-name { font-size: 13px; font-weight: 600; }
.opt-default {
  margin-left: 6px;
  font-size: 10px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 8px;
  border: 1px solid var(--border);
  color: var(--text-secondary);
  vertical-align: 1px;
}
.opt-desc { font-size: 11.5px; color: var(--text-muted); }
.check { width: 16px; height: 16px; color: var(--accent); flex-shrink: 0; }
</style>
