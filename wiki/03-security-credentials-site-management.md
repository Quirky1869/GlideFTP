# Security, Credentials & Site Management

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [README.md](README.md)
- [create-archive.sh](create-archive.sh)
- [frontend/src/components/SiteManager.svelte](frontend/src/components/SiteManager.svelte)

</details>



## Purpose and Scope

GlideFTP implements a robust, defense-in-depth security model designed to safeguard sensitive user credentials, SSH keys, saved server configurations, and master passphrases. The security architecture bridges the Go backend—handling OS keychain bindings, cryptographic operations, and site serialization—with the Svelte frontend, which provides interactive modal interfaces, auto-lock timers, and credential prompting.

This parent page provides a high-level overview of GlideFTP's credential protection model, encryption-at-rest mechanisms, and saved server management. For comprehensive technical details, implementation specifics, and data flows, refer to the following child pages:
- **Vault, Master Password & System Keyring**: [Vault, Master Password & System Keyring](#3.1)
- **Site Manager & Encrypted Exports**: [Site Manager & Encrypted Exports](#3.2)

```mermaid
graph TD
    subgraph "Frontend UI Space"
        SM["SiteManager.svelte"]
        LS["LockScreen.svelte"]
    end
    subgraph "Go Backend Binding Space"
        AS["app_security.go"]
        AF["app_favorites.go"]
    end
    subgraph "Core Internal Packages"
        V["internal/vault"]
        K["internal/keyring"]
        S["internal/sites/sites.go"]
        C["internal/crypto/crypto.go"]
        F["internal/favorites/favorites.go"]
    end
    SM --> AS
    LS --> AS
    AS --> V
    AS --> K
    SM --> S
    SM --> C
    SM --> AF
    AF --> F
```
*Sources: [frontend/src/components/SiteManager.svelte:4-10](), [internal/sites/sites.go:1-20]()*, [internal/crypto/crypto.go:1-15]()*

---

## Credential Protection & Vault Architecture

GlideFTP provides dual modes for protecting stored credentials (passwords and sensitive tokens): **Mode A** (a secure master password protected by Argon2id key derivation and AES-256-GCM encryption) and **Mode B** (built-in obfuscation for lightweight environments). These mechanisms rely on OS-level secret stores via `internal/keyring` and internal vault serialization via `internal/vault`, exposed to the Svelte layer through binding APIs defined in `app_security.go`.

When users leave the application unattended, auto-lock timers trigger the `LockScreen.svelte` overlay, demanding re-authentication before sensitive operations or site connections can proceed.

```mermaid
graph TD
    subgraph "UI Component Space"
        LS_UI["LockScreen.svelte"]
        SM_UI["SiteManager.svelte"]
    end
    subgraph "Backend Bridge Space"
        BIND["app_security.go"]
    end
    subgraph "Backend Crypto & Keyring Space"
        VLT["internal/vault"]
        KR["internal/keyring"]
    end
    LS_UI --> BIND
    SM_UI --> BIND
    BIND --> VLT
    BIND --> KR
```
*Sources: [frontend/src/components/SiteManager.svelte:27-30](), [internal/vault](), [internal/keyring]()*

For deep architectural details on encryption primitives, key derivation functions, auto-lock state machines, and keyring integration, see [Vault, Master Password & System Keyring](#3.1).

---

## Site Management, Favorites & Encrypted Exports

Saved servers, connection parameters, and metadata are managed persistently via `internal/sites/sites.go`. Users can organize their infrastructure using per-site favorites (`internal/favorites/favorites.go`, bound via `app_favorites.go`), reorder entries, duplicate configurations, and execute real-time connection checks directly from the user interface.

To support secure configuration backups and cross-machine portability, GlideFTP implements an encrypted export/import format (`.gfe`) powered by `internal/crypto/crypto.go`. Users can export selected profiles or complete server inventories protected by a custom passphrase.

```mermaid
graph TD
    subgraph "Frontend Interface Space"
        SM_CMP["SiteManager.svelte"]
    end
    subgraph "Backend Bridge Space"
        AF_GO["app_favorites.go"]
    end
    subgraph "Storage and Crypto Space"
        SITES_GO["internal/sites/sites.go"]
        CRYPTO_GO["internal/crypto/crypto.go"]
        FAV_GO["internal/favorites/favorites.go"]
    end
    SM_CMP --> SITES_GO
    SM_CMP --> CRYPTO_GO
    SM_CMP --> AF_GO
    AF_GO --> FAV_GO
```
*Sources: [frontend/src/components/SiteManager.svelte:4-10](), [internal/sites/sites.go:1-25](), [internal/crypto/crypto.go:1-20](), [internal/favorites/favorites.go:1-15]()*, [app_favorites.go:1-13]()*

For full technical specifications on JSON site serialization, `.gfe` encryption structures, connection testing routines, and UI workflows, see [Site Manager & Encrypted Exports](#3.2).

---
