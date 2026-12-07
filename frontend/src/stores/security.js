// Master password (v1.8.1): lock state + inactivity auto-lock.
// Storage and checks are on the Go side (internal/vault, app_security.go);
// this store only drives LockScreen and the Settings "Sécurité" section.
import { writable, get } from 'svelte/store';
import { settings } from './settings.js';
import { GetSecurityStatus, Unlock, Lock } from '../../wailsjs/go/main/App.js';

// loaded false = status not read yet: LockScreen hides the app meanwhile, so
// a locked GlideFTP never shows its content for a split second at startup.
export const security = writable({
  loaded: false,
  enabled: false,
  locked: false,
  keyringAvailable: true,
  minLength: 8,
});

export async function refreshSecurity() {
  try {
    const s = await GetSecurityStatus();
    security.set({ ...s, loaded: true });
  } catch {
    security.update(s => ({ ...s, loaded: true }));
  }
  return get(security);
}

export async function unlockApp(password) {
  await Unlock(password); // throws 'wrong_password'
  lastActivity = Date.now();
  await refreshSecurity();
}

// The overlay shows at once, then the key is wiped on the Go side.
export async function lockApp() {
  const s = get(security);
  if (!s.enabled || s.locked) return;
  security.set({ ...s, locked: true });
  try { await Lock(); } catch {}
}

// ── Inactivity auto-lock ──
// Settings autoLockValue + autoLockUnit ('minutes' | 'hours'), 0 = off.
export function autoLockMs(s) {
  const v = Number(s?.autoLockValue) || 0;
  if (v <= 0) return 0;
  return v * (s.autoLockUnit === 'hours' ? 3600000 : 60000);
}

let lastActivity = Date.now();
let watching = false;

function delayPassed() {
  const sec = get(security);
  if (!sec.enabled || sec.locked) return false;
  const ms = autoLockMs(get(settings));
  return ms > 0 && Date.now() - lastActivity >= ms;
}

// Mouse / keyboard in the window. The first action after the delay is NOT
// carried out: it is stopped here (window, capture phase = before anything
// else sees it) and the lock screen appears instead.
function onActivity(e) {
  if (get(security).locked) return;
  if (delayPassed()) {
    if (e.cancelable) e.preventDefault();
    e.stopImmediatePropagation();
    lockApp();
    return;
  }
  lastActivity = Date.now();
}

// Called once from App.svelte. The timer also locks a window nobody touches
// (Date.now() based, so a sleeping computer counts too).
export function startSecurityWatch() {
  if (watching) return;
  watching = true;
  const opts = { capture: true, passive: false };
  for (const type of ['mousedown', 'mouseup', 'click', 'dblclick', 'keydown', 'wheel', 'contextmenu', 'touchstart', 'dragstart']) {
    window.addEventListener(type, onActivity, opts);
  }
  // mousemove: counted as activity, never blocked (no lock check on it, so a
  // mouse just passing over the window after the delay locks via the timer).
  window.addEventListener('mousemove', () => {
    if (!delayPassed()) lastActivity = Date.now();
  }, { capture: true, passive: true });
  setInterval(() => { if (delayPassed()) lockApp(); }, 10000);
  document.addEventListener('visibilitychange', () => { if (delayPassed()) lockApp(); });
}

// Settings: the delay changed or the master password was just turned on.
export function resetActivity() {
  lastActivity = Date.now();
}
