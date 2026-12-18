<script>
  import { jellyZoom } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';
  // v1.8.1 - Settings > Sécurité: turn on / change / turn off the master
  // password. mode: 'enable' | 'change' | 'disable'.
  import { t } from '../i18n/index.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { EnableMasterPassword, ChangeMasterPassword, DisableMasterPassword } from '../../wailsjs/go/main/App.js';

  export let mode = 'enable';
  export let minLength = 8;
  export let onDone = (_mode) => {};
  export let onCancel = () => {};

  let current = '';
  let next = '';
  let confirm = '';
  // One eye per field (inside the input, like the lock screen)
  let showCurrent = false;
  let showNext = false;
  let showConfirm = false;
  let ack = false;
  let busy = false;
  let error = '';
  let touchedNext = false;
  let touchedConfirm = false;

  $: needCurrent = mode !== 'enable';
  $: needNew = mode !== 'disable';
  $: title = $t(mode === 'enable' ? 'masterEnableTitle' : mode === 'change' ? 'masterChangeTitle' : 'masterDisableTitle');
  $: actionLabel = $t(mode === 'enable' ? 'masterEnable' : mode === 'change' ? 'masterChange' : 'masterDisable');

  $: tooShort = needNew && [...next].length < minLength;
  $: mismatch = needNew && confirm !== next;
  $: sameAsOld = mode === 'change' && next !== '' && next === current;
  $: canSubmit = !busy
    && (!needCurrent || current !== '')
    && (!needNew || (!tooShort && !mismatch && !sameAsOld))
    && (mode !== 'enable' || ack);

  function errorText(e) {
    const k = String(e);
    if (k === 'wrong_password') return $t('masterWrong');
    if (k === 'too_short') return $t('masterTooShort').replace('{n}', minLength);
    if (k === 'keyring_unavailable') return $t('masterNoKeyring');
    if (k === 'locked') return $t('appLocked');
    return k || $t('unknownError');
  }

  async function submit() {
    touchedNext = touchedConfirm = true;
    if (!canSubmit) return;
    busy = true;
    error = '';
    try {
      if (mode === 'enable') await EnableMasterPassword(next);
      else if (mode === 'change') await ChangeMasterPassword(current, next);
      else await DisableMasterPassword(current);
      current = next = confirm = '';
      onDone(mode);
    } catch (e) {
      error = errorText(e);
      if (String(e) === 'wrong_password') current = '';
    } finally {
      busy = false;
    }
  }

  // Escape closes this window only, never the Settings panel under it.
  function keydown(e) {
    if (e.key === 'Escape') {
      e.stopPropagation();
      if (!busy) onCancel();
    }
  }

  function focusOnOpen(node) {
    requestAnimationFrame(() => node.focus());
  }

  // Close only on a click that started on the backdrop (a text selection
  // released outside the box must not cancel).
  let downOnBackdrop = false;
</script>

<div
  class="mp-overlay"
  on:mousedown={(e) => downOnBackdrop = e.target === e.currentTarget}
  on:click={(e) => { if (downOnBackdrop && e.target === e.currentTarget && !busy) onCancel(); }}
  on:keydown={keydown}
