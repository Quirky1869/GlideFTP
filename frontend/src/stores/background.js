// Window background picture (v1.8.2 #188): the background shown now
// (utils/background.js resolveBackground) and the pictures as data: URIs.
import { writable, derived } from 'svelte/store';
import { GetBackgroundImage, GetSites } from '../../wailsjs/go/main/App.js';
import { settings } from './settings.js';
import { connections, activeConnectionId } from './connection.js';
import { resolveBackground, withDefaults } from '../utils/background.js';

// Saved sites, kept up to date by the Sites window (their backgrounds)
export const bgSites = writable([]);
// While a background is being edited (Settings, a site's form): shown instead
export const bgPreview = writable(null);

export const activeBackground = derived(
  [settings, connections, activeConnectionId, bgSites, bgPreview],
  ([$s, $c, $id, $sites, $preview]) => {
    if ($preview) return $preview.image ? withDefaults($preview) : null;
    return resolveBackground({ settings: $s, connections: $c, activeId: $id, sites: $sites });
  },
);

// The panels let the picture show through only while connected
export const backgroundConnected = derived(
  [activeBackground, connections],
  ([$bg, $c]) => !!$bg && $c.length > 0,
);

const cache = new Map(); // name -> Promise<dataUrl>
export function backgroundImage(name) {
  if (!name) return Promise.resolve('');
  if (!cache.has(name)) {
    cache.set(name, GetBackgroundImage(name).catch(() => { cache.delete(name); return ''; }));
  }
  return cache.get(name);
}
// A picture just installed: its data URI is already known
export function rememberBackground(name, dataUrl) {
  if (name && dataUrl) cache.set(name, Promise.resolve(dataUrl));
}

// Only what the backgrounds need (never the passwords GetSites carries)
export function setBgSites(list) {
  bgSites.set((list || []).map(({ id, protocol, host, port, user, bgMode, bg }) => ({ id, protocol, host, port, user, bgMode, bg })));
}

export async function initBackground() {
  try { setBgSites(await GetSites()); } catch {}
}
