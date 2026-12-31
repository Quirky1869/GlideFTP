<script>
  // Editor of a window background (v1.8.2 #188): the picture (choose /
  // remove, thumbnail) and its effects - one slider + a value typed by hand
  // per effect, the smoke's colour and shape, the picture's placement.
  // Used by the Settings (home screen: both; Connected tab: effects only,
  // showImage false) and by a site's form (picture only, showEffects
  // false). Every change goes through onChange(newBg).
  import { t } from '../i18n/index.js';
  import { ChooseBackground } from '../../wailsjs/go/main/App.js';
  import { notify } from '../stores/notify.js';
  import { backgroundImage, rememberBackground } from '../stores/background.js';
  import { BG_DEFAULT, BG_EFFECTS, BG_TILE, withDefaults } from '../utils/background.js';
  import { slidingPill } from '../utils/motion.js';

  export let bg = null;
  export let onChange = () => {};
  export let showImage = true;
  export let showEffects = true;

  $: b = withDefaults(bg);

  let thumb = '';
  $: backgroundImage(b.image).then(u => { if (u || !b.image) thumb = u; });

  function set(patch) { onChange({ ...b, ...patch }); }

  async function choose() {
    try {
      const f = await ChooseBackground();
      if (!f?.name) return;
      rememberBackground(f.name, f.dataUrl);
      set({ image: f.name });
    } catch (e) {
      const k = e?.toString?.() || '';
      notify(k.startsWith('background_') ? $t('bg_' + k) : (k || $t('unknownError')), 'error');
    }
  }

  // Values typed by hand: whole numbers, kept in the effect's range
  let editing = {}; // key -> text being typed
  function commit(fx) {
    const raw = editing[fx.key];
    delete editing[fx.key];
    editing = editing;
    const v = parseInt(String(raw ?? '').replace(/[^\d-]/g, ''), 10);
    if (Number.isNaN(v)) return;
    set({ [fx.key]: Math.max(fx.min, Math.min(fx.max, v)) });
  }
  function onFieldKey(e, fx) {
    if (e.key === 'Enter') { e.preventDefault(); e.currentTarget.blur(); }
    else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); delete editing[fx.key]; editing = editing; e.currentTarget.blur(); }
    else if (e.key === 'ArrowUp' || e.key === 'ArrowDown') {
      e.preventDefault();
      const d = e.key === 'ArrowUp' ? 1 : -1;
      set({ [fx.key]: Math.max(fx.min, Math.min(fx.max, b[fx.key] + d)) });
      delete editing[fx.key]; editing = editing;
    }
  }
  // The small up / down arrows of a value (native spinners are unreliable
  // on WebKit-GTK)
  function step(fx, d) {
    delete editing[fx.key]; editing = editing;
    set({ [fx.key]: Math.max(fx.min, Math.min(fx.max, b[fx.key] + d)) });
  }
  const pct = (fx, v) => ((v - fx.min) / (fx.max - fx.min)) * 100;

  const colours = [
    { id: '#000000', label: 'bgSmokeDark' },
    { id: '#ffffff', label: 'bgSmokeLight' },
    { id: 'accent', label: 'bgSmokeAccent' },
  ];
  const shapes = ['flat', 'gradient', 'vignette'];
  const fits = ['cover', 'contain', 'center', 'tile'];

  function resetEffects() {
    const { image } = b;
    onChange({ ...BG_DEFAULT, image });
  }
  // Sliders, then the placement, then the tile width in mosaic mode
  $: rows = [...BG_EFFECTS, { key: 'fit' }, ...(b.fit === 'tile' ? [BG_TILE] : [])];
  $: effectsChanged = Object.keys(BG_DEFAULT).some(k => k !== 'image' && b[k] !== BG_DEFAULT[k]);
</script>

