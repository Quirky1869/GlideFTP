# Connection Management & Protocols

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [internal/connection/cmdlog.go](internal/connection/cmdlog.go)
- [internal/connection/cmdlog_test.go](internal/connection/cmdlog_test.go)
- [internal/connection/ftp.go](internal/connection/ftp.go)
- [internal/connection/manager.go](internal/connection/manager.go)
- [internal/connection/ppk.go](internal/connection/ppk.go)
- [internal/connection/sftp.go](internal/connection/sftp.go)
- [internal/connection/types.go](internal/connection/types.go)

</details>



This page covers the core connection and communication subsystem of GlideFTP, located under `internal/connection/`. It details multi-tab remote connection management (`Manager`), protocol-specific client thread isolation (`FTPClient`), secure shell file transfer handling (`SFTPClient`), PuTTY private key (`.ppk`) parsing, and the real-time wire-level Command Log journal.

---

## 1. Connection Manager & Multi-Tab Sessions

The `Manager` struct in `internal/connection/manager.go:29-35` coordinates multiple concurrent remote server connections. It maintains a slice of active connection entries (`connEntry`, `internal/connection/manager.go:21-27`), tracks the active session via `activeID`, and ensures thread-safe switching, connection replacement, and background keepalive monitoring.

Each session entry links a unique UUID identifier to a `Client` interface (`internal/connection/types.go:59-75`), configuration (`Config`), and current working directory (`cwd`).

```mermaid
graph TD
    subgraph "Go Entity Space"
        M["Manager (internal/connection/manager.go)"] -->|"conns []*connEntry"| CE["connEntry (internal/connection/manager.go)"]
        CE -->|"client"| CLI["Client Interface (internal/connection/types.go)"]
        CLI -->|"FTP"| FTP["FTPClient (internal/connection/ftp.go)"]
        CLI -->|"SFTP"| SFTP["SFTPClient (internal/connection/sftp.go)"]
        M -->|"startKeepalive"| KA["Ticker (60s) Loop"]
        KA -->|"Keepalive()"| CLI
    end
```
*Figure 1: `Manager` and connection entry architecture.*

### Key Operations & Functions
* **`NewManager()`**: Initializes an empty connection manager [internal/connection/manager.go:37-39]().
* **`Connect()`**: Replaces the currently active connection with a newly established one while leaving other background connections open [internal/connection/manager.go:79-114]().
* **`ConnectNew()`**: Establishes a new connection alongside existing ones, automatically switching the active tab to the new session [internal/connection/manager.go:118-142]().
* **`SwitchTo(id)`**: Switches the active session context without re-establishing network connections [internal/connection/manager.go:283-293]().
* **Keepalive Loop**: Runs a background goroutine via `startKeepalive` [internal/connection/manager.go:186-230]() that pings the remote server every 60 seconds. If `Client.Keepalive()` fails, the session is pruned and the `onLost` callback is triggered [internal/connection/manager.go:210-226]().

Sources: `internal/connection/manager.go:1-294`, `internal/connection/types.go:59-75`

---

## 2. FTP Protocol Client & Thread Isolation

The `FTPClient` struct (`internal/connection/ftp.go:20-25`) implements the `Client` interface for FTP and FTPS protocols using `github.com/jlaffaye/ftp`. It guarantees thread safety via `sync.Mutex` (`c.mu`) protecting the underlying control connection (`c.conn`).

```mermaid
graph TD
    subgraph "FTPClient Execution Flow"
        OP["Client Operation ListDir/Delete"] --> MUTEX["c.mu sync.Mutex"]
        MUTEX --> EXEC["Run on c.conn"]
        EXEC -->|Error Check| CONN_LOST{"isConnLost()?"}
        CONN_LOST -->|Yes| RECONN["reconnectLocked()"]
        RECONN --> RETRY["Retry Operation on New c.conn"]
        CONN_LOST -->|No| DONE["Return Result"]
    end
```
*Figure 2: `FTPClient` control loop and automatic reconnection mechanism.*

### Thread Isolation and Robustness Features
* **Dedicated Control Connection**: The primary connection receives an inactivity deadline via `idleTimeoutConn` (`internal/connection/ftp.go:113-126`), preventing stalled commands from blocking `c.mu` indefinitely [internal/connection/ftp.go:51-55]().
* **Automatic Reconnection (`control`)**: When an operation fails due to network termination or server timeout (`isConnLost`, `internal/connection/ftp.go:147-171`), `control()` automatically executes `reconnectLocked()` and retries the command once [internal/connection/ftp.go:194-211]().
* **Non-Blocking Watchdog Bypass**: `FTPClient.BoundedIO()` returns `true`, informing the manager that operations are bounded by connection deadlines [internal/connection/ftp.go:130]().

