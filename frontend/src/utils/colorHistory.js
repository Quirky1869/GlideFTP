// Recent accent colours of the colour picker (Settings > Appearance >
// Colour): last 8 plain colours and last 8 gradients, in localStorage.
// Shared by ColorPicker.svelte and the first steps window (v1.8.2 #182),
// whose final colour is added too. Hex values are kept lower case, like the
// picker writes them.
export const HISTORY_KEY = 'glideftp_color_history';
export const GRADIENT_HISTORY_KEY = 'glideftp_gradient_history'; // [{ c1, c2, a }]
const MAX = 8;

export function loadHistory(key) {
  try {
    const stored = localStorage.getItem(key);
    if (stored) return JSON.parse(stored);
  } catch {}
  return [];
}

function store(key, list) {
  try { localStorage.setItem(key, JSON.stringify(list)); } catch {}
}

// Puts the colour first (no duplicate) and returns the new list.
export function addColorHistory(c, list = loadHistory(HISTORY_KEY)) {
  const c1 = (c || '').toLowerCase();
  const next = [c1, ...list.filter(x => (x || '').toLowerCase() !== c1)].slice(0, MAX);
  store(HISTORY_KEY, next);
  return next;
}

// Same for a gradient; angleOf normalises the stored angles before comparing.
export function addGradientHistory(c1, c2, a, angleOf = (x) => x, list = loadHistory(GRADIENT_HISTORY_KEY)) {
  const g = { c1: (c1 || '').toLowerCase(), c2: (c2 || '').toLowerCase(), a };
  const next = [g, ...list.filter(p => (p.c1 || '').toLowerCase() !== g.c1 || (p.c2 || '').toLowerCase() !== g.c2 || angleOf(p.a) !== a)].slice(0, MAX);
  store(GRADIENT_HISTORY_KEY, next);
  return next;
}
