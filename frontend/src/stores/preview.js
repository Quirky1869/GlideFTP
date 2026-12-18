// Quick preview of a file (Space in a file panel, v1.8.1 #166).
// preview = null, or { side, entry, state: 'loading'|'ready'|'error', result, error }
// result = { kind: 'image'|'pdf'|'text'|'unsupported'|'tooLarge', data, size, truncated }
//
// Space (setting previewSpaceMode):
//  - 'hold' (default): shown while Space is held, closed when it is released
//  - 'mixed': a short press keeps it open (Space / Escape close it), a long
//    press (HOLD_MS or more) closes it on release
// Auto-repeats are ignored; a release followed by a repeat within 40 ms
// (sent by some systems while a key is held) is not a release.
import { writable, get } from 'svelte/store';
import { PreviewLocalFile, PreviewRemoteFile, CancelPreview } from '../../wailsjs/go/main/App.js';
import { settings } from './settings.js';

export const preview = writable(null);
let seq = 0;

const HOLD_MS = 400;
let holding = false;     // Space still down since it opened the preview
let holdStart = 0;
let releaseTimer = null;
let listening = false;

export async function openPreview(side, entry) {
  if (!entry || entry.isDir) return;
  const id = ++seq;
  preview.set({ side, entry, state: 'loading', result: null, error: '' });
  listen(true);
  try {
    const result = side === 'local'
      ? await PreviewLocalFile(entry.path)
      : await PreviewRemoteFile(entry.path, entry.size || 0);
    if (id === seq) preview.update(p => p && { ...p, state: 'ready', result });
  } catch (e) {
    if (id !== seq || String(e) === 'cancelled') return;
    preview.update(p => p && { ...p, state: 'error', error: String(e?.message || e) });
  }
}

// Space pressed on a file in a panel.
export function startPreviewHold(side, entry) {
  holding = true;
  holdStart = Date.now();
  openPreview(side, entry);
}

export function closePreview() {
  const p = get(preview);
  seq++;
  holding = false;
  clearTimeout(releaseTimer);
  listen(false);
  if (p?.side === 'remote' && p.state === 'loading') CancelPreview().catch(() => {});
  preview.set(null);
}

function onKeydown(e) {
  if (e.key !== ' ') return;
  // Space never reaches the panel / the page while the preview is open
  e.preventDefault();
  e.stopPropagation();
  if (holding) {
    clearTimeout(releaseTimer); // repeat after a fake release: still held
    return;
  }
  if (!e.repeat) closePreview(); // open and kept: Space closes it
}

function onKeyup(e) {
  if (e.key !== ' ' || !holding) return;
  e.preventDefault();
  clearTimeout(releaseTimer);
  releaseTimer = setTimeout(release, 40);
}

function release() {
  holding = false;
  const mode = get(settings)?.previewSpaceMode === 'mixed' ? 'mixed' : 'hold';
  if (mode === 'hold' || Date.now() - holdStart >= HOLD_MS) closePreview();
}

// Window lost the focus while Space was held: the release will never come.
function onBlur() {
  if (holding) release();
}

function listen(on) {
  if (on === listening) return;
  listening = on;
  const fn = on ? window.addEventListener : window.removeEventListener;
  fn.call(window, 'keydown', onKeydown, true);
  fn.call(window, 'keyup', onKeyup, true);
  fn.call(window, 'blur', onBlur);
}
