// Interface animations (v1.8.2 #168), all switched off by the setting
// `animations` (duration 0 = shown / hidden at once, like before).

// Rises quickly then wobbles a little around 1 before settling, like a
// jelly: 0 → 1 + a over the first 60 %, then a damped wave back to 1.
export function jellyEase(t, a = 0.04) {
  if (t < 0.6) {
    const u = t / 0.6;
    return (1 + a) * (1 - Math.pow(1 - u, 3));
  }
  const v = (t - 0.6) / 0.4;
  return 1 + a * Math.exp(-4 * v) * Math.cos(2 * Math.PI * v);
}

// Svelte transition: the element grows from its bottom edge to its full
// height (and shrinks back down when it leaves: Svelte plays it in reverse,
// so the little wobble comes first, then it slides down). The bounce is 4 %
// of the height, 10 px at most, so a tall panel doesn't jump around.
// Options ratio / max: bounce share of the height and its cap in px (a thin
// bar needs a bigger share to show a bounce at all).
export function jellyRise(node, { enabled = true, duration = 620, ratio = 0.04, max = 10 } = {}) {
  const h = node.offsetHeight;
  const a = h > 0 ? Math.min(ratio, max / h) : 0;
  // The vertical padding is scaled too, so a padded bar really starts at 0.
  const cs = getComputedStyle(node);
  const pt = parseFloat(cs.paddingTop) || 0;
  const pb = parseFloat(cs.paddingBottom) || 0;
  const borders = (parseFloat(cs.borderTopWidth) || 0) + (parseFloat(cs.borderBottomWidth) || 0);
  const content = Math.max(0, h - pt - pb - borders);
  const borderBox = cs.boxSizing === 'border-box'; // height then counts padding + borders
  return {
    duration: enabled ? duration : 0,
    css: (t) => {
      const e = Math.max(0, jellyEase(t, a));
      const height = borderBox ? e * (content + pt + pb) + borders : e * content;
      return `height: ${height}px; padding-top: ${e * pt}px; padding-bottom: ${e * pb}px; overflow: hidden;`;
    },
  };
}

// Svelte transition: grows from a dot at its centre to its full size with
// a small jelly bounce (a bit bigger, then a wobble where width and height
// swing in opposite ways before settling), and does it backwards when it
// leaves (wobble, then shrinks back to a dot). No fade: it stays opaque.
// For centred windows (Sites...).
// Option origin: CSS transform-origin (default the centre); a menu opened
// at the mouse grows from its corner at the pointer.
export function jellyZoom(node, { enabled = true, duration = 560, origin = '' } = {}) {
  return {
    duration: enabled ? duration : 0,
    css: (t) => {
      const base = jellyEase(t, 0.05);
      let w = 0;
      if (t > 0.6) {
        const v = (t - 0.6) / 0.4;
        w = 0.025 * Math.exp(-3 * v) * Math.sin(3 * Math.PI * v);
      }
      const sx = Math.max(0.002, base + w);
      const sy = Math.max(0.002, base - w);
      return `transform: scale(${sx}, ${sy});${origin ? ` transform-origin: ${origin};` : ''}`;
    },
  };
}

// Svelte transition: slides in from the right edge of the window with the
// same jelly bounce as jellyRise (goes a little too far left, then settles),
// and back out to the right when it leaves. For panels stuck to the right
// edge (Settings). The bounce is 4 % of the width, 10 px at most; while it
// is past its place, a solid shadow in the panel colour fills the gap it
// leaves on its right, so the screen edge never shows through.
export function jellySlide(node, { enabled = true, duration = 620, shadow = 0.4 } = {}) {
  const w = node.offsetWidth;
  const a = w > 0 ? Math.min(0.04, 10 / w) : 0;
  const gap = Math.ceil(a * w) + 2;
  return {
    duration: enabled ? duration : 0,
    css: (t) => `transform: translateX(${(1 - jellyEase(t, a)) * w}px); box-shadow: -8px 0 32px rgba(0,0,0,${shadow}), ${gap}px 0 0 0 var(--bg-secondary);`,
  };
}

