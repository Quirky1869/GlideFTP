# Vault, Master Password & System Keyring

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [app_security.go](app_security.go)
- [frontend/src/components/LockScreen.svelte](frontend/src/components/LockScreen.svelte)
- [frontend/src/stores/security.js](frontend/src/stores/security.js)
- [internal/keyring/keyring.go](internal/keyring/keyring.go)
- [issues-to-github.txt](issues-to-github.txt)

</details>



This page details GlideFTP's credential protection model implemented under `internal/vault` [app_security.go:7-7]() and `internal/keyring` [internal/keyring/keyring.go:1-44](). It covers Mode A (Argon2id key derivation combined with AES-256-GCM encryption under a master password), Mode B (built-in fallback obfuscation when no master password is set), inactivity auto-lock timers, Wails bindings exposed through `app_security.go` [app_security.go:1-94](), and the frontend `LockScreen.svelte` component [frontend/src/components/LockScreen.svelte:1-169]().

---

## 1. Credential Protection Architecture: Vault & System Keyring

GlideFTP stores sensitive site credentials (such as FTP and SFTP passwords) using a dual-mode protection architecture. Depending on whether a user has configured a master password, the application switches between **Mode A** and **Mode B** for local persistence, optionally interfacing with operating system keyrings (`internal/keyring/keyring.go`) where available [internal/keyring/keyring.go:17-21]().

* **Mode A (Master Password Enabled)**: Credentials are encrypted at rest using AES-256-GCM. The encryption key is derived from the user's master password using **Argon2id** (utilizing 64 MB of memory per derivation attempt) [app_security.go:27-28](). When locked, the derived data key is completely wiped from RAM [app_security.go:14-17](). Active transfers and open connections continue to run because they hold their own instantiated credentials in memory, but no new passwords can be read or decrypted until the master password is re-entered [app_security.go:14-17]().
* **Mode B (Master Password Disabled)**: Credentials rely on built-in obfuscation or the system credential store (via `zalando/go-keyring` under the service name `GlideFTP`) [internal/keyring/keyring.go:6-9](). If the system keyring daemon is reachable (`IsAvailable()`), site passwords are offloaded to the native OS credential vault [internal/keyring/keyring.go:17-21]().

```mermaid
graph TD
    subgraph "Backend Go Space"
      A["App.GetSecurityStatus"] --> B["vault.Manager.Status"]
      C["App.Unlock"] --> D["vault.Manager.Unlock"]
      E["App.Lock"] --> F["vault.Manager.Lock"]
      G["App.ResetMasterPassword"] --> H["vault.Manager.Reset"]
    end

    subgraph "Storage & Protection Space"
      B --> I{{"Mode A / Mode B"}}
      D --> I
      I -->|Mode A| J["Argon2id + AES-256-GCM"]
      I -->|Mode B| K["internal/keyring/keyring.go"]
    end

    Sources: app_security.go:30-94, internal/keyring/keyring.go:17-44
```

Sources: `app_security.go:30-94`, `internal/keyring/keyring.go:17-44`

---

## 2. Security Backend & Wails Bindings (`app_security.go`)

The file `app_security.go` acts as the bridge between the Wails frontend runtime and the internal vault package [app_security.go:1-94](). It manages concurrency via `unlockMu` to ensure that CPU-intensive Argon2id hashing operations do not thrash system memory or overlap [app_security.go:27-28]().

### Core Go Functions

* `GetSecurityStatus()`: Returns a `SecurityStatus` struct indicating whether security is enabled, locked, if the system keyring is available, and the minimum password length requirement (`vault.MinPasswordLen`) [app_security.go:20-38]().
* `Unlock(password string)`: Validates the master password [app_security.go:42-45](). If a wrong password is supplied, a deliberate `1s` sleep is injected (`time.Sleep(time.Second)`) to mitigate brute-force guessing attacks [app_security.go:46-48](). Upon successful unlock, entries written while the master password was disabled are normalized/re-encrypted (`a.vault.Normalize`) [app_security.go:51-54]().
* `Lock()`: Clears the session keys from memory immediately [app_security.go:57-60]().
* `EnableMasterPassword(password string)` / `DisableMasterPassword(current string)` / `ChangeMasterPassword(current, next string)`: Manage lifecycle transitions of the vault [app_security.go:62-86]().
* `ResetMasterPassword()`: Wipes all stored site passwords and disables the master password entirely, functioning as a fallback recovery path [app_security.go:88-94]().

