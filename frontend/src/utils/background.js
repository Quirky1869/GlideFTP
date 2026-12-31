// Window background picture (v1.8.2 #188): its effects as CSS, and which
// background to show. No display here, so it can be tested on its own.
// Same defaults and ranges as internal/background (Go).

export const BG_DEFAULT = Object.freeze({
  image: '', opacity: 100, blur: 0, brightness: 100, contrast: 100, saturation: 100,
  smoke: 0, smokeColor: '#000000', smokeStyle: 'flat', fit: 'cover', tile: 240,
});

// Slider settings of the editor: key, min, max, unit
export const BG_EFFECTS = [
  { key: 'opacity', min: 0, max: 100, unit: '%' },
  { key: 'blur', min: 0, max: 40, unit: 'px' },
  { key: 'brightness', min: 0, max: 200, unit: '%' },
  { key: 'contrast', min: 0, max: 200, unit: '%' },
  { key: 'saturation', min: 0, max: 200, unit: '%' },
  { key: 'smoke', min: 0, max: 100, unit: '%' },
];
// Width of one tile in the mosaic placement
export const BG_TILE = { key: 'tile', min: 40, max: 1200, unit: 'px' };

export function withDefaults(bg) {
  return { ...BG_DEFAULT, ...(bg || {}) };
}

// CSS filter of the picture
export function bgFilter(bg) {
  const b = withDefaults(bg);
  const parts = [];
  if (b.blur > 0) parts.push(`blur(${b.blur}px)`);
  if (b.brightness !== 100) parts.push(`brightness(${b.brightness}%)`);
  if (b.contrast !== 100) parts.push(`contrast(${b.contrast}%)`);
  if (b.saturation !== 100) parts.push(`saturate(${b.saturation}%)`);
  return parts.join(' ') || 'none';
}

// background-size / -repeat / -position of the picture. Mosaic: tiles of
// `tile` px wide (the picture's own size made a 2-3 copies "mosaic").
export function bgFit(fit, tile = BG_DEFAULT.tile) {
  switch (fit) {
    case 'contain': return { size: 'contain', repeat: 'no-repeat', position: 'center' };
    case 'center': return { size: 'auto', repeat: 'no-repeat', position: 'center' };
    case 'tile': return { size: `${tile || BG_DEFAULT.tile}px auto`, repeat: 'repeat', position: 'top left' };
    default: return { size: 'cover', repeat: 'no-repeat', position: 'center' };
  }
}

// The smoke veil: its CSS background (opacity = smoke %)
export function smokeBackground(bg) {
  const b = withDefaults(bg);
  const c = b.smokeColor === 'accent' ? 'var(--accent)' : b.smokeColor;
  if (b.smokeStyle === 'gradient') return `linear-gradient(to bottom, transparent, ${c})`;
  if (b.smokeStyle === 'vignette') return `radial-gradient(ellipse at center, transparent 35%, ${c} 100%)`;
  return c;
}

const accountOf = (x) => `${x.protocol}|${(x.host || '').trim().toLowerCase()}|${x.port}|${x.user || ''}`;

// The active connection and its saved site (null when none: a connection
// opened without a saved site uses the site of the same account when
// exactly one matches).
export function activeSiteOf({ connections, activeId, sites }) {
  if (!connections?.length) return { conn: null, site: null };
  const conn = connections.find(c => c.id === activeId) || connections[0];
  let site = conn?.siteId ? (sites || []).find(s => s.id === conn.siteId) : null;
  if (!site && conn) {
    const same = (sites || []).filter(s => accountOf(s) === accountOf(conn));
    if (same.length === 1) site = same[0];
  }
  return { conn, site: site || null };
}

// Effects of the background once connected: the site's own (its picture
// kept apart), else those of the home screen; without a saved site the
// Settings' backgroundConnected effects.
export function connectedEffects(settings, site) {
  const { image, ...home } = withDefaults(settings?.background);
  if (site) {
    const { image: _i, ...own } = site.bg || {};
    return { ...home, ...own };
  }
  const { image: _j, ...adhoc } = withDefaults(settings?.backgroundConnected);
  return adhoc;
}

// Which background to show: on the home screen the Settings' home one.
// Once connected (only when backgroundConnectedOn): the active tab's site
// picture ("custom"), none ("none") or the home picture, with the site's
// own effects (connectedEffects).
export function resolveBackground({ settings, connections, activeId, sites }) {
  const home = settings?.background?.image ? withDefaults(settings.background) : null;
  if (!connections?.length) return home;
  if (!settings?.backgroundConnectedOn) return null;
  const { site } = activeSiteOf({ connections, activeId, sites });
  if (site?.bgMode === 'none') return null;
  const image = site?.bgMode === 'custom' ? site.bg?.image : settings?.background?.image;
  if (!image) return null;
  return { ...withDefaults(connectedEffects(settings, site)), image };
}
