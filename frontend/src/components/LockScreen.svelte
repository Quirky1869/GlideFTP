<script>
  // v1.8.1 - shown over everything while the master password is on and
  // GlideFTP is locked (startup, inactivity delay, "Lock now"). Opaque: the
  // app behind (site passwords in an open Site Manager form...) is hidden.
  // Transfers keep running behind it.
  import { onMount, onDestroy } from 'svelte';
  import { t } from '../i18n/index.js';
  import { security, unlockApp, refreshSecurity } from '../stores/security.js';
  import { transfers } from '../stores/transfers.js';
  import { notify } from '../stores/notify.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { ResetMasterPassword } from '../../wailsjs/go/main/App.js';

  let box;
  let password = '';
  let show = false;
  let busy = false;
  let error = '';
  let confirmReset = false;
  let inputEl;

  $: running = $transfers.filter(j => j.status === 'pending' || j.status === 'running').length;
  $: showForm = $security.loaded && $security.locked;

  function focusInput() {
    requestAnimationFrame(() => inputEl?.focus());
  }
  $: if (showForm && !confirmReset && inputEl) focusInput();

  // Nothing behind the lock screen gets the keyboard: a key typed while the
  // focus is still on something underneath (it was there when the lock came)
  // is dropped and the focus comes back here.
  function guardKeys(e) {
    if (box && !box.contains(e.target)) {
      e.preventDefault();
      e.stopImmediatePropagation();
      focusInput();
    }
  }
  onMount(() => {
    window.addEventListener('keydown', guardKeys, true);
    document.activeElement?.blur?.();
  });
  onDestroy(() => window.removeEventListener('keydown', guardKeys, true));

  async function submit() {
    if (busy || !password) return;
    busy = true;
    error = '';
    try {
      await unlockApp(password);
      password = '';
    } catch (e) {
      error = String(e) === 'wrong_password' ? $t('masterWrong') : (e?.toString() || $t('unknownError'));
      password = '';
      focusInput();
    } finally {
      busy = false;
    }
  }

  function keydown(e) {
    // The app's own shortcuts (Escape closing panels, Ctrl+O...) stay off.
    e.stopPropagation();
    if (e.key === 'Enter' && !confirmReset) { e.preventDefault(); submit(); }
    if (e.key === 'Escape' && confirmReset) { e.preventDefault(); confirmReset = false; }
  }

  async function doReset() {
    busy = true;
    try {
      await ResetMasterPassword();
      await refreshSecurity();
      confirmReset = false;
      notify($t('lockResetDone'));
    } catch (e) {
      notify(e?.toString() || $t('unknownError'), 'error');
    } finally {
      busy = false;
    }
  }

  function focusOnOpen(node) {
    requestAnimationFrame(() => node.focus());
  }
</script>

