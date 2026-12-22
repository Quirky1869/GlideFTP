# Site Manager & Encrypted Exports

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [.claude/settings.json](.claude/settings.json)
- [README.md](README.md)
- [app_favorites.go](app_favorites.go)
- [create-archive.sh](create-archive.sh)
- [frontend/src/components/SiteManager.svelte](frontend/src/components/SiteManager.svelte)
- [frontend/src/stores/favorites.js](frontend/src/stores/favorites.js)
- [internal/crypto/crypto.go](internal/crypto/crypto.go)
- [internal/favorites/favorites.go](internal/favorites/favorites.go)
- [internal/sites/sites.go](internal/sites/sites.go)

</details>



## Purpose & Scope
This page details GlideFTP's server persistence layer (`internal/sites/sites.go`), the encrypted `.gfe` export and import architecture (`internal/crypto/crypto.go`), the frontend connection testing and authentication workflows in `SiteManager.svelte`, and the per-panel/per-site favorites management system (`internal/favorites/favorites.go`, `app_favorites.go`, and `frontend/src/stores/favorites.js`).

---

## 1. Saved Server Persistence (`internal/sites/sites.go`)
The `internal/sites` package manages saved server configurations (`Site`) and persists them to the user configuration directory.

### Data Models & Path Resolution
Saved server profiles are structured via the `Site` struct, containing connection parameters such as protocol, host, port, authentication type, and encryption settings [internal/sites/sites.go:30-43](). The persistence layer is governed by the `Manager` struct which holds an in-memory slice of sites [internal/sites/sites.go:45-47](). 

The file path is resolved via `os.UserConfigDir()` to `GlideFTP/sites.json` [internal/sites/sites.go:49-55](). When `NewManager()` is instantiated, it initializes the manager and immediately invokes `load()` to read from disk [internal/sites/sites.go:57-61]().

```
[UserConfigDir] --> ["GlideFTP/sites.json"]
                           |
                     [Manager.load()]
                           |
               [internal/sites/sites.go]
```

### Security Considerations during Persistence
To prevent credential leaks, the internal `save()` method explicitly strips plaintext passwords by setting `s.Password = ""` before serializing the site list to JSON [internal/sites/sites.go:75-94](). Passwords are instead delegated to the OS keyring (see Section 3.1). Files are written with restricted file permissions (`0600`) via `os.WriteFile()` [internal/sites/sites.go:93]().

CRUD operations (`Create`, `Update`, `Delete`, and `Reorder`) automatically trigger `save()` to maintain synchronization between memory and disk [internal/sites/sites.go:108-158](). Specifically, `Reorder()` accepts an ordered list of IDs from the frontend, ensuring that any missing IDs are preserved and appended to prevent accidental data loss [internal/sites/sites.go:134-158]().

Sources: [internal/sites/sites.go:1-167]()

---

## 2. Encrypted `.gfe` Export & Import Format (`internal/crypto/crypto.go`)
GlideFTP supports selective or bulk site exports into an encrypted binary file format with the `.gfe` extension.

### Binary Layout Specification
The `.gfe` file format follows a strict binary layout designed for authenticated encryption:
1. **Magic Header**: 4 bytes containing `"GFEX"` [internal/crypto/crypto.go:14-18]()
2. **Version**: 1 byte specifying the format version (`0x01`) [internal/crypto/crypto.go:19]()
3. **Salt**: 32 bytes of cryptographically secure random data [internal/crypto/crypto.go:20]()
4. **Nonce**: 12 bytes for AES-GCM [internal/crypto/crypto.go:21]()
5. **Ciphertext + Tag**: Variable-length encrypted payload and authentication tag [internal/crypto/crypto.go:15]()

```mermaid
graph TD
    sub:CodeEntity["internal/crypto/crypto.go"]
    sub:Format["GFE Binary Layout"]
    
    Magic["4B magic 'GFEX'"] --> Version["1B formatVersion (0x01)"]
    Version --> Salt["32B cryptographic salt"]
    Salt --> Nonce["12B AES-GCM nonce"]
    Nonce --> Ciphertext["N B ciphertext + GCM tag"]

    style sub:CodeEntity fill:none,stroke:#000,stroke-width:1px
    style sub:Format fill:none,stroke:#000,stroke-width:1px
```
Sources: [internal/crypto/crypto.go:14-28]()