```mermaid
sequenceDiagram
    participant FE as "LockScreen.svelte"
    participant WAILS as "App (app_security.go)"
    participant VLT as "internal/vault"

    FE->>WAILS: Unlock(password)
    activate WAILS
    WAILS->>WAILS: unlockMu.Lock()
    WAILS->>VLT: Unlock(password)
    alt Invalid Password
        VLT-->>WAILS: err == vault.ErrWrongPassword
        WAILS->>WAILS: time.Sleep(1 * time.Second)
        WAILS-->>FE: Return Error
    else Success
        VLT-->>WAILS: nil
        WAILS->>VLT: Normalize(siteIDs)
        WAILS-->>FE: Return nil (Unlocked)
    end
    deactivate WAILS

    Sources: app_security.go:42-55, frontend/src/components/LockScreen.svelte:46-60
```

Sources: `app_security.go:42-55`, `frontend/src/components/LockScreen.svelte:46-60`

---

## 3. Frontend Store & Inactivity Auto-Lock (`security.js`)

The Svelte store at `frontend/src/stores/security.js` manages the reactive state of the lock mechanism and drives inactivity timers [frontend/src/stores/security.js:1-95]().

### State Management and Event Capture

* **`security` Writable Store**: Tracks `loaded`, `enabled`, `locked`, `keyringAvailable`, and `minLength` [frontend/src/stores/security.js:10-16](). At startup, `loaded` is set to `false` so that `LockScreen` blocks rendering of the underlying UI until authentication state is resolved [frontend/src/stores/security.js:8-10]().
* **Inactivity Watcher (`startSecurityWatch`)**: Subscribes to window-level events (`mousedown`, `mouseup`, `click`, `keydown`, `wheel`, `contextmenu`, `touchstart`, `dragstart`) in the **capture phase** (`{ capture: true, passive: false }`) [frontend/src/stores/security.js:76-82](). 
* When the inactivity threshold (calculated via `autoLockMs()` using settings values for minutes/hours) is breached, the incoming user action is intercepted (`e.preventDefault()`, `e.stopImmediatePropagation()`), and `lockApp()` is invoked [frontend/src/stores/security.js:63-70]().
* A background `setInterval` runs every 10 seconds to catch sleeping or idle sessions based on elapsed timestamps (`Date.now() - lastActivity >= ms`) [frontend/src/stores/security.js:53-58,88]().

```mermaid
graph TD
    subgraph "Event Interception (security.js)"
      A["Window Event (click, keydown, etc.)"] --> B["onActivity(e)"]
      B --> C{"delayPassed()?"}
      C -->|Yes| D["e.preventDefault() & stopImmediatePropagation()"]
      D --> E["lockApp()"]
      C -->|No| F["lastActivity = Date.now()"]
    end

    Sources: frontend/src/stores/security.js:63-72
```

Sources: `frontend/src/stores/security.js:63-72`

---

## 4. Lock Screen Interface & Credential Flow (`LockScreen.svelte`)

The component `frontend/src/components/LockScreen.svelte` renders an opaque overlay (`z-index: 9000`) that completely masks the application workspace whenever `security.locked` is true [frontend/src/components/LockScreen.svelte:2-5,147-150]().

### UI Controls and Safeguards

* **Key Guarding (`guardKeys`)**: A global `keydown` event listener in the capture phase traps stray keystrokes directed at elements underneath the lock screen, forcing focus back to the password input field (`inputEl`) [frontend/src/components/LockScreen.svelte:33-44]().
* **Focus Trapping (`use:trapFocus`)**: Ensures keyboard navigation loops strictly within the lock dialog box (`role="dialog"`, `aria-modal="true"`) [frontend/src/components/LockScreen.svelte:11,90]().
* **Password Visibility Toggle**: Allows toggling the input type between `password` and `text` via an eye icon button while maintaining input focus [frontend/src/components/LockScreen.svelte:100-117]().
* **Forgot Master Password Flow**: Provides a reset path (`doReset`) that invokes `ResetMasterPassword()` to clear corrupted or forgotten vaults, accompanied by confirmation dialog steps [frontend/src/components/LockScreen.svelte:69-81,130-141]().

```mermaid
graph TD
    subgraph "LockScreen UI Flow"
      A["User types master password"] --> B["submit()"]
      B --> C{"unlockApp(password)"}
      C -->|Success| D["Clear password string & unlock UI"]
      C -->|Wrong Password| E["Catch 'wrong_password' error"]
      E --> F["Display $t('masterWrong')"]
      F --> G["Focus inputEl & reset busy state"]
    end

    Sources: frontend/src/components/LockScreen.svelte:46-60
```

Sources: `frontend/src/components/LockScreen.svelte:46-60`

---
