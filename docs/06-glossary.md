# Glossary

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [frontend/src/components/ThemeSelect.svelte](frontend/src/components/ThemeSelect.svelte)
- [frontend/src/i18n/en.js](frontend/src/i18n/en.js)
- [frontend/src/style.css](frontend/src/style.css)
- [frontend/src/utils/motion.js](frontend/src/utils/motion.js)
- [issues-to-github.txt](issues-to-github.txt)
- [v1.8.2.md](v1.8.2.md)

</details>



## Purpose and Scope
This page serves as the definitive reference for GlideFTP-specific terminology, domain concepts, architectural jargon, and abbreviations used across the codebase and user interface. It maps high-level user-facing features to their underlying Go backend implementations, Wails bridge bindings, and Svelte frontend components.

---

## 1. Security & Vault Concepts

### Mode A Vault
The high-security credential storage mode leveraging an Argon2id key derivation function combined with AES-256-GCM encryption. It requires a user-defined master password to unlock saved site configurations.
* **Implementation:** `internal/vault` [CLAUDE.md:1-83]()

### Mode B Vault
The fallback credential storage mode utilizing built-in obfuscation when a system keyring is unavailable or the user chooses not to configure a master password.
* **Implementation:** `internal/vault` [CLAUDE.md:1-83]()

### .gfe Export
An encrypted archive format (`.gfe`) used for backing up and migrating saved server configurations and credentials securely between GlideFTP installations.
* **Implementation:** `internal/crypto/crypto.go` [CLAUDE.md:1-83]()

### Lock Screen
The security overlay that prompts the user for their master password when the vault is locked or an auto-lock timer expires.
* **Implementation:** `frontend/src/components/LockScreen.svelte` [v1.8.2.md:1-54]()

---

## 2. Filesystem & Navigation Concepts

### Synchronized Browsing
A navigation feature that mirrors directory changes across both local and remote file panels when enabled, allowing parallel directory traversal.
* **Implementation:** `frontend/src/utils/syncBrowse.js` [CLAUDE.md:1-83]()

### Panel Comparison
A diffing mechanism (inspired by FileZilla) that visually highlights discrepancies in file sizes, modification dates, or presence between the local and remote active directories using color-coded rows.
* **Implementation:** `frontend/src/style.css:27-34` [frontend/src/style.css:27-34]()

### Search Index
The caching mechanism that stores directory structures and search results locally to accelerate subsequent queries across server subtrees.
* **Implementation:** `internal/fs/` [CLAUDE.md:1-83]()

### Opened File Watcher
A background process that tracks files opened locally with external applications via GlideFTP, detecting modifications and prompting the user to upload changes back to the remote server.
* **Implementation:** `app_openfile.go` [issues-to-github.txt:1-138]()

### Hold-to-Delete
A safety interaction pattern requiring the user to hold down a delete action or confirm via a progressive prompt to prevent accidental data destruction.
* **Implementation:** `FileBrowser.svelte` [issues-to-github.txt:71-108]()

---

## 3. UI, Motion & Theming Concepts

### Jelly Animations
Custom spring and bounce easing functions (`jellyEase`, `jellyRise`, `jellyZoom`, `jellySlide`) that give panels, windows, and queues a characteristic physical wobble effect upon opening and closing.
* **Implementation:** `frontend/src/utils/motion.js:1-79` [frontend/src/utils/motion.js:1-79]()

### Sliding Pill
A Svelte action that manages a moving background indicator ("pill") sliding between active buttons in tab groups or settings navigation with smooth spring physics.
* **Implementation:** `frontend/src/utils/motion.js:90-140` [frontend/src/utils/motion.js:90-140]()

### Flashbang Mode
A colloquial term for the warning prompt or visual consideration triggered when switching from a dark theme to a bright light or glass-light theme in settings.
* **Implementation:** `frontend/src/components/ThemeSelect.svelte` [frontend/src/components/ThemeSelect.svelte:1-210]()

---

## 4. Transfer & Network Concepts

### ConnID Pinning
The architectural pattern that binds an active transfer task to a specific connection session ID (`ConnID`), ensuring operations execute over the correct dedicated control/data channel.
* **Implementation:** `internal/transfer/queue.go` [CLAUDE.md:1-83]()

