<script>
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  // v1.8.1 - sound trimmer: choose the section of the custom notification
  // sound that is played (TRIM_MIN_SECONDS to MAX_SOUND_SECONDS). Opened by
  // SettingsPanel: on its own after loading a sound longer than
  // MAX_SOUND_SECONDS, and with the scissors button of the custom sound.
  //
  // - Playback (preview) uses an Audio element, like the real notification
  //   (utils/sound.js): what you hear here is what plays after the queue.
  // - The waveform comes from a Web Audio decoding at a low sample rate
  //   (8 kHz is plenty for a drawing and keeps a 10 min sound around 40 MB
  //   while decoding instead of ~200 MB), reduced to PEAKS_PER_SEC peaks per
  //   second; the decoded buffer is dropped right after. If WebKit can't
  //   decode it (no Web Audio, missing GStreamer plugin...), the section can
  //   still be chosen on a flat line.
  // - Positions are kept in tenths of a second (integers): no float drift,
  //   and the Start / End fields show exactly what is stored.
  import { onMount, onDestroy } from 'svelte';
  import { t, locale } from '../i18n/index.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { MAX_SOUND_SECONDS, TRIM_MIN_SECONDS, fadeMsFor } from '../utils/sound.js';

  export let url = '';        // data: URI of the custom sound
  export let name = '';       // its file name (title)
  export let start = 0;       // saved section in seconds (end 0 = none)
  export let end = 0;
  export let volume = 100;    // preview volume in %
  export let onSave = () => {};   // ({ start, end }) in seconds
  export let onCancel = () => {};

  const MAX10 = Math.round(MAX_SOUND_SECONDS * 10);
  const MIN10 = Math.round(TRIM_MIN_SECONDS * 10);
  const PEAKS_PER_SEC = 400;
  const DEFAULT_VIEW = 15;   // seconds shown in the detail view at first
  const MIN_VIEW = 1;        // closest zoom (seconds across the view)

  let duration = 0;          // seconds
  let maxT10 = 0;            // last usable position, in tenths
  let audioError = false;
  let peaks = null;          // Float32Array, normalised 0..1
  let waveState = 'loading'; // 'loading' | 'ready' | 'error'

  let a = 0;                 // section start, tenths
  let b = 0;                 // section end, tenths
  let initialised = false;

  let viewStart = 0;         // detail view, seconds
  let viewLen = 0;

  let audio = null;
  let playing = false;
  let playhead = null;       // seconds, while playing
  let raf = 0;
  let destroyed = false;

  let detailCanvas, overviewCanvas;
  let detailW = 0;
  let overviewW = 0;
  const DETAIL_H = 120;
  const OVERVIEW_H = 34;

  const clamp = (v, lo, hi) => Math.min(hi, Math.max(lo, v));

  // ── Loading ──────────────────────────────────────────────────────────────

  function setDuration(d) {
    if (!isFinite(d) || d <= 0) return;
    // the decoded length is the most precise one: it may refine the metadata
    duration = d;
    maxT10 = Math.max(1, Math.floor(d * 10));
    if (!initialised) {
      initialised = true;
      const s10 = Math.round((Number(start) || 0) * 10);
      const e10 = Math.round((Number(end) || 0) * 10);
      if (e10 > 0 && s10 >= 0 && e10 <= maxT10 && e10 - s10 >= Math.min(MIN10, maxT10) && e10 - s10 <= MAX10) {
        a = s10; b = e10;
      } else {
        a = 0; b = Math.min(MAX10, maxT10);
      }
      viewLen = Math.min(duration, DEFAULT_VIEW);
      viewStart = 0;
      ensureVisible();
    } else {
      // keep the section inside the (possibly shorter) real length
      if (b > maxT10) {
        b = maxT10;
        a = Math.min(a, Math.max(0, b - Math.min(MIN10, maxT10)));
      }
      viewLen = Math.min(viewLen, duration);
      viewStart = clamp(viewStart, 0, Math.max(0, duration - viewLen));
    }
  }

  async function dataUrlBytes(u) {
    try {
      return await (await fetch(u)).arrayBuffer();
    } catch {
      const bin = atob(u.slice(u.indexOf(',') + 1));
      const bytes = new Uint8Array(bin.length);
      for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
      return bytes.buffer;
    }
  }

  async function decodePeaks(u) {
    const Ctx = window.OfflineAudioContext || window.webkitOfflineAudioContext;
    if (!Ctx) throw new Error('no_webaudio');
    const bytes = await dataUrlBytes(u);
    let ctx = null;
    for (const rate of [8000, 22050, 44100]) {
      try { ctx = new Ctx(1, 1, rate); break; } catch { /* rate refused, try the next */ }
    }
    if (!ctx) throw new Error('no_webaudio');
    const buf = await new Promise((resolve, reject) => {
      const p = ctx.decodeAudioData(bytes, resolve, reject);
      if (p && typeof p.catch === 'function') p.catch(reject);
    });
    const rate = buf.sampleRate;
    const n = Math.max(1, Math.ceil(buf.duration * PEAKS_PER_SEC));
    const out = new Float32Array(n);
    const per = rate / PEAKS_PER_SEC;
    for (let ch = 0; ch < buf.numberOfChannels; ch++) {
      const data = buf.getChannelData(ch);
      for (let i = 0; i < data.length; i++) {
        const v = data[i] < 0 ? -data[i] : data[i];
        const k = (i / per) | 0;
        if (v > out[k]) out[k] = v;
      }
    }
    let max = 0;
    for (let i = 0; i < n; i++) if (out[i] > max) max = out[i];
    if (max > 0) for (let i = 0; i < n; i++) out[i] /= max;
    return { peaks: out, duration: buf.duration };
  }

  onMount(() => {
    audio = new Audio();
    audio.preload = 'auto';
    audio.addEventListener('loadedmetadata', () => setDuration(audio.duration));
    audio.addEventListener('durationchange', () => { if (waveState !== 'ready') setDuration(audio.duration); });
    audio.addEventListener('error', () => { audioError = true; });
    audio.src = url;

    decodePeaks(url).then(res => {
      if (destroyed) return;
      peaks = res.peaks;
      setDuration(res.duration);
      waveState = 'ready';
    }).catch(err => {
      if (destroyed) return;
      console.warn('[GlideFTP] sound trimmer: no waveform:', err);
      waveState = 'error';
    });
  });

  onDestroy(() => {
    destroyed = true;
    stop();
    if (audio) { audio.removeAttribute('src'); audio.load(); audio = null; }
    window.removeEventListener('mousemove', onDragMove);
    window.removeEventListener('mouseup', onDragEnd);
  });

  // ── Section ──────────────────────────────────────────────────────────────

  // kind 'start' / 'end' moves one edge, 'move' moves the whole section
  // (v = its new start), 'len' sets its length (v) from the same start -
  // the start moves back only when the end would pass the sound's end.
  // An edge stops at the 0.3 s minimum / 5 s maximum: it never drags the
  // other edge along (moving the section = dragging the section itself).
  function setSel(kind, v) {
    if (!maxT10) return;
    const min = Math.min(MIN10, maxT10);
    let A = a, B = b;
    if (kind === 'len') {
      const len = clamp(Math.round(v), min, Math.min(MAX10, maxT10));
      B = A + len;
      if (B > maxT10) { B = maxT10; A = B - len; }
    } else if (kind === 'move') {
      const len = B - A;
      A = clamp(Math.round(v), 0, maxT10 - len);
      B = A + len;
    } else if (kind === 'start') {
      A = clamp(Math.round(v), Math.max(0, B - MAX10), B - min);
    } else {
      B = clamp(Math.round(v), A + min, Math.min(maxT10, A + MAX10));
    }
    if (A !== a || B !== b) {
      if (playing) stop();
      a = A; b = B;
    }
  }

  function resetSel() {
    a = 0;
    b = Math.min(MAX10, maxT10);
    if (playing) stop();
    ensureVisible();
  }

  // ── View (zoom / scroll) ────────────────────────────────────────────────

  function clampView() {
    viewLen = clamp(viewLen, Math.min(MIN_VIEW, duration), duration);
    viewStart = clamp(viewStart, 0, Math.max(0, duration - viewLen));
  }

  function ensureVisible() {
    if (!duration) return;
    const s = a / 10, e = b / 10;
    if (s >= viewStart && e <= viewStart + viewLen) return;
    viewStart = e - s <= viewLen ? (s + e) / 2 - viewLen / 2 : s - viewLen * 0.05;
    clampView();
  }

  function zoom(factor, centerT = (a + b) / 20) {
    if (!duration) return;
    const newLen = clamp(viewLen * factor, Math.min(MIN_VIEW, duration), duration);
    const ratio = viewLen ? (centerT - viewStart) / viewLen : 0.5;
    viewStart = centerT - ratio * newLen;
    viewLen = newLen;
    clampView();
  }

  function onWheel(e) {
    if (!duration) return;
    e.preventDefault();
    if (e.ctrlKey || e.metaKey) {
      zoom(e.deltaY < 0 ? 0.8 : 1.25, timeAt(e.clientX, detailCanvas));
    } else {
      const d = Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY;
      viewStart += (d / Math.max(200, detailW)) * viewLen;
      clampView();
    }
  }

  // ── Mouse ────────────────────────────────────────────────────────────────

  // seconds under clientX in the detail view (or the whole length for the overview)
  function timeAt(clientX, el, whole = false) {
    const r = el.getBoundingClientRect();
    const x = clamp((clientX - r.left) / Math.max(1, r.width), 0, 1);
    return whole ? x * duration : viewStart + x * viewLen;
  }

  let drag = null; // { kind, offset10 } | { kind: 'view' }

  function startDrag(e, kind) {
    if (e.button !== 0 || !duration) return;
    e.preventDefault();
    e.stopPropagation();
    const t10 = Math.round(timeAt(e.clientX, detailCanvas) * 10);
    if (kind === 'track') {
      // click outside the section: it starts here (same length), then follows the mouse
      setSel('move', t10);
      drag = { kind: 'move', offset10: t10 - a };
    } else if (kind === 'move') {
      drag = { kind: 'move', offset10: t10 - a };
    } else {
      drag = { kind };
    }
    window.addEventListener('mousemove', onDragMove);
    window.addEventListener('mouseup', onDragEnd);
  }

  function startOverviewDrag(e) {
    if (e.button !== 0 || !duration) return;
    e.preventDefault();
    drag = { kind: 'view' };
    centerViewAt(timeAt(e.clientX, overviewCanvas, true));
    window.addEventListener('mousemove', onDragMove);
    window.addEventListener('mouseup', onDragEnd);
  }

  function centerViewAt(sec) {
    viewStart = sec - viewLen / 2;
    clampView();
  }

  function onDragMove(e) {
    if (!drag) return;
    if (drag.kind === 'view') {
      centerViewAt(timeAt(e.clientX, overviewCanvas, true));
      return;
    }
    // dragging stays inside the shown part (scroll / zoom to go further)
    const sec = clamp(timeAt(e.clientX, detailCanvas), viewStart, viewStart + viewLen);
    const t10 = Math.round(sec * 10);
    if (drag.kind === 'move') setSel('move', t10 - drag.offset10);
    else setSel(drag.kind, t10);
  }

  function onDragEnd() {
    drag = null;
    window.removeEventListener('mousemove', onDragMove);
    window.removeEventListener('mouseup', onDragEnd);
  }

  // ── Preview ──────────────────────────────────────────────────────────────

  function seekTo(sec) {
    return new Promise(resolve => {
      if (Math.abs(audio.currentTime - sec) < 0.02) return resolve();
      let done = false;
      const finish = () => { if (!done) { done = true; resolve(); } };
      audio.addEventListener('seeked', finish, { once: true });
      try { audio.currentTime = sec; } catch { finish(); }
      setTimeout(finish, 1500);
    });
  }

  async function play() {
    stop();
    if (!audio || !duration || audioError) return;
    const s = a / 10, e = b / 10;
    const vol = clamp((Number(volume) || 0) / 100, 0, 1) || 1;
    const fade = Math.max(0.001, fadeMsFor(e - s) / 1000);
    playing = true;
    playhead = s;
    ensureVisible();
    audio.volume = vol;
    await seekTo(s);
    if (!playing) return;
    try {
      await audio.play();
    } catch (err) {
      console.error('[GlideFTP] sound trimmer: play failed:', err);
      stop();
      return;
    }
    if (!playing) { audio.pause(); return; }
    const tick = () => {
      if (!playing || !audio) return;
      const now = audio.currentTime;
      playhead = now;
      if (now >= e || audio.ended) { stop(); return; }
      audio.volume = vol * clamp((e - now) / fade, 0, 1);
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
  }

  function stop() {
    cancelAnimationFrame(raf);
    playing = false;
    playhead = null;
    if (audio) audio.pause();
  }

  // ── Start / End fields ───────────────────────────────────────────────────

  $: useMinutes = duration >= 60;

  // tenths → "12.3" / "12,3" (or "2:05,3" for sounds of a minute or more)
  function fmt(t10, loc, minutes) {
    const sep = loc === 'fr' ? ',' : '.';
    const n = Math.max(0, Math.round(t10));
    const sec = Math.floor(n / 10), d = n % 10;
    if (!minutes) return `${sec}${sep}${d}`;
    return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, '0')}${sep}${d}`;
  }

  // "12,3" / "12.3" / "2:05.3" → tenths (NaN if not a time)
  function parseTime(str) {
    const s = String(str).trim().replace(/s$/i, '').trim().replace(',', '.');
    if (!s) return NaN;
    let sec;
    if (s.includes(':')) {
      const [m, rest] = s.split(':');
      if (!/^\d+$/.test(m) || !/^\d+(\.\d*)?$/.test(rest)) return NaN;
      sec = Number(m) * 60 + Number(rest);
    } else {
      if (!/^\d+(\.\d*)?$/.test(s) && !/^\.\d+$/.test(s)) return NaN;
      sec = Number(s);
    }
    return Math.round(sec * 10);
  }

  let editing = null;   // 'start' | 'end' while a field has the focus
  let startText = '';
  let endText = '';
  $: if (editing !== 'start') startText = fmt(a, $locale, useMinutes);
  $: if (editing !== 'end') endText = fmt(b, $locale, useMinutes);
  let lenText = '';
  $: if (editing !== 'len') lenText = fmt(b - a, $locale, false);

  function refreshTexts() {
    startText = fmt(a, $locale, useMinutes);
    endText = fmt(b, $locale, useMinutes);
    lenText = fmt(b - a, $locale, false);
  }

  function commitField(which) {
    const raw = which === 'start' ? startText : which === 'end' ? endText : lenText;
    // the length is always in seconds (no minutes)
    const v = which === 'len' && String(raw).includes(':') ? NaN : parseTime(raw);
    editing = null;
    if (isFinite(v)) {
      setSel(which, v);
      ensureVisible();
    }
    refreshTexts(); // not a time: back to the current value
  }

  function fieldKeydown(e, which) {
    if (e.key === 'Enter') { e.preventDefault(); e.currentTarget.blur(); }
    else if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation(); // only leaves the field, the trimmer stays open
      editing = null;
      refreshTexts();
      e.currentTarget.blur();
    } else if (e.key === 'ArrowUp' || e.key === 'ArrowDown') {
      e.preventDefault();
      stepField(which, e.key === 'ArrowUp' ? 1 : -1);
      refreshTexts();
    }
  }

  function stepField(which, delta) {
    setSel(which, (which === 'start' ? a : which === 'end' ? b : b - a) + delta);
    ensureVisible();
  }

  // ── Keys / buttons ───────────────────────────────────────────────────────

  function onKeydown(e) {
    if (e.key === 'Escape') {
      e.stopPropagation(); // must not close Settings too
      onCancel();
      return;
    }
    const tag = e.target?.tagName;
    if (e.key === ' ' && tag !== 'INPUT' && tag !== 'BUTTON') {
      e.preventDefault();
      playing ? stop() : play();
    }
  }

  function save() {
    stop();
    onSave({ start: a / 10, end: b / 10 });
  }

  // A drag released outside the box ends with a "click" on the backdrop:
  // only a click that also started on the backdrop closes the trimmer.
  let downOnBackdrop = false;
  function backdropClick() {
    if (downOnBackdrop) onCancel();
    downOnBackdrop = false;
  }

  function focusOnOpen(node) {
    requestAnimationFrame(() => node.focus());
  }

  // ── Drawing ──────────────────────────────────────────────────────────────

  function cssVar(name, fallback) {
    const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
    return v || fallback;
  }

  function drawWave(canvas, w, h, t0, len, selA, selB) {
    if (!canvas || !w || !len) return;
    const dpr = window.devicePixelRatio || 1;
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(h * dpr);
    const ctx = canvas.getContext('2d');
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, w, h);
    const mid = h / 2;
    const muted = cssVar('--text-muted', '#888');
    const accentGrad = ctx.createLinearGradient(0, 0, w, 0);
    accentGrad.addColorStop(0, cssVar('--accent', '#5B8AF5'));
    accentGrad.addColorStop(1, cssVar('--accent-2', cssVar('--accent', '#5B8AF5')));

    if (!peaks) {
      ctx.fillStyle = muted;
      ctx.globalAlpha = 0.5;
      ctx.fillRect(0, mid - 0.5, w, 1);
      ctx.globalAlpha = 1;
      return;
    }
    const cols = Math.floor(w);
    for (let x = 0; x < cols; x++) {
      const tA = t0 + (x / cols) * len;
      const tB = t0 + ((x + 1) / cols) * len;
      let i0 = Math.floor(tA * PEAKS_PER_SEC);
      const i1 = Math.min(peaks.length, Math.max(i0 + 1, Math.ceil(tB * PEAKS_PER_SEC)));
      let p = 0;
      for (; i0 < i1; i0++) if (peaks[i0] > p) p = peaks[i0];
      const inside = tB > selA && tA < selB;
      const hh = Math.max(0.5, p * (mid - 2));
      ctx.fillStyle = inside ? accentGrad : muted;
      ctx.globalAlpha = inside ? 1 : 0.45;
      ctx.fillRect(x, mid - hh, 1, hh * 2);
    }
    ctx.globalAlpha = 1;
  }

  $: drawWave(detailCanvas, detailW, DETAIL_H, viewStart, viewLen, a / 10, b / 10, peaks, waveState);
  $: drawWave(overviewCanvas, overviewW, OVERVIEW_H, 0, duration, a / 10, b / 10, peaks, waveState);

  // positions in % of the detail view / of the whole length
  const pct = (sec, t0, len) => (len ? ((sec - t0) / len) * 100 : 0);
  $: selLeft = pct(a / 10, viewStart, viewLen);
  $: selRight = pct(b / 10, viewStart, viewLen);
  $: headPct = playhead === null ? null : pct(playhead, viewStart, viewLen);
  $: canZoomIn = duration > 0 && viewLen > Math.min(MIN_VIEW, duration) + 0.001;
  $: canZoomOut = duration > 0 && viewLen < duration - 0.001;
  $: lenMax = Math.min(MAX10, maxT10);
</script>

<div class="trim-overlay" on:mousedown={(e) => (downOnBackdrop = e.target === e.currentTarget)} on:click|self={backdropClick} on:keydown={onKeydown}>
  <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }} class="trim-box" use:trapFocus role="dialog" aria-modal="true" aria-label={$t('trimTitle')}>
    <div class="trim-header">
      <div class="trim-titles">
        <h2>{$t('trimTitle')}</h2>
        <div class="trim-file" title={name}>{name}{#if duration} · {fmt(Math.round(duration * 10), $locale, useMinutes)} s{/if}</div>
      </div>
      <button class="trim-x" on:click={onCancel} title={$t('cancel')} aria-label={$t('cancel')}>✕</button>
    </div>

    <p class="trim-help">{$t('trimHelp').replace('{n}', MAX_SOUND_SECONDS)}</p>

    {#if audioError && !duration}
      <div class="trim-state trim-error">{$t('customSoundUnreadable')}</div>
    {:else}
      <!-- whole sound: the shown part (frame) and the section; click / drag to move the view -->
      <div class="overview" bind:clientWidth={overviewW} on:mousedown={startOverviewDrag} title={$t('trimOverview')}>
        <canvas bind:this={overviewCanvas} style="height: {OVERVIEW_H}px"></canvas>
        {#if duration}
          <div class="ov-sel" style="left: {pct(a / 10, 0, duration)}%; width: {pct(b / 10, 0, duration) - pct(a / 10, 0, duration)}%"></div>
          <div class="ov-view" style="left: {pct(viewStart, 0, duration)}%; width: {pct(viewLen, 0, duration)}%"></div>
          {#if playhead !== null}
            <div class="playhead" style="left: {pct(playhead, 0, duration)}%"></div>
          {/if}
        {/if}
      </div>

      <div class="detail-wrap">
        <div class="detail" bind:clientWidth={detailW} on:mousedown={(e) => startDrag(e, 'track')} on:wheel|nonpassive={onWheel}>
          <canvas bind:this={detailCanvas} style="height: {DETAIL_H}px"></canvas>
          {#if duration}
            {#if selRight > 0 && selLeft < 100}
              <div
                class="sel"
                class:dragging={drag?.kind === 'move'}
                style="left: {Math.max(0, selLeft)}%; width: {Math.min(100, selRight) - Math.max(0, selLeft)}%"
                on:mousedown={(e) => startDrag(e, 'move')}
                title={$t('trimDragSection')}
              ></div>
            {/if}
            {#if selLeft >= 0 && selLeft <= 100}
              <div class="handle start" style="left: {selLeft}%" on:mousedown={(e) => startDrag(e, 'start')} title={$t('trimStart')}><span></span></div>
            {/if}
            {#if selRight >= 0 && selRight <= 100}
              <div class="handle end" style="left: {selRight}%" on:mousedown={(e) => startDrag(e, 'end')} title={$t('trimEnd')}><span></span></div>
            {/if}
            {#if headPct !== null && headPct >= 0 && headPct <= 100}
              <div class="playhead" style="left: {headPct}%"></div>
            {/if}
          {/if}
          {#if waveState === 'loading'}
            <div class="wave-msg">{$t('trimLoading')}</div>
          {/if}
        </div>
        <div class="ruler">
          <span>{fmt(Math.round(viewStart * 10), $locale, useMinutes)} s</span>
          <div class="zoom-btns">
            <button type="button" on:click={() => zoom(1.6)} disabled={!canZoomOut} title={$t('trimZoomOut')} aria-label={$t('trimZoomOut')}>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><line x1="21" y1="21" x2="16.65" y2="16.65"/><line x1="8" y1="11" x2="14" y2="11"/></svg>
            </button>
            <button type="button" on:click={() => zoom(1 / 1.6)} disabled={!canZoomIn} title={$t('trimZoomIn')} aria-label={$t('trimZoomIn')}>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><line x1="21" y1="21" x2="16.65" y2="16.65"/><line x1="8" y1="11" x2="14" y2="11"/><line x1="11" y1="8" x2="11" y2="14"/></svg>
            </button>
          </div>
          <span>{fmt(Math.round((viewStart + viewLen) * 10), $locale, useMinutes)} s</span>
        </div>
        {#if waveState === 'error'}
          <div class="wave-note">{$t('trimNoWave')}</div>
        {/if}
      </div>

      <div class="fields">
        <div class="field">
          <span class="field-label">{$t('trimStart')}</span>
          <div class="num-input">
            <button type="button" class="num-btn" on:click={() => stepField('start', -1)} disabled={a <= Math.max(0, b - MAX10)} aria-label="-0.1 s">−</button>
            <input
              type="text"
              inputmode="decimal"
              bind:value={startText}
              on:focus={() => editing = 'start'}
              on:blur={() => commitField('start')}
              on:keydown={(e) => fieldKeydown(e, 'start')}
              aria-label={$t('trimStart')}
            />
            <button type="button" class="num-btn" on:click={() => stepField('start', 1)} disabled={a >= b - Math.min(MIN10, maxT10)} aria-label="+0.1 s">+</button>
          </div>
        </div>
        <div class="field">
          <span class="field-label">{$t('trimEnd')}</span>
          <div class="num-input">
            <button type="button" class="num-btn" on:click={() => stepField('end', -1)} disabled={b <= a + Math.min(MIN10, maxT10)} aria-label="-0.1 s">−</button>
            <input
              type="text"
              inputmode="decimal"
              bind:value={endText}
              on:focus={() => editing = 'end'}
              on:blur={() => commitField('end')}
              on:keydown={(e) => fieldKeydown(e, 'end')}
              aria-label={$t('trimEnd')}
            />
            <button type="button" class="num-btn" on:click={() => stepField('end', 1)} disabled={b >= Math.min(maxT10, a + MAX10)} aria-label="+0.1 s">+</button>
          </div>
        </div>
        <div class="field">
          <span class="field-label">{$t('trimDuration')}</span>
          <div class="len-row">
            <div class="num-input" class:at-max={b - a >= MAX10}>
              <button type="button" class="num-btn" on:click={() => stepField('len', -1)} disabled={b - a <= Math.min(MIN10, maxT10)} aria-label="-0.1 s">−</button>
              <input
                type="text"
                inputmode="decimal"
                bind:value={lenText}
                on:focus={() => editing = 'len'}
                on:blur={() => commitField('len')}
                on:keydown={(e) => fieldKeydown(e, 'len')}
                aria-label={$t('trimDuration')}
                title={$t('trimDurationHint').replace('{n}', fmt(lenMax, $locale, false))}
              />
              <button type="button" class="num-btn" on:click={() => stepField('len', 1)} disabled={b - a >= lenMax} aria-label="+0.1 s">+</button>
            </div>
            <span class="len-max">/ {fmt(MAX10, $locale, false)} s max</span>
          </div>
        </div>
      </div>
    {/if}

    <div class="trim-footer">
      <button type="button" class="play-btn" class:on={playing} on:click={() => (playing ? stop() : play())} disabled={!duration || audioError}>
        {#if playing}
          <svg viewBox="0 0 24 24" fill="currentColor"><rect x="6" y="6" width="12" height="12" rx="1.5"/></svg>
          {$t('trimStop')}
        {:else}
          <svg viewBox="0 0 24 24" fill="currentColor"><path d="M7 5.5v13a1 1 0 0 0 1.5.86l10.5-6.5a1 1 0 0 0 0-1.72L8.5 4.64A1 1 0 0 0 7 5.5z"/></svg>
          {$t('trimPlay')}
        {/if}
      </button>
      <button type="button" class="ghost-btn" on:click={resetSel} disabled={!duration} title={$t('trimResetHint').replace('{n}', MAX_SOUND_SECONDS)}>{$t('trimReset')}</button>
      <div class="spacer"></div>
      <button type="button" class="ghost-btn" on:click={onCancel}>{$t('cancel')}</button>
      <button type="button" class="save-btn" on:click={save} disabled={!duration} use:focusOnOpen>{$t('save')}</button>
    </div>
  </div>
</div>

<style>
  .trim-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.6);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 700; /* above Settings, like its other popups; NotifyModal stays above */
  }
  .trim-box {
    background: linear-gradient(var(--bg-secondary), var(--bg-secondary)) padding-box,
                var(--accent-gradient) border-box;
    border: 2px solid transparent;
    border-radius: 12px;
    width: 760px;
    max-width: 94vw;
    max-height: 92vh;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 16px 20px 16px;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5), 0 0 0 4px var(--accent-subtle);
    user-select: none;
  }
  .trim-header { display: flex; align-items: flex-start; gap: 12px; }
  .trim-titles { flex: 1; min-width: 0; }
  .trim-header h2 { margin: 0; font-size: 17px; color: var(--text-primary); }
  .trim-file {
    margin-top: 3px;
    font-size: 12.5px;
    color: var(--text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .trim-x {
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: 15px;
    cursor: pointer;
    padding: 4px 6px;
    border-radius: 4px;
  }
  .trim-x:hover { color: var(--text-primary); background: var(--bg-hover); }
  .trim-help { margin: 0; font-size: 13px; line-height: 1.5; color: var(--text-secondary); }
  .trim-state { padding: 30px 0; text-align: center; color: var(--text-muted); }
  .trim-error { color: var(--danger); }

  canvas { display: block; width: 100%; }

  /* overview: the whole sound */
  .overview {
    position: relative;
    background: var(--bg-input);
    border: 1px solid var(--border);
    border-radius: 6px;
    cursor: pointer;
    overflow: hidden;
  }
  .ov-sel {
    position: absolute;
    top: 0;
    bottom: 0;
    min-width: 2px;
    background: var(--accent-subtle-bg);
    border-left: 1px solid var(--accent);
    border-right: 1px solid var(--accent);
    pointer-events: none;
  }
  .ov-view {
    position: absolute;
    top: 0;
    bottom: 0;
    min-width: 4px;
    border: 1.5px solid var(--text-secondary);
    border-radius: 4px;
    background: rgba(255, 255, 255, 0.04);
    pointer-events: none;
  }

  /* detail: the part being edited */
  .detail-wrap { display: flex; flex-direction: column; gap: 4px; }
  .detail {
    position: relative;
    background: var(--bg-input);
    border: 1px solid var(--border);
    border-radius: 8px;
    cursor: crosshair;
  }
  .sel {
    position: absolute;
    top: 0;
    bottom: 0;
    background: var(--accent-subtle-bg);
    border-top: 2px solid var(--accent);
    border-bottom: 2px solid var(--accent);
    cursor: grab;
  }
  .sel.dragging { cursor: grabbing; }
  .handle {
    position: absolute;
    top: -4px;
    bottom: -4px;
    width: 14px;
    margin-left: -7px;
    cursor: ew-resize;
    display: flex;
    justify-content: center;
    z-index: 2;
  }
  .handle::before {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: 6px;
    width: 2px;
    background: var(--accent);
    border-radius: 1px;
  }
  .handle span {
    position: absolute;
    top: 50%;
    width: 12px;
    height: 26px;
    margin-top: -13px;
    border-radius: 4px;
    background: var(--accent-bg);
    border: 2px solid var(--bg-secondary);
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.4);
  }
  .handle:hover span { background: var(--accent-hover-bg); }
  .playhead {
    position: absolute;
    top: 0;
    bottom: 0;
    width: 2px;
    margin-left: -1px;
    background: var(--text-primary);
    box-shadow: 0 0 4px rgba(0, 0, 0, 0.5);
    pointer-events: none;
    z-index: 3;
  }
  .wave-msg {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 13px;
    color: var(--text-muted);
    pointer-events: none;
  }
  .wave-note { font-size: 12px; color: var(--text-muted); }
  .ruler {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 11.5px;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .zoom-btns { display: flex; gap: 4px; }
  .zoom-btns button {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 24px;
    padding: 0;
    background: var(--bg-button);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-secondary);
    cursor: pointer;
  }
  .zoom-btns button svg { width: 15px; height: 15px; }
  .zoom-btns button:hover:not(:disabled) { color: var(--accent); border-color: var(--accent); }
  .zoom-btns button:disabled { opacity: 0.4; cursor: default; }

  /* Start / End / Duration */
  .fields { display: flex; flex-wrap: wrap; gap: 14px 26px; align-items: flex-end; }
  .field { display: flex; flex-direction: column; gap: 5px; }
  .field-label { font-size: 12px; font-weight: 600; color: var(--text-secondary); }
  .num-input {
    display: flex;
    align-items: center;
    border: 1px solid var(--border);
    border-radius: 6px;
    overflow: hidden;
    background: var(--bg-input);
  }
  .num-input:focus-within { border-color: var(--accent); }
  .num-input input {
    width: 70px;
    border: none;
    background: transparent;
    color: var(--text-primary);
    text-align: center;
    font-size: 13.5px;
    padding: 6px 4px;
    outline: none;
    font-variant-numeric: tabular-nums;
    user-select: text;
  }
  .num-btn {
    width: 30px;
    align-self: stretch;
    background: var(--bg-button);
    border: none;
    color: var(--text-primary);
    font-size: 15px;
    cursor: pointer;
  }
  .num-btn:hover:not(:disabled) { background: var(--accent-subtle-bg); color: var(--accent); }
  .num-btn:disabled { opacity: 0.35; cursor: default; }
  .len-row { display: flex; align-items: center; gap: 8px; }
  .num-input.at-max input { color: var(--accent); font-weight: 700; }
  .len-max { font-size: 12px; color: var(--text-muted); white-space: nowrap; }

  .trim-footer {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
  .spacer { flex: 1; }
  .play-btn, .ghost-btn, .save-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    border-radius: 6px;
    padding: 7px 14px;
    font-size: 13px;
    cursor: pointer;
  }
  .play-btn svg { width: 14px; height: 14px; }
  .play-btn {
    background: var(--bg-button);
    border: 1px solid var(--accent);
    color: var(--text-primary);
    min-width: 150px;
    justify-content: center;
  }
  .play-btn svg { color: var(--accent); }
  .play-btn:hover:not(:disabled) { background: var(--accent-subtle-bg); }
  .play-btn.on { background: var(--accent-subtle-bg); }
  .ghost-btn {
    background: var(--bg-button);
    border: 1px solid var(--border);
    color: var(--text-primary);
  }
  .ghost-btn:hover:not(:disabled) { background: var(--bg-hover); }
  .save-btn {
    background: var(--accent-bg);
    border: none;
    color: white;
    padding: 8px 18px;
  }
  .save-btn:hover:not(:disabled) { background: var(--accent-hover-bg); }
  .play-btn:disabled, .ghost-btn:disabled, .save-btn:disabled { opacity: 0.45; cursor: default; }
</style>