<div class="bge">
  {#if showImage}
  <div class="bge-row bge-image">
    <span class="bge-label">{$t('bgImage')}</span>
    <div class="bge-pick">
      {#if b.image && thumb}
        <span class="bge-thumb" style:background-image="url({thumb})"></span>
      {/if}
      <button type="button" class="bge-btn" on:click={choose}>{b.image ? $t('bgChange') : $t('bgChoose')}</button>
      {#if b.image}
        <button type="button" class="bge-btn danger" on:click={() => set({ image: '' })}>{$t('bgRemove')}</button>
      {/if}
    </div>
  </div>
  {/if}

  {#if showEffects && (b.image || !showImage)}
    {#each rows as fx (fx.key)}
      {#if fx.key === 'fit'}
      <div class="bge-row">
        <span class="bge-label">{$t('bgFit')}</span>
        <div class="bge-seg" use:slidingPill={{ item: '.bge-seg-btn', pill: '.bge-seg-pill' }}>
          <span class="bge-seg-pill" aria-hidden="true"></span>
          {#each fits as f (f)}
            <button type="button" class="bge-seg-btn" class:active={b.fit === f} on:click={() => set({ fit: f })}>{$t('bgFit_' + f)}</button>
          {/each}
        </div>
      </div>
      {:else}
      <div class="bge-row" class:sub={fx.key === 'tile'}>
        <span class="bge-label">{$t('bg_' + fx.key)}</span>
        <div class="bge-ctrl">
          <input
            type="range"
            class="bge-slider"
            min={fx.min}
            max={fx.max}
            step="1"
            value={b[fx.key]}
            style="--pct: {pct(fx, b[fx.key])}%"
            on:input={(e) => set({ [fx.key]: +e.currentTarget.value })}
            aria-label={$t('bg_' + fx.key)}
          />
          <span class="bge-num">
            <input
              type="text"
              inputmode="numeric"
              maxlength="4"
              value={editing[fx.key] ?? b[fx.key]}
              on:input={(e) => { editing[fx.key] = e.currentTarget.value; }}
              on:blur={() => commit(fx)}
              on:keydown={(e) => onFieldKey(e, fx)}
              aria-label={$t('bg_' + fx.key)}
            />
            <span class="bge-steps">
              <button type="button" tabindex="-1" disabled={b[fx.key] >= fx.max} on:click={() => step(fx, 1)} aria-label="+1">
                <svg viewBox="0 0 10 6"><path d="M1 5l4-4 4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>
              </button>
              <button type="button" tabindex="-1" disabled={b[fx.key] <= fx.min} on:click={() => step(fx, -1)} aria-label="-1">
                <svg viewBox="0 0 10 6"><path d="M1 1l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>
              </button>
            </span>
            <span class="bge-unit">{fx.unit}</span>
          </span>
        </div>
      </div>
      {#if fx.key === 'smoke' && b.smoke > 0}
        <div class="bge-row sub">
          <span class="bge-label">{$t('bgSmokeColour')}</span>
          <div class="bge-seg" use:slidingPill={{ item: '.bge-seg-btn', pill: '.bge-seg-pill' }}>
            <span class="bge-seg-pill" aria-hidden="true"></span>
            {#each colours as c (c.id)}
              <button type="button" class="bge-seg-btn" class:active={b.smokeColor === c.id} on:click={() => set({ smokeColor: c.id })}>{$t(c.label)}</button>
            {/each}
          </div>
        </div>
        <div class="bge-row sub">
          <span class="bge-label">{$t('bgSmokeShape')}</span>
          <div class="bge-seg" use:slidingPill={{ item: '.bge-seg-btn', pill: '.bge-seg-pill' }}>
            <span class="bge-seg-pill" aria-hidden="true"></span>
            {#each shapes as s (s)}
              <button type="button" class="bge-seg-btn" class:active={b.smokeStyle === s} on:click={() => set({ smokeStyle: s })}>{$t('bgShape_' + s)}</button>
            {/each}
          </div>
        </div>
      {/if}
      {/if}
    {/each}

    {#if effectsChanged}
      <div class="bge-row bge-reset">
        <button type="button" class="bge-btn" on:click={resetEffects}>↺ {$t('bgResetEffects')}</button>
      </div>
    {/if}
  {/if}
</div>

<style>
  .bge { display: flex; flex-direction: column; }
  .bge-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 44px;
    padding: 6px 0;
  }
  .bge-row.sub { padding-left: 16px; }
  .bge-label { font-size: 13px; font-weight: 600; color: var(--text-primary); }
  .bge-pick { display: flex; align-items: center; gap: 8px; }
  .bge-thumb {
    width: 56px;
    height: 34px;
    border-radius: 5px;
    border: 1px solid var(--border);
    background-size: cover;
    background-position: center;
    flex-shrink: 0;
  }
  .bge-btn {
    background: var(--bg-button);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 12px;
    padding: 6px 12px;
    cursor: pointer;
    white-space: nowrap;
  }
  .bge-btn:hover { background: var(--bg-button-hover); }
  .bge-btn.danger { color: var(--danger); border-color: var(--danger); background: none; }
  .bge-reset { justify-content: flex-end; min-height: 36px; }
  .bge-ctrl { display: flex; align-items: center; gap: 10px; }
  .bge-slider {
    width: 160px;
    -webkit-appearance: none;
    appearance: none;
    height: 4px;
    border-radius: 2px;
    background: linear-gradient(to right, var(--accent) var(--pct), var(--border) var(--pct));
    outline: none;
    cursor: pointer;
  }
  .bge-slider::-webkit-slider-thumb {
    -webkit-appearance: none;
    width: 16px;
    height: 16px;
    border-radius: 50%;
    background: #fff;
    border: 2px solid var(--accent);
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.3);
    cursor: pointer;
  }
  .bge-slider::-moz-range-thumb {
    width: 12px;
    height: 12px;
    border-radius: 50%;
    background: #fff;
    border: 2px solid var(--accent);
    cursor: pointer;
  }
  .bge-num {
    position: relative;
    display: flex;
    align-items: center;
    gap: 3px;
    width: 72px;
    justify-content: flex-end;
  }
  .bge-num input {
    width: 52px;
    padding-right: 22px !important;
    text-align: right;
    background: var(--bg-input);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 12px;
    padding: 3px 5px;
    outline: none;
  }
  .bge-num input:focus { border-color: var(--accent); }
  .bge-steps {
    position: absolute;
    top: 1px;
    bottom: 1px;
    right: 19px;
    width: 18px;
    display: flex;
    flex-direction: column;
    border-left: 1px solid var(--border);
  }
  .bge-steps button {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
  }
  .bge-steps button:first-child { border-radius: 0 3px 0 0; border-bottom: 1px solid var(--border); }
  .bge-steps button:last-child { border-radius: 0 0 3px 0; }
  .bge-steps button:hover:not(:disabled) { color: var(--text-primary); background: var(--bg-hover); }
  .bge-steps button:disabled { opacity: 0.35; cursor: default; }
  .bge-steps svg { width: 9px; height: 6px; }
  .bge-unit { font-size: 11px; color: var(--text-muted); width: 16px; }
  .bge-seg {
    position: relative;
    display: flex;
    background: var(--bg-input);
    border: 1px solid var(--border);
    border-radius: 7px;
    padding: 2px;
  }
  .bge-seg-pill {
    position: absolute;
    z-index: 0;
    border-radius: 5px;
    background: var(--accent-bg);
    transition: left 0.32s cubic-bezier(0.34, 1.4, 0.64, 1), width 0.32s cubic-bezier(0.34, 1.4, 0.64, 1);
    pointer-events: none;
  }
  .bge-seg-pill:global(.no-trans) { transition: none; }
  :global(html[data-no-anim]) .bge-seg-pill { transition: none; }
  .bge-seg-btn {
    position: relative;
    z-index: 1;
    background: none;
    border: none;
    border-radius: 5px;
    color: var(--text-secondary);
    font-size: 12px;
    padding: 5px 10px;
    cursor: pointer;
    white-space: nowrap;
  }
  .bge-seg-btn.active { color: white; }
  .bge-seg-btn:not(.active):hover { color: var(--text-primary); }
</style>