### Key Derivation and Cryptographic Operations
Encryption uses **AES-256-GCM** combined with **Argon2id** key derivation [internal/crypto/crypto.go:30-31](). 
* The `DeriveKey` function (and internal `deriveKey`) executes Argon2id with OWASP-recommended parameters (`argonTime = 3`, `argonMemory = 64 * 1024`, `argonThreads = 4`, `keyLen = 32`) [internal/crypto/crypto.go:24-28, 105-114]().
* `Encrypt()` generates random salt and nonce via `crypto/rand`, derives the key, initializes `cipher.NewGCM`, and seals the payload [internal/crypto/crypto.go:32-61]().
* `Decrypt()` validates the magic header and version byte, parses salt and nonce, derives the key, and opens the GCM ciphertext [internal/crypto/crypto.go:64-98](). If the passphrase is incorrect or data is tampered with, it returns a decryption error [internal/crypto/crypto.go:94-96]().

Sources: [internal/crypto/crypto.go:1-114]()

---

## 3. Site Manager UI, Connection Testing & Auth Flows (`SiteManager.svelte`)
The Svelte component `SiteManager.svelte` acts as the frontend controller for server profiles, testing connections, and handling imports/exports.

### Connection Testing Architecture
Before saving or when explicitly requested, users can verify parameters using `TestConnection` [frontend/src/components/SiteManager.svelte:4, 68-91](). 

```mermaid
graph TD
    sub:UI["SiteManager.svelte"]
    sub:Wails["Wails Bridge App.js"]
    sub:Backend["Go Backend Handler"]

    UserClick["User clicks Test Connection"] --> TestFn["testConnection()"]
    TestFn --> WailsCall["TestConnection(form)"]
    WailsCall --> GoBridge["App.TestConnection()"]
    GoBridge --> Result{Connection OK?}
    Result -- Yes --> StateSuccess["testState = 'success'"]
    Result -- No --> StateError["testState = 'error' & msg"]

    style sub:UI fill:none,stroke:#000,stroke-width:1px
    style sub:Wails fill:none,stroke:#000,stroke-width:1px
    style sub:Backend fill:none,stroke:#000,stroke-width:1px
```
Sources: [frontend/src/components/SiteManager.svelte:4, 68-91]()

The component monitors form reactivity via reactive statements (`$: testKey = ...`) to automatically reset testing status if parameters change [frontend/src/components/SiteManager.svelte:60-66](). `GetKeyringStatus()` queries backend keyring availability upon initialization, rendering warnings if keyring daemons are missing [frontend/src/components/SiteManager.svelte:27-29]().

Sources: [frontend/src/components/SiteManager.svelte:1-94]()

---

## 4. Per-Site Favorites (`internal/favorites/favorites.go`, `app_favorites.go`)
The `internal/favorites` package maintains pinned directories and files for each panel.

### Data Storage & Scoping
Favorites are saved in `~/.config/GlideFTP/favorites.json` [internal/favorites/favorites.go:24-30](). The JSON map groups favorite items by a composite key (`key string`), separating local disk favorites (`"local"`, shared across all servers) from remote server favorites [internal/favorites/favorites.go:1-5, frontend/src/stores/favorites.js:1-6]().

* `Favorite` struct: Contains `Path` (`string`) and `IsDir` (`bool`) [internal/favorites/favorites.go:14-17]().
* `Manager`: Uses a mutex (`sync.Mutex`) to safeguard concurrent reads and writes to `lists map[string][]Favorite` [internal/favorites/favorites.go:19-22, 45-76]().

### Wails Bridge & Frontend Store Synchronization
The Go backend methods `GetFavorites` and `SetFavorites` are exposed to the frontend via `app_favorites.go` [app_favorites.go:7-13](). 

The Svelte store (`frontend/src/stores/favorites.js`) manages state mutations:
* `favKey(side, cfg)`: Generates the unique key string (`local` or protocol/user/host/port combination) [frontend/src/stores/favorites.js:17-21]().
* `favoritesRenamed()` and `favoritesDeleted()`: Automatically update or purge favorite paths when files are manipulated within the application [frontend/src/stores/favorites.js:51-65]().

Sources: [internal/favorites/favorites.go:1-76](), [app_favorites.go:1-13](), [frontend/src/stores/favorites.js:1-65]()

---
