<script>
  // First steps window (v1.8.2 #184): shown once, on the very first launch
  // on this computer (setting onboardingDone, never after an update - see
  // internal/settings Load). 3 steps: language, appearance (theme +
  // animations), search index. Every choice is applied and saved at once;
  // "Skip, keep the default" puts that step's defaults back and goes on.
  // Finishing sets onboardingDone + searchIndexAsked (the old first-launch
  // search index popup is then never shown).
  import { onMount, onDestroy } from 'svelte';
  import { get } from 'svelte/store';
  import { t } from '../i18n/index.js';
  import { settings, saveSettings, animationsOn, LIGHT_THEMES } from '../stores/settings.js';
  import { jellyZoom, slidingPill } from '../utils/motion.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import ThemeSelect from './ThemeSelect.svelte';
  import FlashbangConfirm from './FlashbangConfirm.svelte';
  import SearchIndexModal from './SearchIndexModal.svelte';

  export let onDone = () => {};

  const STEPS = 3;
  // Defaults of each step (same values as settings.Default() in Go)
  const DEFAULTS = [
    { language: 'en' },
    { theme: 'dark', animations: true },
    { searchIndexEnabled: false },
  ];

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
      await apply({ onboardingDone: true, searchIndexAsked: true });
    } finally {
      busy = false;
    }
    onDone();
  }
  async function skipStep() {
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
          <div class="ob-row">
            <span class="ob-label">{$t('theme')}</span>
            <ThemeSelect value={s.theme || 'dark'} onPick={pickTheme} zIndex={4860} />
          </div>
          <div class="ob-row">
            <span class="ob-label">{$t('animations')}</span>
            <div class="toggle-group" use:slidingPill>
              <span class="toggle-pill" aria-hidden="true"></span>
              <button class="toggle-btn ob-choice" class:active={s.animations !== false} on:click={() => apply({ animations: true })}>{$t('obYes')}</button>
              <button class="toggle-btn ob-choice" class:active={s.animations === false} on:click={() => apply({ animations: false })}>{$t('obNo')}</button>
            </div>
          </div>
          <div class="ob-text small">{$t('obAnimationsText')}</div>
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
