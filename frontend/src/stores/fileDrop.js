// Files dropped from the system file manager (v1.8.2 #172). Two sources:
//  - the page's own drop event, when the engine gives the files' URIs
//    (text/uri-list with file:// URIs, WebKitGTK on Linux);
//  - Wails' OnFileDrop (main.go DragAndDrop.EnableFileDrop), the only one
//    giving real paths on Windows (WebView2).
// Each FileBrowser checks whether the drop landed on it.
import { writable } from 'svelte/store';
import { OnFileDrop } from '../../wailsjs/runtime/runtime.js';

// { x, y, paths, ts } of the last drop
export const fileDrop = writable(null);

// A Wails drop is accepted only next to a real drop of files in the page
// (a DOM "drop" from outside, see isOsFileDrop). On Linux Wails keeps the paths
// of a file drag that was released elsewhere, and would hand them to the
// next drop - a drag between the two panels would then send those files.
const PAIR_MS = 1500;
let lastDomDrop = 0;
let domHandledAt = 0; // the page's drop already gave the paths: skip Wails'
let pending = null;   // Wails drop waiting for its DOM drop (order not fixed)

function accept(d) {
  fileDrop.set({ ...d, ts: Date.now() });
}

// file:///home/u/a%20b.jpg → /home/u/a b.jpg (file://host/... too)
function pathsFromUriList(text) {
  const out = [];
  for (const line of (text || '').split(/\r?\n/)) {
    const s = line.trim();
    if (!s || s.startsWith('#') || !s.toLowerCase().startsWith('file:')) continue;
    try {
      const u = new URL(s);
      let p = decodeURIComponent(u.pathname);
      if (/^\/[A-Za-z]:\//.test(p)) p = p.slice(1).replace(/\//g, '\\'); // file:///C:/...
      if (p) out.push(p);
    } catch {}
  }
  return out;
}

// A drop coming from outside the page: "Files" (Chrome / WebView2), or only
// "text/uri-list" (WebKitGTK 2.54 + Dolphin gives no "Files" type and hides
// the list itself - Wails then gives the paths). Drags between the panels
// carry our own type and are never counted.
export function isOsFileDrop(dt) {
  const types = [...(dt?.types || [])];
  if (types.includes('application/glideftp')) return false;
  return types.includes('Files') || types.includes('text/uri-list');
}

let started = false;
export function initFileDrop() {
  if (started) return;
  started = true;
  window.addEventListener('drop', (e) => {
    const dt = e.dataTransfer;
    if (!isOsFileDrop(dt)) return;
    let uris = '';
    try { uris = dt?.getData('text/uri-list') || ''; } catch {}
    const paths = pathsFromUriList(uris);
    if (paths.length) {
      domHandledAt = Date.now();
      pending = null;
      accept({ x: e.clientX, y: e.clientY, paths });
      return;
    }
    lastDomDrop = Date.now();
    if (pending && lastDomDrop - pending.at < PAIR_MS) accept(pending.d);
    pending = null;
  }, true);
  try {
    OnFileDrop((x, y, paths) => {
      if (!paths || !paths.length) return;
      if (Date.now() - domHandledAt < PAIR_MS) return; // already taken from the page
      const d = { x, y, paths };
      if (Date.now() - lastDomDrop < PAIR_MS) {
        lastDomDrop = 0; // one DOM drop pairs with one Wails drop
        accept(d);
      } else {
        pending = { d, at: Date.now() };
      }
    }, true);
  } catch (err) {
    console.error('OnFileDrop failed', err);
  }
}
