<script>
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  import { t } from '../i18n/index.js';
  import { notification, closeNotify } from '../stores/notify.js';
  import { trapFocus } from '../utils/focusTrap.js';

  function runAction() {
    const action = $notification?.action;
    closeNotify();
    action?.run();
  }
</script>

{#if $notification}
  <div class="notify-overlay" on:click|self={closeNotify}>
    <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }} class="notify-box" class:is-error={$notification.type === 'error'} use:trapFocus>
      <div class="notify-message">{$notification.message}</div>
      <div class="notify-actions">
        {#if $notification.action}
          <button class="notify-action" on:click={runAction}>{$notification.action.label}</button>
        {/if}
        <button class="notify-close" on:click={closeNotify} autofocus>{$t('close')}</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .notify-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.65);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 5000;
  }

  .notify-box {
    background: var(--bg-secondary);
    border: 2px solid var(--accent);
    border-radius: 12px;
    padding: 28px 26px 22px;
    width: 380px;
    max-width: 90vw;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
    text-align: center;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5), 0 0 0 4px var(--accent-subtle);
  }

  .notify-message {
    font-size: 19px;
    font-weight: 700;
    color: var(--text-primary);
    line-height: 1.4;
    white-space: pre-line;
    word-break: break-word;
  }
  .notify-box.is-error .notify-message { color: var(--danger); }

  .notify-close {
    background: var(--accent-bg);
    border: none;
    border-radius: 6px;
    color: white;
    padding: 8px 26px;
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
  }
  .notify-close:hover { background: var(--accent-hover-bg); }

  .notify-actions {
    display: flex;
    gap: 10px;
    justify-content: center;
  }

  .notify-action {
    background: var(--bg-button);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    padding: 8px 20px;
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
  }
  .notify-action:hover { background: var(--bg-button-hover); }

  /* ── Accent gradient mode ── */
  :global(html[data-accent-gradient]) .notify-box {
    border-color: transparent;
  background: linear-gradient(var(--bg-secondary), var(--bg-secondary)) padding-box, var(--accent-gradient) border-box;
    box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5), -3px 0 0 4px var(--accent-subtle), 3px 0 0 4px var(--accent-subtle-2);
  }
</style>
