<script>
  // First steps window (v1.8.2 #182): shown once, on the very first launch
  // on this computer (setting onboardingDone, never after an update - see
  // internal/settings Load). 3 steps: language, appearance (theme +
  // animations), search index. Every choice is applied and saved at once;
  // "Skip, keep the default" puts that step's defaults back and goes on.
  // Finishing sets onboardingDone + searchIndexAsked (the old first-launch
  // search index popup is then never shown).
  import { onMount, onDestroy } from 'svelte';
  import { get } from 'svelte/store';
  import { t } from '../i18n/index.js';
  import { settings, saveSettings, animationsOn, LIGHT_THEMES, DEFAULT_ACCENT, DEFAULT_ACCENT_2, DEFAULT_GRADIENT_ANGLE, gradientAngle } from '../stores/settings.js';
  import { jellyZoom, slidingPill } from '../utils/motion.js';
  import { addColorHistory, addGradientHistory } from '../utils/colorHistory.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import ThemeSelect from './ThemeSelect.svelte';
  import FlashbangConfirm from './FlashbangConfirm.svelte';
  import SearchIndexModal from './SearchIndexModal.svelte';

  export let onDone = () => {};

  const STEPS = 3;
  // Defaults of each step (same values as settings.Default() in Go)
  const DEFAULTS = [
    { language: 'en' },
    { theme: 'dark', animations: true, accentColor: DEFAULT_ACCENT, accentGradient: false, accentColor2: DEFAULT_ACCENT_2, accentGradientAngle: DEFAULT_GRADIENT_ANGLE },
    { searchIndexEnabled: false },
  ];

  // Ready-made accent colours (step 2): 5 plain + 4 gradients; the full
  // picker stays in Settings > Appearance > Colour. The first one is the
  // default accent.
  const COLORS = [
    { c1: DEFAULT_ACCENT, name: 'obColorBlue' },
    { c1: '#9B5BF5', name: 'obColorViolet' },
    { c1: '#E0479E', name: 'obColorPink' },
    { c1: '#3FB27F', name: 'obColorMint' },
    { c1: '#F0883E', name: 'obColorOrange' },
  ];
  const GRADIENTS = [
    { c1: DEFAULT_ACCENT, c2: DEFAULT_ACCENT_2, name: 'obColorNebula' },
    { c1: '#E0479E', c2: '#F0883E', name: 'obColorSunset' },
    { c1: '#20B2AA', c2: '#5B8AF5', name: 'obColorLagoon' },
    { c1: '#8E5BF5', c2: '#F55BA0', name: 'obColorOrchid' },
  ];
  // Name shown right of "Colour": the chosen swatch, else nothing
  $: chosen = [...COLORS, ...GRADIENTS].find(c => isCurrent(c, s));
  $: chosenName = !chosen ? ''
    : chosen === COLORS[0] ? `${$t(chosen.name)} (${$t('themeDefaultTag')})` : $t(chosen.name);
  const same = (a, b) => (a || '').toLowerCase() === (b || '').toLowerCase();
  function isCurrent(col, st) {
    const grad = !!st.accentGradient;
    if (!!col.c2 !== grad || !same(col.c1, st.accentColor || DEFAULT_ACCENT)) return false;
    return !grad || same(col.c2, st.accentColor2 || DEFAULT_ACCENT_2);
  }
  let pickedColor = false; // a swatch was clicked: its colour goes to the picker's recent colours at the end
  function pickColor(col) {
    pickedColor = true;
    apply(col.c2
      ? { accentColor: col.c1, accentGradient: true, accentColor2: col.c2, accentGradientAngle: DEFAULT_GRADIENT_ANGLE }
      : { accentColor: col.c1, accentGradient: false });
  }

  let step = 0;
  let confirmFlashbang = false; // light theme asked for, waiting for the joke warning
  let showDetails = false;      // search index explanations (SearchIndexModal, info mode)
  let busy = false;

  $: s = $settings || {};

  async function apply(patch) {
    await saveSettings({ ...get(settings), ...patch });
  }

  function pickTheme(theme) {
    if (s.theme === theme) return;
    if (LIGHT_THEMES.includes(theme) && !LIGHT_THEMES.includes(s.theme)) confirmFlashbang = theme;
    else apply({ theme });
  }
  function answerFlashbang(yes) {
    const theme = confirmFlashbang;
    confirmFlashbang = false;
    if (yes && theme) apply({ theme });
  }

  async function next() {
    if (busy) return;
    if (step < STEPS - 1) { step++; return; }
    busy = true;
    try {
      // The colour finally chosen joins the recent colours of Settings >
      // Appearance > Colour (not the default blue when nothing was picked).
      if (pickedColor) {
        const st = get(settings) || {};
        const c1 = st.accentColor || DEFAULT_ACCENT;
        if (st.accentGradient) addGradientHistory(c1, st.accentColor2 || DEFAULT_ACCENT_2, gradientAngle(st.accentGradientAngle), gradientAngle);
        else addColorHistory(c1);
      }
      await apply({ onboardingDone: true, searchIndexAsked: true });
    } finally {
      busy = false;
    }
    onDone();
  }
  async function skipStep() {
    if (step === 1) pickedColor = false; // back to the default blue: nothing to remember
    // The flashbang joke is not shown here: going back to the default
    // (dark) theme is never a light one.
    await apply(DEFAULTS[step]);
    await next();
  }
  function back() {
    if (step > 0) step--;
  }

  // The focus never leaves this window for the app behind it (after the
  // flashbang warning or the details close, it fell on the page and Tab /
  // Enter reached the buttons behind). Its own popups (theme list, warning,
  // details) are left alone.
  let box;
  function keepFocus(e) {
    if (!box || confirmFlashbang || showDetails) return;
    const el = e.target;
    if (box.contains(el) || el?.closest?.('.theme-menu, .flash-overlay, .si-overlay')) return;
    (box.querySelector('.ob-choice.active') || box.querySelector('button:not([disabled])'))?.focus();
  }
  function backInside() {
    requestAnimationFrame(() => {
      const a = document.activeElement;
      if (!box || box.contains(a)) return;
      (box.querySelector('.theme-btn') || box.querySelector('.ob-choice.active') || box.querySelector('button:not([disabled])'))?.focus();
    });
  }
  $: if (!confirmFlashbang && !showDetails) backInside();
  onMount(() => document.addEventListener('focusin', keepFocus, true));
  onDestroy(() => document.removeEventListener('focusin', keepFocus, true));

  function focusFirst(node) {
    requestAnimationFrame(() => (node.querySelector('.ob-choice.active') || node.querySelector('.ob-choice, button'))?.focus());
  }
