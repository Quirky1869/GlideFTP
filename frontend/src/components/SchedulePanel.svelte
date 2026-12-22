<script>
  // Scheduled start of the queue (v1.8.2 #174): quick times, or a day + a
  // time, then what to do once the queue is finished - the same setting as
  // the queue's right-click menu (queueDoneAction), so a choice made on one
  // side shows on the other. The whole queue is scheduled, never one file.
  // Opened above the queue's ⏰ button (anchor = its position).
  import { onMount, tick } from 'svelte';
  import { t, locale } from '../i18n/index.js';
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  import { queueDoneAction } from '../stores/queueDone.js';
  import { queueSchedule, scheduleQueue, startScheduledNow, cancelSchedule, waitingTransfers } from '../stores/schedule.js';
  import { notify } from '../stores/notify.js';
  import { formatScheduleTime } from '../utils/scheduleTime.js';

  export let anchor = { right: 16, bottom: 60 }; // px from the window's right / bottom
  export let then = null;        // run once scheduled ("Transfer later...")
  export let onClose = () => {};
  export let onCommand = () => {}; // "Run a command...": the queue's prompt

  let panel;
  let day = 0;          // 0 today, 1 tomorrow
  let time = '';        // "HH:MM"
  let chosen = null;    // id of the chip used, null = typed
  let busy = false;
  let now = new Date();

  const pad = (n) => String(n).padStart(2, '0');
  const atDay = (d, h, m) => { const x = new Date(); x.setDate(x.getDate() + d); x.setHours(h, m, 0, 0); return x; };

  // Quick choices: next 22:00, next 02:00, in 1 h, in 3 h
  function quick() {
    const n = new Date();
    const tonight = n.getHours() < 22 ? atDay(0, 22, 0) : atDay(1, 22, 0);
    const night = n.getHours() < 2 ? atDay(0, 2, 0) : atDay(1, 2, 0);
    return [
      { id: 'tonight', label: n.getHours() < 22 ? $t('schedTonight') : $t('schedTomorrowEvening'), at: tonight },
      { id: 'night', label: $t('schedNight'), at: night },
      { id: 'h1', label: $t('schedIn1h'), at: new Date(n.getTime() + 3600e3) },
      { id: 'h3', label: $t('schedIn3h'), at: new Date(n.getTime() + 3 * 3600e3) },
    ];
  }
  $: chips = ($locale, now, quick());

  function pickChip(c) {
    chosen = c.id;
    const today = new Date(); today.setHours(0, 0, 0, 0);
    const d = new Date(c.at); d.setHours(0, 0, 0, 0);
    day = Math.round((d - today) / 864e5) > 0 ? 1 : 0;
    time = `${pad(c.at.getHours())}:${pad(c.at.getMinutes())}`;
  }

  // The time typed: "2", "2:5", "02:00", "2h30" are accepted
  function parseTime(s) {
    const m = (s || '').trim().match(/^(\d{1,2})(?:\s*[:hH.]\s*(\d{1,2})?)?$/);
    if (!m) return null;
    const h = +m[1], min = m[2] ? +m[2] : 0;
    if (h > 23 || min > 59) return null;
    return { h, min };
  }
  $: parsed = parseTime(time);
  $: target = parsed ? atDay(day, parsed.h, parsed.min) : null;
  $: tooSoon = target && target.getTime() <= Date.now() + 30e3;
  $: canSchedule = target && !tooSoon && !busy;

  $: actions = [
    { key: 'none', label: $t('qdActionNone') },
    { key: 'quit', label: $t('qdActionQuit') },
    { key: 'shutdown', label: $t('qdActionShutdown'), danger: true },
    { key: 'command', label: $t('qdActionCommand') },
  ];
  function chooseAction(key) {
    if (key === 'command') { onCommand(); return; }
    queueDoneAction.set(key);
  }

  async function doSchedule() {
    if (!canSchedule) return;
    busy = true;
    try {
      await scheduleQueue(target.getTime());
      const run = then;
      onClose();
      if (run) run();
    } catch (e) {
      notify(e?.toString() || $t('unknownError'), 'error');
    } finally {
      busy = false;
    }
  }

  async function startNow() {
    onClose();
    await startScheduledNow();
  }

  // "Cancel the schedule" (v1.8.2 #174): with transfers waiting, ask whether
  // they leave the queue or start now; with none, the schedule just goes.
  let confirmCancel = 0;   // number of waiting transfers while asking, 0 = not asking
  async function askCancel() {
    const n = waitingTransfers();
    if (!n) { await doCancel(false); return; }
    confirmCancel = n;
    await tick();
    panel?.querySelector('.sp-q-remove')?.focus();
  }
  async function doCancel(removeJobs) {
    try {
      await cancelSchedule(removeJobs);
      onClose();
    } catch (e) {
      notify(e?.toString() || $t('unknownError'), 'error');
    }
  }
  async function backFromCancel() {
    confirmCancel = 0;
    await tick();
    panel?.querySelector('.sp-unschedule')?.focus();
  }

  onMount(async () => {
    // Pre-fill: the current schedule, else "tonight"
    if ($queueSchedule) {
      const at = new Date($queueSchedule);
      const today = new Date(); today.setHours(0, 0, 0, 0);
      const d = new Date(at); d.setHours(0, 0, 0, 0);
      day = d > today ? 1 : 0;
      time = `${pad(at.getHours())}:${pad(at.getMinutes())}`;
    } else {
      pickChip(quick()[0]);
    }
    await tick();
    panel?.querySelector('.sp-primary')?.focus();
  });

  function onKeydown(e) {
    if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); if (confirmCancel) backFromCancel(); else onClose(); }
    else if (confirmCancel) return;
    else if (e.key === 'Enter' && e.target?.tagName === 'INPUT') { e.preventDefault(); doSchedule(); }
  }

  function onWindowDown(e) {
    if (panel && !panel.contains(e.target) && !e.target?.closest?.('.sched-btn')) onClose();
  }
