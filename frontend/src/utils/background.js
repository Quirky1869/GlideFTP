// Window background picture (v1.8.2 #188): its effects as CSS, and which
// background to show. No display here, so it can be tested on its own.
// Same defaults and ranges as internal/background (Go).

export const BG_DEFAULT = Object.freeze({
  image: '', opacity: 100, blur: 0, brightness: 100, contrast: 100, saturation: 100,
  smoke: 0, smokeColor: '#000000', smokeStyle: 'flat', fit: 'cover',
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

// background-size / -repeat / -position of the picture
export function bgFit(fit) {
  switch (fit) {
    case 'contain': return { size: 'contain', repeat: 'no-repeat', position: 'center' };
    case 'center': return { size: 'auto', repeat: 'no-repeat', position: 'center' };
    case 'tile': return { size: 'auto', repeat: 'repeat', position: 'top left' };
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

// Which background to show: on the home screen the Settings' home one;
// while connected, the active tab's site (its own, none, or the Settings'
// connected one when it is turned on). A connection opened without a
// saved site uses the site of the same account when exactly one matches.
export function resolveBackground({ settings, connections, activeId, sites }) {
  const home = settings?.background?.image ? withDefaults(settings.background) : null;
  if (!connections?.length) return home;
  const conn = connections.find(c => c.id === activeId) || connections[0];
  let site = conn?.siteId ? (sites || []).find(s => s.id === conn.siteId) : null;
  if (!site && conn) {
    const same = (sites || []).filter(s => accountOf(s) === accountOf(conn));
    if (same.length === 1) site = same[0];
  }
  if (site?.bgMode === 'custom') return site.bg?.image ? withDefaults(site.bg) : null;
  if (site?.bgMode === 'none') return null;
  const connected = settings?.backgroundConnected;
  return settings?.backgroundConnectedOn && connected?.image ? withDefaults(connected) : null;
}