>
  <form in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }} class="mp-box" use:trapFocus role="dialog" aria-modal="true" aria-labelledby="mp-title" on:submit|preventDefault={submit}>
    <div class="mp-title" id="mp-title">{title}</div>

    {#if mode === 'enable'}
      <div class="mp-warning">{$t('masterWarning')}</div>
    {:else if mode === 'disable'}
      <div class="mp-info">{$t('masterDisableInfo')}</div>
    {/if}

    {#if needCurrent}
      <label class="mp-field">
        <span>{$t('masterCurrent')}</span>
        <div class="pwd-wrap">
          <input
            type={showCurrent ? 'text' : 'password'}
            value={current}
            on:input={(e) => { current = e.target.value; error = ''; }}
            use:focusOnOpen
            autocomplete="current-password"
            spellcheck="false"
            disabled={busy}
          />
          <button type="button" class="eye-btn" tabindex="-1" on:click={() => showCurrent = !showCurrent} title={showCurrent ? $t('hidePassword') : $t('showPassword')} aria-label={showCurrent ? $t('hidePassword') : $t('showPassword')}>{#if showCurrent}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/></svg>{:else}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>{/if}</button>
        </div>
      </label>
    {/if}

    {#if needNew}
      <label class="mp-field">
        <span>{mode === 'enable' ? $t('masterPassword') : $t('masterNew')}</span>
        {#if mode === 'enable'}
          <div class="pwd-wrap" class:bad={touchedNext && tooShort}>
            <input
              type={showNext ? 'text' : 'password'}
              value={next}
              on:input={(e) => { next = e.target.value; error = ''; }}
              on:blur={() => touchedNext = true}
              use:focusOnOpen
              autocomplete="new-password"
              spellcheck="false"
              disabled={busy}
            />
            <button type="button" class="eye-btn" tabindex="-1" on:click={() => showNext = !showNext} title={showNext ? $t('hidePassword') : $t('showPassword')} aria-label={showNext ? $t('hidePassword') : $t('showPassword')}>{#if showNext}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/></svg>{:else}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>{/if}</button>
          </div>
        {:else}
          <div class="pwd-wrap" class:bad={touchedNext && (tooShort || sameAsOld)}>
            <input
              type={showNext ? 'text' : 'password'}
              value={next}
              on:input={(e) => { next = e.target.value; error = ''; }}
              on:blur={() => touchedNext = true}
              autocomplete="new-password"
              spellcheck="false"
              disabled={busy}
            />
            <button type="button" class="eye-btn" tabindex="-1" on:click={() => showNext = !showNext} title={showNext ? $t('hidePassword') : $t('showPassword')} aria-label={showNext ? $t('hidePassword') : $t('showPassword')}>{#if showNext}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/></svg>{:else}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>{/if}</button>
          </div>
        {/if}
        {#if touchedNext && tooShort}
          <span class="mp-err">{$t('masterTooShort').replace('{n}', minLength)}</span>
        {:else if touchedNext && sameAsOld}
          <span class="mp-err">{$t('masterSameAsOld')}</span>
        {/if}
      </label>
      <label class="mp-field">
        <span>{$t('masterConfirm')}</span>
        <div class="pwd-wrap" class:bad={touchedConfirm && mismatch}>
          <input
            type={showConfirm ? 'text' : 'password'}
            value={confirm}
            on:input={(e) => { confirm = e.target.value; error = ''; if (confirm.length >= next.length) touchedConfirm = true; }}
            on:blur={() => touchedConfirm = true}
            autocomplete="new-password"
            spellcheck="false"
            disabled={busy}
          />
          <button type="button" class="eye-btn" tabindex="-1" on:click={() => showConfirm = !showConfirm} title={showConfirm ? $t('hidePassword') : $t('showPassword')} aria-label={showConfirm ? $t('hidePassword') : $t('showPassword')}>{#if showConfirm}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/></svg>{:else}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>{/if}</button>
        </div>
        {#if touchedConfirm && mismatch}
          <span class="mp-err">{$t('masterMismatch')}</span>
        {/if}
      </label>
    {/if}

    {#if mode === 'enable'}
      <!-- button check box: hidden checkboxes don't click on WebKitGTK -->
      <button type="button" class="mp-ack" class:on={ack} aria-pressed={ack} on:click={() => ack = !ack} disabled={busy}>
        <span class="box">{#if ack}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.5"><polyline points="20 6 9 17 4 12"/></svg>{/if}</span>
        {$t('masterAck')}
      </button>
    {/if}

    {#if error}<div class="mp-error">{error}</div>{/if}

    <div class="mp-actions">
      <button type="button" class="mp-cancel" disabled={busy} on:click={onCancel}>{$t('cancel')}</button>
      <button type="submit" class="mp-ok" class:danger={mode === 'disable'} disabled={!canSubmit}>
        {#if busy}<span class="spinner"></span>{$t('masterWorking')}{:else}{actionLabel}{/if}
      </button>
    </div>
  </form>
</div>

<style>
.mp-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 700;
}
.mp-box {
  width: 420px;
  max-width: calc(100vw - 32px);
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 22px 24px;
  border-radius: 10px;
  border: 2px solid transparent;
  background: linear-gradient(var(--bg-secondary), var(--bg-secondary)) padding-box,
              var(--accent-gradient) border-box;
  box-shadow: 0 16px 48px rgba(0,0,0,0.5);
}
.mp-title { font-size: 16px; font-weight: 700; color: var(--text-primary); text-align: center; }
.mp-warning {
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--danger);
  border: 1px solid var(--danger);
  border-radius: 6px;
  padding: 8px 10px;
}
.mp-info { font-size: 12.5px; line-height: 1.45; color: var(--text-secondary); }
.mp-field { display: flex; flex-direction: column; gap: 5px; font-size: 12.5px; color: var(--text-secondary); font-weight: 600; }
.pwd-wrap {
  display: flex;
  align-items: center;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 6px;
}
.pwd-wrap:focus-within { border-color: var(--accent); }
.pwd-wrap.bad { border-color: var(--danger); }
.pwd-wrap input {
  flex: 1;
  min-width: 0;
  background: transparent;
  border: none;
  color: var(--text-primary);
  font-size: 14px;
  padding: 8px 10px;
  outline: none;
  font-weight: 400;
}
.eye-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  align-self: stretch;
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 0 10px;
}
.eye-btn:hover { color: var(--accent); }
.eye-btn svg { width: 16px; height: 16px; }
.mp-err { color: var(--danger); font-weight: 400; font-size: 12px; }
.mp-error { color: var(--danger); font-size: 13px; text-align: center; }

.mp-ack {
  display: flex;
  align-items: center;
  gap: 8px;
  background: none;
  border: none;
  padding: 2px 0;
  color: var(--text-secondary);
  font-size: 12.5px;
  cursor: pointer;
  text-align: left;
  width: fit-content;
}
.mp-ack:hover:not(:disabled) { color: var(--text-primary); }
.mp-ack .box {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
  border: 1.5px solid var(--border);
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-input);
}
.mp-ack.on .box { background: var(--accent-bg) border-box; border-color: transparent; color: white; }
.mp-ack.on { color: var(--text-primary); }
.mp-ack .box svg { width: 11px; height: 11px; }

.mp-actions { display: flex; gap: 8px; justify-content: flex-end; margin-top: 4px; }
.mp-cancel, .mp-ok {
  display: flex;
  align-items: center;
  gap: 8px;
  border-radius: 6px;
  padding: 8px 16px;
  font-size: 13px;
  cursor: pointer;
}
.mp-cancel { background: var(--bg-button); border: 1px solid var(--border); color: var(--text-secondary); }
.mp-cancel:hover:not(:disabled) { background: var(--bg-button-hover); color: var(--text-primary); }
.mp-ok { background: var(--accent-bg) border-box; border: 1px solid transparent; color: white; font-weight: 600; }
.mp-ok:hover:not(:disabled) { background: var(--accent-hover-bg) border-box; }
.mp-ok.danger { background: var(--danger); }
.mp-ok:disabled, .mp-cancel:disabled { opacity: 0.5; cursor: default; }
.spinner {
  width: 12px;
  height: 12px;
  border: 2px solid rgba(255,255,255,0.4);
  border-top-color: white;
  border-radius: 50%;
  animation: mp-spin 0.75s linear infinite;
}
@keyframes mp-spin { to { transform: rotate(360deg); } }
</style>
