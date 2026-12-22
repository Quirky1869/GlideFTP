<script>
  // Light theme warning, the "flashbang mode" joke (Settings > Theme and the
  // first steps window, v1.8.2 #182). onAnswer(true) = go light, false =
  // stay. Escape answers No and stays here (must not close what is below).
  import { t } from '../i18n/index.js';
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  import { trapFocus } from '../utils/focusTrap.js';

  export let onAnswer = () => {};
  export let zIndex = 700;

  function focusOnOpen(node) {
    requestAnimationFrame(() => node.focus());
  }
</script>

<div class="flash-overlay" style="z-index: {zIndex}" on:click|self={() => onAnswer(false)}
  on:keydown={(e) => { if (e.key === 'Escape') { e.stopPropagation(); onAnswer(false); } }}>
  <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }} class="flash-box" use:trapFocus role="dialog" aria-modal="true">
    <div class="flash-icon">😎</div>
    <div class="flash-title">{$t('flashbangTitle')}</div>
    <div class="flash-msg">{$t('flashbangMsg')}</div>
    <div class="flash-actions">
      <button class="flash-no" use:focusOnOpen on:click={() => onAnswer(false)}>{$t('flashbangNo')}</button>
      <button class="flash-yes" on:click={() => onAnswer(true)}>{$t('flashbangYes')}</button>
    </div>
  </div>
</div>

<style>
.flash-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.6);
  display: flex;
  align-items: center;
  justify-content: center;
}
.flash-box {
  background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box,
              var(--accent-gradient) border-box;
  border: 2px solid transparent;
  border-radius: 10px;
  padding: 22px 26px;
  width: 400px;
  max-width: 95vw;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  text-align: center;
  box-shadow: 0 16px 48px rgba(0,0,0,0.5);
}
.flash-icon { font-size: 34px; line-height: 1; }
.flash-title { font-size: 16px; font-weight: 700; color: var(--text-primary); }
.flash-msg { font-size: 13px; color: var(--text-secondary); white-space: pre-line; }
.flash-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
  margin-top: 6px;
}
.flash-yes, .flash-no {
  width: 100%;
  border-radius: 6px;
  padding: 8px 14px;
  font-size: 13px;
  cursor: pointer;
}
.flash-no {
  background: var(--accent-bg) border-box;
  border: 1px solid transparent;
  color: white;
  font-weight: 600;
}
.flash-no:hover { background: var(--accent-hover-bg) border-box; }
.flash-yes {
  background: var(--bg-button);
  border: 1px solid var(--border);
  color: var(--text-secondary);
}
.flash-yes:hover { background: var(--bg-button-hover); color: var(--text-primary); }
</style>
