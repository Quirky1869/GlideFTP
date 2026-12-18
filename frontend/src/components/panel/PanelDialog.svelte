<script>
  import { jellyZoom } from '../../utils/motion.js';
  import { animationsOn } from '../../stores/settings.js';
  // Frame of the file panel's small dialogs (delete, name conflict, "where
  // should the new folder go?"): dark backdrop + centred box, focus kept
  // inside. Also holds the look shared by their content (message, name
  // badge, button rows), hence the :global() rules scoped to .confirm-box.
  import { trapFocus } from '../../utils/focusTrap.js';

  export let onBackdrop = () => {};  // click on the dark area around the box
  export let onKeydown = null;       // keys pressed inside the box (stopped there)
</script>

<div class="confirm-overlay" on:click|self={onBackdrop}>
  <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }}
    class="confirm-box"
    on:click|stopPropagation
    on:keydown={(e) => { if (onKeydown) { e.stopPropagation(); onKeydown(e); } }}
    use:trapFocus
  >
    <slot />
  </div>
</div>

<style>
.confirm-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1100;
}
.confirm-box {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 24px 28px;
  min-width: 280px;
  max-width: 90vw;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  box-shadow: 0 16px 48px rgba(0,0,0,0.4);
}
.confirm-box :global(.confirm-icon svg) { width: 36px; height: 36px; color: var(--danger); }
.confirm-box :global(.confirm-icon-neutral svg) { color: var(--accent); }
.confirm-box :global(.confirm-msg) { font-size: 15px; font-weight: 600; color: var(--text-primary); }
.confirm-box :global(.confirm-name) {
  font-size: 12px;
  color: var(--text-muted);
  background: var(--bg-hover);
  border-radius: 4px;
  padding: 3px 8px;
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.confirm-box :global(.confirm-actions) { display: flex; gap: 8px; margin-top: 4px; }
.confirm-box :global(.conflict-actions) { display: flex; gap: 6px; flex-wrap: wrap; justify-content: center; margin-top: 4px; }
.confirm-box :global(.confirm-cancel-btn) {
  background: var(--bg-button); border: 1px solid var(--border); border-radius: 5px;
  color: var(--text-secondary); padding: 7px 18px; font-size: 13px; cursor: pointer;
}
.confirm-box :global(.confirm-cancel-btn:hover:not(:disabled)) { background: var(--bg-button-hover); }
.confirm-box :global(.confirm-cancel-btn:disabled) { cursor: default; opacity: 0.5; }
.confirm-box :global(.conflict-replace-btn) {
  background: var(--accent-bg); border: none; border-radius: 5px;
  color: white; padding: 7px 14px; font-size: 13px; font-weight: 500; cursor: pointer;
}
.confirm-box :global(.conflict-replace-btn:hover) { background: var(--accent-hover-bg); }
.confirm-box :global(.conflict-rename-btn) {
  background: var(--bg-button); border: 1px solid var(--border); border-radius: 5px;
  color: var(--text-secondary); padding: 7px 14px; font-size: 13px; cursor: pointer;
}
.confirm-box :global(.conflict-rename-btn:hover) { background: var(--bg-button-hover); }
</style>
