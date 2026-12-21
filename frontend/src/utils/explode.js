// Small "explosion" where rows were (v1.8.2 #168): held Delete reached the
// end of its bar. A red flash on each row and sparks flying out, drawn in
// a fixed layer above everything (independent of the rows, which may be
// deleted at once), removed after the animation. Web Animations API.
const COLORS = ['var(--danger)', '#ff8a3d', '#ffd166', '#ff5c5c'];
const MAX_ROWS = 15;
const SPARKS_PER_ROW = 12;

export function explodeRects(rects) {
  const visible = rects
    .filter(r => r.width > 0 && r.bottom > 0 && r.top < window.innerHeight)
    .slice(0, MAX_ROWS);
  if (!visible.length) return;
  const layer = document.createElement('div');
  layer.style.cssText = 'position:fixed;inset:0;pointer-events:none;z-index:6000;overflow:hidden';
  document.body.appendChild(layer);
  let longest = 0;

  for (const r of visible) {
    // flash: the row's shape lights up red then blows outwards
    const flash = document.createElement('div');
    flash.style.cssText = `position:absolute;left:${r.left}px;top:${r.top}px;width:${r.width}px;height:${r.height}px;border-radius:4px;background:var(--danger);`;
    layer.appendChild(flash);
    flash.animate([
      { opacity: 0.75, transform: 'scale(1, 1)' },
      { opacity: 0, transform: 'scale(1.06, 1.9)' },
    ], { duration: 380, easing: 'cubic-bezier(0.2, 0.8, 0.3, 1)', fill: 'forwards' });

    // sparks: from random points along the row, flying out and falling a bit
    for (let i = 0; i < SPARKS_PER_ROW; i++) {
      const s = document.createElement('div');
      const size = 3 + Math.random() * 4;
      const x = r.left + Math.random() * r.width;
      const y = r.top + r.height / 2;
      s.style.cssText = `position:absolute;left:${x}px;top:${y}px;width:${size}px;height:${size}px;border-radius:${Math.random() < 0.5 ? '50%' : '1px'};background:${COLORS[i % COLORS.length]};`;
      layer.appendChild(s);
      const angle = Math.random() * Math.PI * 2;
      const dist = 25 + Math.random() * 60;
      const dx = Math.cos(angle) * dist;
      const dy = Math.sin(angle) * dist * 0.7;
      const duration = 450 + Math.random() * 350;
      longest = Math.max(longest, duration);
      s.animate([
        { transform: 'translate(0, 0) scale(1)', opacity: 1 },
        { transform: `translate(${dx * 0.7}px, ${dy * 0.7}px) scale(1)`, opacity: 1, offset: 0.55 },
        { transform: `translate(${dx}px, ${dy + 18}px) scale(0.3)`, opacity: 0 },
      ], { duration, easing: 'cubic-bezier(0.15, 0.7, 0.4, 1)', fill: 'forwards' });
    }
  }
  setTimeout(() => layer.remove(), Math.max(longest, 400) + 60);
}