// Svelte action for a group of buttons where one is `.active` (Settings >
// Theme / Language): the accent background is one pill (the group's child
// `.toggle-pill`) that slides to the active button with the jelly bounce,
// like the Interface tabs. Buttons can have different widths, so the pill is
// measured on the active one. While it travels the group gets `.moving`
// (the other buttons drop their own background, else they would hide it).
// CSS off switch: html[data-no-anim] (no transition, no `.moving`).
// Options (other groups): item = selector of the buttons, pill = selector
// of the pill (a direct child), active = class marking the chosen button.
export function slidingPill(node, { item = '.toggle-btn', pill: pillSel = '.toggle-pill', active = 'active' } = {}) {
  const pill = node.querySelector(':scope > ' + pillSel);
  if (!pill) return {};
  let current = null;
  let flip = false;
  let movingTimer;

  function place(animate) {
    const btn = node.querySelector(`${item}.${active}`);
    if (!btn) { pill.style.opacity = '0'; current = null; return; }
    if (btn === current) {
      // Same button: only follow it if it moved (list reordered, layout
      // change), without animation; untouched otherwise (an ongoing slide
      // must not be cut by unrelated class changes).
      const same = pill.style.left === btn.offsetLeft + 'px' && pill.style.top === btn.offsetTop + 'px'
        && pill.style.width === btn.offsetWidth + 'px' && pill.style.height === btn.offsetHeight + 'px';
      if (same) return;
      animate = false;
    }
    const anim = animate && current && current !== btn && !document.documentElement.hasAttribute('data-no-anim');
    pill.classList.toggle('no-trans', !anim);
    pill.style.opacity = '1';
    pill.style.left = btn.offsetLeft + 'px';
    pill.style.top = btn.offsetTop + 'px';
    pill.style.width = btn.offsetWidth + 'px';
    pill.style.height = btn.offsetHeight + 'px';
    if (anim) {
      flip = !flip;
      pill.classList.toggle('flip-a', flip);
      pill.classList.toggle('flip-b', !flip);
      node.classList.add('moving');
      clearTimeout(movingTimer);
      movingTimer = setTimeout(() => node.classList.remove('moving'), 450);
    }
    current = btn;
  }

  place(false);
  // Only the buttons' class changes count (the pill's own flip classes would
  // otherwise re-place it without transition and cut the slide).
  const mo = new MutationObserver((records) => {
    if (records.some(r => r.target !== pill)) place(true);
  });
  mo.observe(node, { subtree: true, childList: true, attributes: true, attributeFilter: ['class'] });
  // Text changes (language switch: "Dark" / "Sombre") change the widths.
  const ro = new ResizeObserver(() => place(false));
  node.querySelectorAll(item).forEach(b => ro.observe(b));
  return {
    destroy() { mo.disconnect(); ro.disconnect(); clearTimeout(movingTimer); },
  };
}

// Svelte transition: unrolls from its top edge down (clip-path, no layout
// change), no bounce; rolls back up when it leaves. For dropdown lists
// (Settings > Theme), user's choice: no jelly effect there.
// `up: true` = a list opening upwards (above its field): it unrolls from
// its bottom edge up and rolls back down.
export function unroll(node, { enabled = true, duration = 260, up = false } = {}) {
  return {
    duration: enabled ? duration : 0,
    css: (t) => {
      const e = 1 - Math.pow(1 - t, 3); // cubic ease-out
      const hidden = (1 - e) * 100;
      return up
        ? `clip-path: inset(${hidden}% 0 0 0 round 10px);`
        : `clip-path: inset(0 0 ${hidden}% 0 round 10px);`;
    },
  };
}

// Svelte transition: a top-to-bottom wipe (clip-path, no layout change).
// Entering = revealed from its top edge down; leaving (`leave: true`) =
// erased from its top edge down. With the same duration on two elements
// stacked in one place, the edge of the leaving one and of the entering one
// move together: the new one replaces the old from top to bottom
// (site manager, another site picked while editing, v1.8.2 #176).
export function wipeDown(node, { enabled = true, duration = 420, leave = false } = {}) {
  return {
    duration: enabled ? duration : 0,
    css: (t) => {
      const e = t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2; // cubic in-out
      return leave
        ? `clip-path: inset(${(1 - e) * 100}% 0 0 0);`
        : `clip-path: inset(0 0 ${(1 - e) * 100}% 0);`;
    },
  };
}