<div class="lock-screen" on:keydown={keydown} on:contextmenu|preventDefault>
  {#if showForm}
    <div class="lock-box" bind:this={box} use:trapFocus role="dialog" aria-modal="true" aria-labelledby="lock-title">
      {#if !confirmReset}
        <div class="lock-icon">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/></svg>
        </div>
        <div class="lock-title" id="lock-title">{$t('lockTitle')}</div>
        <div class="lock-sub">{$t('lockSubtitle')}</div>

        <form class="lock-form" on:submit|preventDefault={submit}>
          <div class="pwd-wrap" class:error={!!error}>
            <input
              bind:this={inputEl}
              type={show ? 'text' : 'password'}
              value={password}
              on:input={(e) => { password = e.target.value; error = ''; }}
              placeholder={$t('masterPassword')}
              autocomplete="current-password"
              spellcheck="false"
              disabled={busy}
            />
            <button type="button" class="eye-btn" tabindex="-1" on:click={() => { show = !show; focusInput(); }} title={show ? $t('hidePassword') : $t('showPassword')} aria-label={show ? $t('hidePassword') : $t('showPassword')}>
              {#if show}
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94"/><path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19"/><line x1="1" y1="1" x2="23" y2="23"/></svg>
              {:else}
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
              {/if}
            </button>
          </div>
          {#if error}<div class="lock-error">{error}</div>{/if}
          <button type="submit" class="unlock-btn" disabled={busy || !password}>
            {#if busy}<span class="spinner"></span>{$t('unlocking')}{:else}{$t('unlockBtn')}{/if}
          </button>
        </form>

        {#if running > 0}
          <div class="lock-transfers">
            {running === 1 ? $t('lockTransfersOne') : $t('lockTransfersMany').replace('{n}', running)}
          </div>
        {/if}

        <button type="button" class="forgot-btn" disabled={busy} on:click={() => { confirmReset = true; error = ''; }}>{$t('lockForgot')}</button>
      {:else}
        <div class="lock-icon warn">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
        </div>
        <div class="lock-title" id="lock-title">{$t('lockResetTitle')}</div>
        <div class="lock-msg">{$t('lockResetMsg')}</div>
        <div class="reset-actions">
          <button type="button" class="cancel-btn" use:focusOnOpen disabled={busy} on:click={() => confirmReset = false}>{$t('cancel')}</button>
          <button type="button" class="danger-btn" disabled={busy} on:click={doReset}>{$t('lockResetConfirm')}</button>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
.lock-screen {
  position: fixed;
  inset: 0;
  z-index: 9000;
  display: flex;
  align-items: center;
  justify-content: center;
  /* opaque: nothing of the app shows through (--bg-opaque: the glass theme's
     --bg-primary is see-through) */
  background:
    radial-gradient(ellipse at 50% 35%, var(--accent-subtle), transparent 60%),
    var(--bg-opaque);
}
.lock-box {
  width: 380px;
  max-width: calc(100vw - 32px);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  text-align: center;
  padding: 30px 30px 22px;
  border-radius: 12px;
  border: 2px solid transparent;
  background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box,
              var(--accent-gradient) border-box;
  box-shadow: 0 16px 48px rgba(0,0,0,0.45), 0 0 28px var(--accent-glow);
}
.lock-icon {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--accent-subtle-bg);
  color: var(--accent);
  margin-bottom: 4px;
}
.lock-icon svg { width: 28px; height: 28px; }
.lock-icon.warn { background: transparent; color: var(--danger); border: 2px solid var(--danger); }
.lock-title { font-size: 18px; font-weight: 700; color: var(--text-primary); }
.lock-sub { font-size: 13px; color: var(--text-secondary); }
.lock-msg { font-size: 13px; color: var(--text-secondary); white-space: pre-line; line-height: 1.5; }

.lock-form { width: 100%; display: flex; flex-direction: column; gap: 10px; margin-top: 8px; }
.pwd-wrap {
  display: flex;
  align-items: center;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-input);
}
.pwd-wrap:focus-within { border-color: var(--accent); }
.pwd-wrap.error { border-color: var(--danger); }
.pwd-wrap input {
  flex: 1;
  min-width: 0;
  background: transparent;
  border: none;
  outline: none;
  color: var(--text-primary);
  font-size: 14px;
  padding: 10px 12px;
}
.eye-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 0 10px;
  height: 100%;
}
.eye-btn:hover { color: var(--accent); }
.eye-btn svg { width: 16px; height: 16px; }
.lock-error { font-size: 13px; color: var(--danger); text-align: left; }

.unlock-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  padding: 10px 14px;
  border: none;
  border-radius: 6px;
  background: var(--accent-bg);
  color: white;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}
.unlock-btn:hover:not(:disabled) { background: var(--accent-hover-bg); }
.unlock-btn:disabled { opacity: 0.55; cursor: default; }
.spinner {
  width: 13px;
  height: 13px;
  border: 2px solid rgba(255,255,255,0.4);
  border-top-color: white;
  border-radius: 50%;
  animation: lock-spin 0.75s linear infinite;
}
@keyframes lock-spin { to { transform: rotate(360deg); } }

.lock-transfers { font-size: 12px; color: var(--success); margin-top: 2px; }

.forgot-btn {
  margin-top: 6px;
  background: none;
  border: none;
  color: var(--text-secondary);
  font-size: 12px;
  cursor: pointer;
  text-decoration: underline;
  padding: 4px;
}
.forgot-btn:hover:not(:disabled) { color: var(--danger); }

.reset-actions { display: flex; flex-direction: column; gap: 8px; width: 100%; margin-top: 8px; }
.cancel-btn, .danger-btn {
  width: 100%;
  border-radius: 6px;
  padding: 9px 14px;
  font-size: 13px;
  cursor: pointer;
}
.cancel-btn {
  background: var(--accent-bg) border-box;
  border: 1px solid transparent;
  color: white;
  font-weight: 600;
}
.cancel-btn:hover:not(:disabled) { background: var(--accent-hover-bg) border-box; }
.danger-btn {
  background: transparent;
  border: 1px solid var(--danger);
  color: var(--danger);
}
.danger-btn:hover:not(:disabled) { background: var(--danger); color: white; }
.cancel-btn:disabled, .danger-btn:disabled { opacity: 0.55; cursor: default; }
</style>
