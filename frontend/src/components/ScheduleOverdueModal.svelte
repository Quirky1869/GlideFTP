<script>
  // Scheduled queue missed while GlideFTP was closed (v1.8.2 #174): asked
  // once at launch. Start now, or later (the schedule goes, the transfers
  // stay paused for the "Resume" bar).
  import { t, locale } from '../i18n/index.js';
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { scheduleOverdue, startScheduledNow, dropSchedule } from '../stores/schedule.js';
  import { formatScheduleTime } from '../utils/scheduleTime.js';

  function focusOnOpen(node) { requestAnimationFrame(() => node.focus()); }
  function onKeydown(e) {
    if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); dropSchedule(); }
  }
</script>

{#if $scheduleOverdue}
  <div class="so-overlay" on:keydown={onKeydown}>
    <div class="so-box" use:trapFocus role="dialog" aria-modal="true"
      in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }}>
      <div class="so-icon" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="13" r="8"/><polyline points="12 9 12 13 14.5 15"/></svg>
      </div>
      <div class="so-title">{$t('schedOverdueTitle')}</div>
      <div class="so-msg">{$t('schedOverdueMsg').replace('{when}', formatScheduleTime($scheduleOverdue, $t, $locale))}</div>
      <div class="so-actions">
        <button class="so-later" on:click={dropSchedule}>{$t('schedOverdueLater')}</button>
        <button class="so-start" use:focusOnOpen on:click={startScheduledNow}>{$t('schedOverdueStart')}</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .so-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.6);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 4600;
  }
  .so-box {
    width: 380px;
    max-width: 92vw;
    padding: 22px 24px 18px;
    border-radius: 12px;
    border: 2px solid transparent;
    background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box,
                var(--accent-gradient) border-box;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    text-align: center;
  }
  .so-icon svg { width: 34px; height: 34px; color: var(--accent); }
  .so-title { font-size: 16px; font-weight: 700; color: var(--text-primary); }
  .so-msg { font-size: 13px; color: var(--text-secondary); white-space: pre-line; line-height: 1.45; }
  .so-actions { display: flex; gap: 8px; margin-top: 6px; }
  .so-later, .so-start { border-radius: 6px; padding: 8px 16px; font-size: 13px; cursor: pointer; }
  .so-later { background: var(--bg-button); border: 1px solid var(--border); color: var(--text-secondary); }
  .so-later:hover { background: var(--bg-button-hover); color: var(--text-primary); }
  .so-start { background: var(--accent-bg) border-box; border: 1px solid transparent; color: white; font-weight: 600; }
  .so-start:hover { background: var(--accent-hover-bg) border-box; }
</style>