### Command Log / Journal
A real-time protocol trace recorder that logs raw commands sent to remote servers and their corresponding replies, formatting errors in red while scrubbing passwords.
* **Implementation:** `frontend/src/stores/cmdlog.js` [frontend/src/i18n/en.js:120-138]()

### FTPClient Thread Isolation
The concurrency model ensuring FTP commands and data streams run in dedicated, isolated threads per client instance to prevent cross-stream pollution.
* **Implementation:** `internal/connection/client.go` [CLAUDE.md:1-83]()

---

## Architecture-to-Code Mapping Diagrams

### Security and Vault Entity Map
The following diagram links natural language security concepts to their underlying Go backend structures and Svelte presentation components.

```mermaid
graph TD
    subgraph NaturalLanguage["Natural Language Space"]
        A["Mode A Vault"]
        B["Mode B Vault"]
        C["Master Password Lock"]
    end

    subgraph CodeSpace["Code Entity Space"]
        D["internal/vault"] -->|Argon2id+AES| E["vault.Manager"]
        F["internal/keyring"] -->|OS Keyring| E
        G["frontend/src/components/LockScreen.svelte"] -->|Unlocks| E
        H["app_security.go"] -->|Wails Bindings| G
    end

    A --> D
    B --> F
    C --> G
    C --> H

    classDef default fill:#fff,stroke:#333,stroke-width:2px;
```
*Sources: [CLAUDE.md:1-83](), [v1.8.2.md:1-54]() *

### Motion and Theming Entity Map
The following diagram illustrates how interface animation primitives and theme selectors map to frontend utility modules and stylesheet declarations.

```mermaid
graph TD
    subgraph NaturalLanguage["Natural Language Space"]
        A["Jelly Animations"]
        B["Sliding Pill"]
        C["Theme Selection"]
    end

    subgraph CodeSpace["Code Entity Space"]
        D["frontend/src/utils/motion.js"] -->|jellyEase / jellyRise| E["Jelly Transitions"]
        F["frontend/src/utils/motion.js"] -->|slidingPill Action| G["Tabs & Pills"]
        H["frontend/src/components/ThemeSelect.svelte"] -->|Theme Pickers| I["frontend/src/style.css"]
    end

    A --> D
    B --> F
    C --> H
    C --> I

    classDef default fill:#fff,stroke:#333,stroke-width:2px;
```
*Sources: [frontend/src/style.css:1-205](), [frontend/src/utils/motion.js:1-140](), [frontend/src/components/ThemeSelect.svelte:1-210]()*

---

## Summary Table of Key Domain Terms

| Term / Jargon | Domain Category | Core File Pointer | Description |
| :--- | :--- | :--- | :--- |
| **Mode A Vault** | Security | `internal/vault` | Argon2id + AES-256-GCM encrypted storage. |
| **.gfe Export** | Credential Mgmt | `internal/crypto/crypto.go` | Encrypted container for site profiles. |
| **ConnID Pinning** | Transfer / Network | `internal/transfer/queue.go` | Session ID binding for active file transfers. |
| **Synchronized Browsing** | Navigation | `frontend/src/utils/syncBrowse.js` | Mirrored parallel folder navigation. |
| **Panel Comparison** | UI / Diffing | `frontend/src/style.css` | FileZilla-style differential color coding. |
| **Jelly Animations** | UI / Motion | `frontend/src/utils/motion.js` | Spring physics easing for panel transitions. |
| **Sliding Pill** | UI / Motion | `frontend/src/utils/motion.js` | Animated background indicator for tab navigation. |
| **Command Log** | Diagnostics | `frontend/src/stores/cmdlog.js` | Real-time FTP/SFTP protocol traffic journal. |
| **Opened File Watcher**| Filesystem | `app_openfile.go` | Local edit tracking and auto-upload daemon. |

*Sources: [CLAUDE.md:1-83](), [frontend/src/style.css:1-205](), [frontend/src/utils/motion.js:1-140](), [frontend/src/i18n/en.js:120-138]() *
