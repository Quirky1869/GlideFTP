// Svelte action for a small dialog of buttons shown over another window
// (Sites window: "Connection already active", password prompt - v1.8.2
// #181). Opening it does not move the focus by itself, so the keys kept
// acting on the window below: this action
//  - focuses the first enabled button when it opens (option focus: false
//    when a field of the dialog takes the focus itself),
//  - Up / Down move between its enabled buttons (wrapping around),
//  - Escape calls onEscape, without closing the window below,
//  - gives the focus back to the element that had it, when it closes
//    (unless the focus already moved somewhere else).
// Tab / Shift+Tab stay inside through trapFocus (use both).
export function dialogKeys(node, { onEscape = null, focus = true } = {}) {
  let escape = onEscape;
  const before = document.activeElement;
  const buttons = () => [...node.querySelectorAll('button:not([disabled])')]
    .filter(b => b.tabIndex !== -1);

  if (focus) requestAnimationFrame(() => buttons()[0]?.focus());

  function onKeydown(e) {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      escape?.();
      return;
    }
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    if (e.target?.closest?.('input, textarea, select')) return;
    const list = buttons();
    if (!list.length) return;
    e.preventDefault();
    e.stopPropagation();
    const i = list.indexOf(document.activeElement);
    const step = e.key === 'ArrowDown' ? 1 : -1;
    const next = i < 0 ? (step > 0 ? 0 : list.length - 1) : (i + step + list.length) % list.length;
    list[next].focus();
  }
  node.addEventListener('keydown', onKeydown);
  return {
    update(opts) { escape = opts?.onEscape ?? null; },
    destroy() {
      node.removeEventListener('keydown', onKeydown);
      // Not if the focus already went elsewhere (e.g. the password prompt
      // opened by "Keep" while this one plays its closing animation)
      const a = document.activeElement;
      const lost = !a || a === document.body || node.contains(a);
      if (lost && before?.isConnected) before.focus({ preventScroll: true });
    },
  };
}
