# Architecture & Wails Bridge

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [CLAUDE.md](CLAUDE.md)
- [app.go](app.go)
- [frontend/wailsjs/go/main/App.d.ts](frontend/wailsjs/go/main/App.d.ts)
- [frontend/wailsjs/go/main/App.js](frontend/wailsjs/go/main/App.js)
- [frontend/wailsjs/go/models.ts](frontend/wailsjs/go/models.ts)

</details>



This page details the architectural design of GlideFTP, focusing on how the Go backend (`App` struct and modularized `app_*.go` source files) exposes functionality to the Svelte frontend. It covers Wails v2 auto-generated bridge bindings (`App.js`, `App.d.ts`, `models.ts`) and bidirectional runtime event channels.

---

## 1. The Go `App` Struct and Modular Backend Layout

The core backend orchestrator is the `App` struct defined in `app.go`. Rather than keeping all application logic in a single file, GlideFTP partitions backend handlers across multiple files prefixed with `app_*.go` (e.g., `app_security.go`, `app_preview.go`, `app_dirsize.go`). 

The `App` struct manages application-level states such as active connection managers, transfer queues, site repositories, vaults, and background job contexts:

```go
type App struct {
	ctx         context.Context
	connMgr     *connection.Manager
	queue       *transfer.Queue
	siteMgr     s.Manager // and others...
}
```
*Defined in `app.go` [app.go:29-68]().*

When the Wails application starts via `startup(ctx)` [app.go:84-120](), the backend initializes worker queues, sets up speed limits, hooks up event emitters, and binds connection loss listeners [app.go:86-106](). Application shutdown cleanly flushes states and terminates background routines via `shutdown(ctx)` [app.go:132-140]().

Sources: `app.go` [app.go:1-140]()

---

## 2. Wails v2 Auto-Generated Bindings & Type Bridge

Wails v2 inspects public methods on the `App` struct during build time to generate JavaScript and TypeScript bridge code. This removes the need for manual IPC wrappers, allowing the Svelte frontend to invoke Go functions as native promises.

### Binding Artifacts
- **`App.js`**: Exposes proxy functions wrapping `window['go']['main']['App'][methodName]()` [frontend/wailsjs/go/main/App.js:1-15]().
- **`App.d.ts`**: Provides strict TypeScript signatures for all exported Go methods, referencing shared models [frontend/wailsjs/go/main/App.d.ts:1-25]().
- **`models.ts`**: Replicates Go structs (`connection.Config`, `fs.FileEntry`, `sites.Site`, etc.) into TypeScript classes with static deserialization helpers (`createFrom`) [frontend/wailsjs/go/models.ts:1-95]().

```
┌─────────────────────────┐         Wails v2 Binding Gen         ┌──────────────────────────┐
| Go Backend Methods      | ───────────────────────────────────> | frontend/wailsjs/go/     |
| (App struct in app.go)  |                                      |   ├── App.js             |
└─────────────────────────┘                                      |   ├── App.d.ts           |
             │                                                   |   └── models.ts          |
             │ runtime.EventsEmit(...)                           └──────────────────────────┘
             ▼                                                                │
┌─────────────────────────┐                                                   │ imported by Svelte
| Wails Event Dispatcher  | ──────────────────────────────────────────────────┘ components
└─────────────────────────┘
```
*Figure 1: Go-to-Frontend Binding and Event Architecture*

Sources: `frontend/wailsjs/go/main/App.js` [frontend/wailsjs/go/main/App.js:1-419](), `frontend/wailsjs/go/main/App.d.ts` [frontend/wailsjs/go/main/App.d.ts:1-217](), `frontend/wailsjs/go/models.ts` [frontend/wailsjs/go/models.ts:1-245]()

---

## 3. Runtime Event Channels and Asynchronous Push Flow

While standard RPC requests flow from Svelte to Go via `App.js`, asynchronous state changes flow from Go to Svelte via Wails runtime event emitters (`runtime.EventsEmit`).

### Key Event Channels
- **`connection:lost`**: Fired when a managed connection drops unexpectedly, carrying connection metadata [app.go:102-106]().
- **`cmdlog:lines`**: Pushes real-time raw protocol log lines to the Journal tab [app.go:107-110]().
- **Transfer Progress**: Dispatched by the transfer queue worker pool to update UI progress bars.

```
┌─────────────────────────────────┐
| Natural Language:               |
| "Go backend notifies frontend   |
|  that a connection dropped"     |
└─────────────────────────────────┘
                 │
                 ▼ maps to
┌─────────────────────────────────┐
| Code Entity Space:              |
| a.connMgr.SetOnConnectionLost(  |
|   func(id, host string) {       |
|     runtime.EventsEmit(ctx,     |
|       "connection:lost",        |
|       map[string]string{...})   |
|   }                             |
)                                 |
└─────────────────────────────────┘
```
*Figure 2: Natural Language to Code Entity Mapping for Event Dispatches*

Sources: `app.go` [app.go:84-110]()

---

## 4. Initialization and Lifecycle Management

The bootstrap sequence coordinates configuration loading, secure keyring detection, and window sizing.

```
┌─────────────────────────────────┐
| Natural Language:               |
| "Application Bootstrap &        |
|  Startup Sequence"              |
└─────────────────────────────────┘
                 │
                 ▼ maps to
┌─────────────────────────────────┐
| Code Entity Space:              |
| NewApp()                        |
|   ├── settings.Load()           |
|   └── keyring.NewManager()      |
| startup(ctx)                    |
|   ├── transfer.NewQueue(...)    |
|   ├── connMgr.SetOnConnLost(...)│
|   └── connection.SetLogSink(...)│
└─────────────────────────────────┘
```
*Figure 3: Initialization Flow Code Entities*

Sources: `app.go` [app.go:70-120]()

---