Sources: `internal/connection/ftp.go:1-215`

---

## 3. SFTP Protocol Client & Authentication

The `SFTPClient` struct (`internal/connection/sftp.go:18-23`) manages Secure Shell (SSH) and SFTP sessions using `golang.org/x/crypto/ssh` and `github.com/pkg/sftp`.

### Authentication and Connection Flow
* **Authentication Methods**: `buildAuthMethods()` (`internal/connection/sftp.go:105-152`) constructs SSH auth strategies depending on `AuthType`:
  * `AuthSSHKey`: Loads PEM or PuTTY `.ppk` private keys with optional passphrases [internal/connection/sftp.go:109-129](). Also probes the local SSH agent via `SSH_AUTH_SOCK` [internal/connection/sftp.go:131-136]().
  * `AuthInteractive`: Handles keyboard-interactive prompts [internal/connection/sftp.go:138-146]().
  * `AuthPassword`: Falls back to standard password authentication [internal/connection/sftp.go:148]().
* **Host Key Verification**: Logs host key fingerprints via `gossh.ClientConfig.HostKeyCallback` [internal/connection/sftp.go:75-78]().
* **Keepalive**: Sends OpenSSH keepalive packets (`keepalive@openssh.com`) using `c.ssh.SendRequest` [internal/connection/sftp.go:156-162]().

Sources: `internal/connection/sftp.go:1-253`

---

## 4. PuTTY Private Key (`.ppk`) Parsing

GlideFTP includes a native parser for PuTTY `.ppk` private key files in `internal/connection/ppk.go`, eliminating external binary dependencies for legacy key formats.

```mermaid
graph TD
    subgraph "PPK Parsing Pipeline"
        DATA["Raw .ppk File Bytes"] --> CHECK["isPPKFile()"]
        CHECK -->|Valid Header| DECODE["decodePPK()"]
        DECODE --> V_CHECK{Check Encryption}
        V_CHECK -->|"encryption == none"| TYPE_CHECK{Check Key Type}
        TYPE_CHECK -->|"ssh-rsa"| RSA["buildRSASigner()"]
        TYPE_CHECK -->|"ssh-ed25519"| ED["buildEd25519Signer()"]
        RSA --> SIGNER["gossh.Signer"]
        ED --> SIGNER
    end
```
*Figure 3: PuTTY key decoding and SSH signer construction.*

### Parsing Implementation Details
* **Format Detection**: `isPPKFile()` verifies the `"PuTTY-User-Key-File-"` header prefix [internal/connection/ppk.go:16-23]().
* **Blob Decoding**: `decodePPK()` parses key metadata fields (`Encryption`, `Public-Lines`, `Private-Lines`) and decodes Base64 blocks into binary blobs [internal/connection/ppk.go:62-146]().
* **SSH Wire Reader**: `sshWire` decodes big-endian length-prefixed fields (`mpint`, strings, byte arrays) to reconstruct standard `rsa.PrivateKey` and `ed25519.PrivateKey` structures [internal/connection/ppk.go:149-236]().

Sources: `internal/connection/ppk.go:1-244`

---

## 5. Command Log Journal

The Command Log subsystem (`internal/connection/cmdlog.go`) records wire traffic exchanged with remote servers, exposing it in real-time to the frontend "Journal" tab.

### Core Log Components
* **`LogLine` Struct**: Represents a single logged event with sequence numbering, Unix millisecond timestamps, connection ID, host tag, and `Kind` (`cmd`, `reply`, `error`, `info`) [internal/connection/cmdlog.go:19-31]().
* **`ftpWire` Interceptor**: Implements `io.Writer` via `DialWithDebugOutput` to capture raw FTP control byte streams [internal/connection/cmdlog.go:201-207](). It parses multi-line replies (`NNN-` to `NNN`), identifies data listing phases, and automatically masks sensitive credentials (`PASS`, `ACCT`) via `maskFTPCommand` [internal/connection/cmdlog.go:225-262]().
* **`sessionLog` & Batch Flushing**: Buffers lines per session. `quietCopy()` allows search workers and batch operations to keep lines in memory and discard them on success, publishing them only if an operation fails [internal/connection/cmdlog.go:79-102](). Bursts are throttled and flushed in batches using a 200ms timer (`logFlushDelay`) [internal/connection/cmdlog.go:41-77]().

Sources: `internal/connection/cmdlog.go:1-297`, `internal/connection/cmdlog_test.go:1-94`

---