</script>

<svelte:window on:mousedown={onWindowDown} />

<div
  class="sched-panel"
  role="dialog"
  aria-label={$t('schedTitle')}
  bind:this={panel}
  style="right: {anchor.right}px; bottom: {anchor.bottom}px"
  on:keydown={onKeydown}
  on:contextmenu|preventDefault|stopPropagation
  in:jellyZoom={{ enabled: $animationsOn, duration: 450, origin: 'bottom right' }}
  out:jellyZoom={{ enabled: $animationsOn, duration: 300, origin: 'bottom right' }}
>
  <div class="sp-title">{$t('schedTitle')}</div>

  {#if confirmCancel}
    <div class="sp-question">
      <div class="sp-q-msg">{(confirmCancel === 1 ? $t('schedCancelAskOne') : $t('schedCancelAskMany')).replace('{n}', confirmCancel)}</div>
      <button type="button" class="sp-q-btn sp-q-remove" on:click={() => doCancel(true)}>{$t('schedCancelRemove')}</button>
      <button type="button" class="sp-q-btn sp-q-start" on:click={startNow}>{$t('schedStartNow')}</button>
      <button type="button" class="sp-q-btn sp-q-back" on:click={backFromCancel}>{$t('schedCancelBack')}</button>
    </div>
  {:else}
  {#if $queueSchedule}
    <div class="sp-current">
      <div class="sp-current-line">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="13" r="8"/><polyline points="12 9 12 13 14.5 15"/></svg>
        <span>{$t('schedCurrent').replace('{when}', formatScheduleTime($queueSchedule, $t, $locale))}</span>
      </div>
      <div class="sp-current-btns">
        <button type="button" class="sp-unschedule" on:click={askCancel}>{$t('schedCancel')}</button>
        <button type="button" class="sp-now" on:click={startNow}>{$t('schedStartNow')}</button>
      </div>
    </div>
  {/if}

  <div class="sp-chips">
    {#each chips as c (c.id)}
      <button type="button" class="sp-chip" class:on={chosen === c.id} on:click={() => pickChip(c)}>{c.label}</button>
    {/each}
  </div>

  <div class="sp-custom">
    <div class="sp-days">
      <button type="button" class:on={day === 0} on:click={() => { day = 0; chosen = null; }}>{$t('schedToday')}</button>
      <button type="button" class:on={day === 1} on:click={() => { day = 1; chosen = null; }}>{$t('schedTomorrow')}</button>
    </div>
    <span class="sp-at">{$t('schedAt')}</span>
    <input class="sp-time" class:bad={time && (!parsed || tooSoon)} type="text" maxlength="5" placeholder="02:00" bind:value={time} on:input={() => (chosen = null)} aria-label={$t('schedTimeLabel')} />
  </div>
  {#if time && !parsed}
    <div class="sp-msg">{$t('schedBadTime')}</div>
  {:else if tooSoon}
    <div class="sp-msg">{$t('schedTooSoon')}</div>
  {/if}

  <div class="sp-sep"></div>
  <div class="sp-sub">{$t('schedAfter')}</div>
  {#each actions as a (a.key)}
    <button type="button" class="sp-radio" class:danger={a.danger} on:click={() => chooseAction(a.key)}>
      <span class="sp-dot" class:on={$queueDoneAction === a.key}></span>
      {a.label}
    </button>
  {/each}

  <div class="sp-actions">
    <button type="button" class="sp-cancel" on:click={onClose}>{$t('cancel')}</button>
    <button type="button" class="sp-primary" disabled={!canSchedule} on:click={doSchedule}>
      {$queueSchedule ? $t('schedReschedule') : $t('schedConfirm')}
    </button>
  </div>
  {/if}
</div>

<style>
  .sched-panel {
    position: fixed;
    z-index: 1000;
    width: 330px;
    padding: 12px;
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: 10px;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.45);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .sp-title {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-muted);
  }
  .sp-current {
    display: flex;
    flex-direction: column;
    gap: 7px;
    padding: 7px 8px;
    border-radius: 7px;
    background: var(--accent-subtle-bg);
    font-size: 12.5px;
    color: var(--text-primary);
  }
  .sp-current svg { width: 15px; height: 15px; color: var(--accent); flex-shrink: 0; }
  .sp-current-line { display: flex; align-items: center; gap: 8px; }
  .sp-current span { flex: 1; }
  .sp-current-btns { display: flex; justify-content: flex-end; gap: 6px; }
  .sp-unschedule {
    background: none;
    border: 1px solid var(--danger);
    border-radius: 5px;
    color: var(--danger);
    font-size: 11.5px;
    font-weight: 600;
    padding: 3px 8px;
    cursor: pointer;
    white-space: nowrap;
  }
  .sp-unschedule:hover { background: color-mix(in srgb, var(--danger) 14%, transparent); }
  .sp-question { display: flex; flex-direction: column; gap: 6px; }
  .sp-q-msg { font-size: 13px; color: var(--text-primary); line-height: 1.4; white-space: pre-line; margin-bottom: 4px; }
  .sp-q-btn {
    border-radius: 6px;
    font-size: 12.5px;
    padding: 7px 10px;
    cursor: pointer;
    text-align: center;
  }
  .sp-q-remove { background: none; border: 1px solid var(--danger); color: var(--danger); font-weight: 600; }
  .sp-q-remove:hover, .sp-q-remove:focus-visible { background: color-mix(in srgb, var(--danger) 14%, transparent); }
  .sp-q-start { background: var(--accent-bg); border: 1px solid transparent; color: white; font-weight: 600; }
  .sp-q-start:hover { background: var(--accent-hover-bg); }
  .sp-q-back { background: var(--bg-button); border: 1px solid var(--border); color: var(--text-secondary); }
  .sp-q-back:hover { background: var(--bg-button-hover); }
  .sp-now {
    background: var(--accent-bg);
    border: none;
    border-radius: 5px;
    color: white;
    font-size: 11.5px;
    font-weight: 600;
    padding: 4px 8px;
    cursor: pointer;
    white-space: nowrap;
  }
  .sp-chips { display: grid; grid-template-columns: 1fr 1fr; gap: 6px; }
  .sp-chip, .sp-days button {
    background: var(--bg-button);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-secondary);
    font-size: 12px;
    padding: 6px 8px;
    cursor: pointer;
  }
  .sp-chip:hover, .sp-days button:hover { background: var(--bg-button-hover); color: var(--text-primary); }
  .sp-chip.on, .sp-days button.on {
    background: var(--accent-subtle-bg);
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .sp-custom { display: flex; align-items: center; gap: 8px; }
  .sp-days { display: flex; gap: 4px; }
  .sp-at { font-size: 12px; color: var(--text-muted); }
  .sp-time {
    width: 64px;
    text-align: center;
    background: var(--bg-input);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 13px;
    padding: 5px 6px;
    outline: none;
  }
  .sp-time:focus { border-color: var(--accent); }
  .sp-time.bad { border-color: var(--danger); }
  .sp-msg { font-size: 11.5px; color: var(--danger); margin-top: -2px; }
  .sp-sep { height: 1px; background: var(--border); margin: 2px 0; }
  .sp-sub { font-size: 12px; color: var(--text-muted); }
  .sp-radio {
    display: flex;
    align-items: center;
    gap: 9px;
    background: none;
    border: none;
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 13px;
    padding: 5px 6px;
    text-align: left;
    cursor: pointer;
  }
  .sp-radio:hover { background: var(--bg-hover); }
  .sp-radio.danger { color: var(--danger); }
  .sp-dot {
    width: 14px;
    height: 14px;
    border-radius: 50%;
    border: 2px solid var(--text-muted);
    flex-shrink: 0;
  }
  .sp-dot.on { border-color: var(--accent); background: radial-gradient(circle, var(--accent) 0 3px, transparent 4px); }
  .sp-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 4px; }
  .sp-cancel, .sp-primary {
    border-radius: 6px;
    font-size: 12.5px;
    padding: 6px 12px;
    cursor: pointer;
  }
  .sp-cancel { background: var(--bg-button); border: 1px solid var(--border); color: var(--text-secondary); }
  .sp-cancel:hover { background: var(--bg-button-hover); }
  .sp-primary { background: var(--accent-bg); border: 1px solid transparent; color: white; font-weight: 600; }
  .sp-primary:hover:not(:disabled) { background: var(--accent-hover-bg); }
  .sp-primary:disabled { opacity: 0.45; cursor: default; }
</style>