</script>

<div class="ob-overlay">
  <div class="ob-box" bind:this={box} role="dialog" aria-modal="true" aria-label={$t('obTitle')} use:trapFocus
    in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }}>
    <div class="ob-head">
      <div class="ob-title">{$t('obTitle')}</div>
      <div class="ob-progress" aria-label={$t('obStep').replace('{n}', step + 1).replace('{total}', STEPS)}>
        {#each Array(STEPS) as _, i}
          <span class="ob-dot" class:done={i < step} class:current={i === step}></span>
        {/each}
        <span class="ob-step-label">{$t('obStep').replace('{n}', step + 1).replace('{total}', STEPS)}</span>
      </div>
    </div>

    {#key step}
      <div class="ob-body" use:focusFirst in:jellyZoom|local={{ enabled: $animationsOn, duration: 560 }}>
        {#if step === 0}
          <div class="ob-icon" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><line x1="3" y1="12" x2="21" y2="12"/><path d="M12 3a14 14 0 0 1 0 18a14 14 0 0 1 0-18z"/></svg></div>
          <div class="ob-q">{$t('obLanguageText')}</div>
          <div class="toggle-group ob-group" use:slidingPill>
            <span class="toggle-pill" aria-hidden="true"></span>
            <button class="toggle-btn ob-choice" class:active={s.language === 'en'} on:click={() => apply({ language: 'en' })}>🇬🇧 English</button>
            <button class="toggle-btn ob-choice" class:active={s.language === 'fr'} on:click={() => apply({ language: 'fr' })}>🇫🇷 Français</button>
          </div>
        {:else if step === 1}
          <div class="ob-icon" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><circle cx="17.5" cy="17.5" r="3.5"/></svg></div>
          <div class="ob-q">{$t('obLookTitle')}</div>
          <div class="ob-card">
            <div class="ob-row">
              <span class="ob-label">{$t('theme')}</span>
              <ThemeSelect value={s.theme || 'dark'} onPick={pickTheme} zIndex={4860} />
            </div>
          </div>
          <div class="ob-card ob-color">
            <div class="ob-color-head">
              <span class="ob-label">{$t('accentColor')}</span>
              <span class="ob-color-name">{chosenName}</span>
            </div>
            {#each [['obColorsPlain', COLORS], ['obColorsGradient', GRADIENTS]] as [label, list]}
              <div class="ob-color-line">
                <span class="ob-sub">{$t(label)}</span>
                <div class="ob-swatches" role="radiogroup" aria-label={$t(label)}>
                  {#each list as col}
                    <button
                      class="ob-swatch"
                      class:on={isCurrent(col, s)}
                      role="radio"
                      aria-checked={isCurrent(col, s)}
                      title={$t(col.name)}
                      style="background: {col.c2 ? `linear-gradient(135deg, ${col.c1}, ${col.c2})` : col.c1}"
                      on:click={() => pickColor(col)}
                    >
                      {#if isCurrent(col, s)}
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="5 12.5 10 17.5 19 7"/></svg>
                      {/if}
                    </button>
                  {/each}
                </div>
              </div>
            {/each}
            <div class="ob-text small ob-more-colors">{$t('obMoreColors')}</div>
          </div>
          <div class="ob-card">
          <div class="ob-row">
            <span class="ob-label">{$t('animations')}</span>
            <div class="toggle-group" use:slidingPill>
              <span class="toggle-pill" aria-hidden="true"></span>
              <button class="toggle-btn ob-choice" class:active={s.animations !== false} on:click={() => apply({ animations: true })}>{$t('obYes')}</button>
              <button class="toggle-btn ob-choice" class:active={s.animations === false} on:click={() => apply({ animations: false })}>{$t('obNo')}</button>
            </div>
          </div>
          <div class="ob-text small ob-card-text">{$t('obAnimationsText')}</div>
          </div>
        {:else}
          <div class="ob-icon" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="7"/><line x1="16.5" y1="16.5" x2="21" y2="21"/></svg></div>
          <div class="ob-q">{$t('obSearchTitle')}</div>
          <div class="ob-text">{$t('obSearchText')}</div>
          <div class="toggle-group ob-group" use:slidingPill>
            <span class="toggle-pill" aria-hidden="true"></span>
            <button class="toggle-btn ob-choice" class:active={!!s.searchIndexEnabled} on:click={() => apply({ searchIndexEnabled: true })}>{$t('searchIndexEnable')}</button>
            <button class="toggle-btn ob-choice" class:active={!s.searchIndexEnabled} on:click={() => apply({ searchIndexEnabled: false })}>{$t('obSearchOff')}</button>
          </div>
          <button class="ob-details" on:click={() => showDetails = true}>{$t('obDetails')}</button>
          <div class="ob-text small">{$t('obChangeLater')}</div>
        {/if}
      </div>
    {/key}

    <div class="ob-foot">
      <button class="ob-skip" on:click={skipStep} disabled={busy}>{$t('obSkip')}</button>
      <div class="ob-nav">
        {#if step > 0}
          <button class="btn-secondary" on:click={back} disabled={busy}>{$t('obBack')}</button>
        {/if}
        <button class="btn-primary" on:click={next} disabled={busy}>{step < STEPS - 1 ? $t('obNext') : $t('obFinish')}</button>
      </div>
    </div>
  </div>
</div>

{#if confirmFlashbang}
  <FlashbangConfirm onAnswer={answerFlashbang} zIndex={4870} />
{/if}
{#if showDetails}
  <SearchIndexModal mode="info" onClose={() => showDetails = false} />
{/if}

<style>
.ob-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.65);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 4850; /* above the app, under the search index details (4900) and notifications (5000) */
}
.ob-box {
  background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box,
              var(--accent-gradient) border-box;
  border: 2px solid transparent;
  border-radius: 12px;
  width: 520px;
  max-width: 94vw;
  padding: 22px 26px 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5);
}
.ob-head { display: flex; flex-direction: column; align-items: center; gap: 8px; }
.ob-title { font-size: 18px; font-weight: 700; color: var(--text-primary); }
.ob-progress { display: flex; align-items: center; gap: 6px; }
.ob-dot {
  width: 8px; height: 8px; border-radius: 50%;
  background: var(--border);
  transition: background 0.2s, transform 0.2s;
}
.ob-dot.done { background: var(--accent); opacity: 0.55; }
.ob-dot.current { background: var(--accent); transform: scale(1.3); }
.ob-step-label { font-size: 11px; color: var(--text-muted, var(--text-secondary)); margin-left: 6px; }

.ob-body {
  min-height: 210px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  text-align: center;
}
.ob-icon {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--accent-subtle-bg);
  color: var(--accent);
}
.ob-icon svg { width: 26px; height: 26px; }
.ob-q { font-size: 16px; font-weight: 700; color: var(--text-primary); }
.ob-text { font-size: 13px; color: var(--text-secondary); max-width: 420px; white-space: pre-line; line-height: 1.45; }
.ob-text.small { font-size: 12px; }
.ob-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  width: 100%;
  max-width: 380px;
}
.ob-label { font-size: 13px; font-weight: 600; color: var(--text-primary); }
.ob-color { width: 100%; max-width: 380px; display: flex; flex-direction: column; gap: 8px; }
.ob-color-head { display: flex; align-items: center; justify-content: space-between; }
.ob-color-name { font-size: 12px; color: var(--text-secondary); }
.ob-color-line { display: flex; align-items: center; gap: 12px; }
.ob-sub { width: 70px; text-align: left; font-size: 12px; color: var(--text-secondary); }
.ob-swatches { display: flex; gap: 8px; }
.ob-more-colors { text-align: left; margin-top: 2px; }
/* Step 2: one card per setting, like the Settings panel */
.ob-card {
  width: 100%;
  max-width: 420px;
  box-sizing: border-box;
  padding: 12px 16px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--text-primary) 3%, transparent);
  display: flex;
  flex-direction: column;
  gap: 8px;
  text-align: left;
}
.ob-card .ob-row { max-width: none; }
.ob-card.ob-color { max-width: 420px; }
.ob-card-text { max-width: none; }
.ob-swatch {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  border: 2px solid transparent;
  padding: 0;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  transition: transform 0.12s, border-color 0.12s;
}
.ob-swatch:hover { transform: scale(1.08); }
.ob-swatch svg { width: 18px; height: 18px; filter: drop-shadow(0 1px 1px rgba(0, 0, 0, 0.35)); }
/* chosen one: a ring in the text colour (white on dark themes) + a tick */
.ob-swatch.on { border-color: var(--text-primary); }
.ob-swatch:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.ob-details {
  background: none;
  border: none;
  color: var(--accent);
  font-size: 12px;
  text-decoration: underline;
  cursor: pointer;
  padding: 2px 4px;
}

.ob-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  border-top: 1px solid var(--border);
  padding-top: 14px;
}
.ob-nav { display: flex; gap: 8px; }
.ob-skip {
  background: none;
  border: none;
  color: var(--text-secondary);
  font-size: 12px;
  cursor: pointer;
  padding: 6px 4px;
}
.ob-skip:hover:not(:disabled) { color: var(--text-primary); text-decoration: underline; }
.btn-primary, .btn-secondary {
  border-radius: 6px;
  padding: 7px 16px;
  font-size: 13px;
  cursor: pointer;
}
.btn-primary {
  background: var(--accent-bg) border-box;
  border: 1px solid transparent;
  color: white;
  font-weight: 600;
}
.btn-primary:hover:not(:disabled) { background: var(--accent-hover-bg) border-box; }
.btn-secondary {
  background: var(--bg-button);
  border: 1px solid var(--border);
  color: var(--text-primary);
}
.btn-secondary:hover:not(:disabled) { background: var(--bg-button-hover); }

/* Choice buttons: same sliding accent pill as Settings > Language (#168) */
.toggle-group { display: flex; gap: 4px; position: relative; }
.ob-group .toggle-btn { padding: 8px 18px; font-size: 14px; }
.toggle-btn {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 6px;
  background: var(--bg-button);
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--text-secondary);
  padding: 5px 14px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.12s;
}
.toggle-btn.active { background: transparent; border-color: transparent; color: white; }
.toggle-group:global(.moving) .toggle-btn { background: transparent; border-color: transparent; }
.toggle-pill {
  position: absolute;
  z-index: 0;
  background: var(--accent-bg);
  border-radius: 5px;
  pointer-events: none;
  transition: left 0.42s cubic-bezier(0.34, 1.2, 0.64, 1), width 0.42s cubic-bezier(0.34, 1.2, 0.64, 1);
}
.toggle-pill:global(.no-trans) { transition: none; }
.toggle-pill:global(.flip-a) { animation: ob-pill-a 0.42s ease-out; }
.toggle-pill:global(.flip-b) { animation: ob-pill-b 0.42s ease-out; }
:global(html[data-no-anim]) .toggle-pill { transition: none; animation: none; }
@keyframes ob-pill-a {
  0% { transform: scale(1, 1); }
  35% { transform: scale(1.08, 0.9); }
  70% { transform: scale(0.97, 1.04); }
  100% { transform: scale(1, 1); }
}
@keyframes ob-pill-b {
  0% { transform: scale(1, 1); }
  35% { transform: scale(1.08, 0.9); }
  70% { transform: scale(0.97, 1.04); }
  100% { transform: scale(1, 1); }
}
</style>
