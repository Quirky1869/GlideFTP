# Settings, Themes, Motion & Audio

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [frontend/src/components/ColorPicker.svelte](frontend/src/components/ColorPicker.svelte)
- [frontend/src/components/ConnectionBar.svelte](frontend/src/components/ConnectionBar.svelte)
- [frontend/src/components/SettingsPanel.svelte](frontend/src/components/SettingsPanel.svelte)
- [frontend/src/components/SoundTrimmer.svelte](frontend/src/components/SoundTrimmer.svelte)
- [frontend/src/components/ThemeSelect.svelte](frontend/src/components/ThemeSelect.svelte)
- [frontend/src/stores/queueDone.js](frontend/src/stores/queueDone.js)
- [frontend/src/stores/settings.js](frontend/src/stores/settings.js)
- [frontend/src/style.css](frontend/src/style.css)
- [frontend/src/utils/motion.js](frontend/src/utils/motion.js)
- [frontend/src/utils/sound.js](frontend/src/utils/sound.js)
- [frontend/src/utils/sounds.generated.js](frontend/src/utils/sounds.generated.js)
- [internal/settings/settings.go](internal/settings/settings.go)
- [scripts/generate_notification_sounds.py](scripts/generate_notification_sounds.py)
- [v1.8.2.md](v1.8.2.md)

</details>



This technical document covers the architecture and implementation details of GlideFTP's settings persistence layer, CSS-driven theme system, Jelly spring physics animation engine, and base64-encoded notification audio subsystem with waveform trimming.

---

## 1. Settings Persistence & Instant-Save Form

The settings infrastructure spans a Go backend configuration manager (`internal/settings/settings.go`) and a reactive Svelte frontend form (`frontend/src/components/SettingsPanel.svelte`). 

The Go backend defines the schema in `Settings` and manages reading/writing JSON files to the OS user configuration directory (`os.UserConfigDir()`) via `Load()` and `Save()` functions [internal/settings/settings.go:11-88](). Defaults are initialized through `Default()` [internal/settings/settings.go:90-127]().

The frontend provides an instant-save mechanism (`SettingsPanel.svelte`) utilizing debouncing (`SAVE_DELAY_MS = 300`) to persist changes automatically on field blur or switch toggle without requiring an explicit save button [frontend/src/components/SettingsPanel.svelte:52-85](). Text inputs and typing states are tracked to prevent saving mid-edit [frontend/src/components/SettingsPanel.svelte:64-67]().

```mermaid
graph TD
    subgraph "Frontend Code Space"
        SP["SettingsPanel.svelte"] -->|Form Change / Blur| Sched["schedulePass() (300ms debounce)"]
        Sched -->|JSON Snapshot| StStore["stores/settings.js saveSettings()"]
    end
    subgraph "Wails Bridge"
        StStore -->|IPC Call| WailsGo["App.SaveSettings()"]
    end
    subgraph "Backend Code Space"
        WailsGo -->|Write JSON| GoSet["internal/settings/settings.go"]
        GoSet -->|Persist| OS["OS UserConfigDir()/GlideFTP/settings.json"]
    end

    style SP fill:#f9f9f9,stroke:#333,stroke-width:2px
    style GoSet fill:#f9f9f9,stroke:#333,stroke-width:2px
```
*Figure 1: Settings Save Data Flow bridging Svelte UI components to the Go backend JSON store.*

Sources: `frontend/src/components/SettingsPanel.svelte:1-86`, `internal/settings/settings.go:11-135`, `frontend/src/stores/settings.js:21-45`

---

## 2. Themes & CSS Variable Architecture

GlideFTP supports four built-in themes: Dark, Light, Night Glass (`glass`), and Day Glass (`glass-light`) [v1.8.2.md:17-18](). The active theme is controlled via `data-theme` attributes on the root HTML element [frontend/src/style.css:4-169]().

### CSS Variables & Glassmorphism
The `style.css` stylesheet defines CSS custom properties for surfaces (`--bg-primary`, `--bg-secondary`, `--bg-input`, `--bg-hover`), typography (`--text-primary`, `--text-secondary`, `--text-muted`), borders, and status colors [frontend/src/style.css:4-169](). Glass themes apply translucency paired with backdrop filters, creating frosted glass effects over a multi-stop radial accent gradient background [frontend/src/style.css:85-169]().

### Accent Colors and Dynamic Gradients
Dynamic accent configuration is managed in `frontend/src/stores/settings.js`. The `applyAccentColor()` function calculates secondary colors, glow opacities, and angles to inject custom CSS properties (`--accent`, `--accent-2`, `--accent-gradient`, `--accent-bg`) into the document root at runtime [frontend/src/stores/settings.js:70-114]().

### UI Components (`ThemeSelect.svelte` & `ColorPicker.svelte`)
* **`ThemeSelect.svelte`**: Renders a compact menu with live color swatches and descriptive text. It opens via an unrolling transition (`unroll`) and handles keyboard navigation (`ArrowDown`, `ArrowUp`, `Escape`) [frontend/src/components/ThemeSelect.svelte:15-121]().
* **`ColorPicker.svelte`**: Implements a dual-tab interface (`solid` hue wheel and `gradient` dual-color angle mapper), color history persistence in `localStorage`, and color channel inputs [frontend/src/components/ColorPicker.svelte:23-111]().

```mermaid
graph TD
    subgraph "Theme Components Code Space"
        TS["ThemeSelect.svelte"] -->|Pick Theme ID| StJS["stores/settings.js applyTheme()"]
        CP["ColorPicker.svelte"] -->|Color / Gradient Params| StJS2["stores/settings.js applyAccentColor()"]
    end
    subgraph "DOM Stylesheet Space"
        StJS -->|Set attribute| RootDOM["document.documentElement [data-theme]"]
        StJS2 -->|Inject CSS Vars| RootVars["document.documentElement.style.setProperty()"]
        RootDOM --> CSS["style.css Variable Resolution"]
        RootVars --> CSS
    end

    style TS fill:#f9f9f9,stroke:#333,stroke-width:2px
    style CP fill:#f9f9f9,stroke:#333,stroke-width:2px
    style StJS fill:#f9f9f9,stroke:#333,stroke-width:2px
```
*Figure 2: Theme and Accent Color Propagation from Svelte UI pickers to the DOM and CSS variables.*

Sources: `frontend/src/style.css:4-169`, `frontend/src/stores/settings.js:57-114`, `frontend/src/components/ThemeSelect.svelte:15-121`, `frontend/src/components/ColorPicker.svelte:23-111`, `v1.8.2.md:17-18`

---

## 3. Motion Engine & Spring Physics

Interface animations and spring physics are implemented in `frontend/src/utils/motion.js`. The engine respects the global `animations` setting via `html[data-no-anim]` toggles and Svelte transition parameters [frontend/src/utils/motion.js:1-3]().

Key physics functions and Svelte actions include:
* **`jellyEase(t, a)`**: Core easing function modeling spring oscillations. It scales from `0` to `1 + a` over the first 60% of duration, followed by a damped cosine wave back to `1` [frontend/src/utils/motion.js:6-13]().
* **`jellyRise`**: Svelte transition for bottom-anchored panels (e.g., Transfer Queue), expanding height with a subtle bounce [frontend/src/utils/motion.js:15-39]().
* **`jellyZoom`**: Svelte transition for centered popups and modals, scaling from a center coordinate point with independent axis wobbles [frontend/src/utils/motion.js:41-63]().
* **`jellySlide`**: Svelte transition for side panels (e.g., SettingsPanel), translating horizontally across the viewport with a matching drop shadow [frontend/src/utils/motion.js:65-78]().
* **`slidingPill`**: Svelte action for segmented tab groups. Measures active DOM button dimensions and smoothly translates an absolute-positioned highlight pill using DOM mutation and resize observers [frontend/src/utils/motion.js:81-140]().

Sources: `frontend/src/utils/motion.js:1-140`, `frontend/src/stores/settings.js:47-55`

---

## 4. Notification Audio, Data-URI Caching & Trimming

GlideFTP embeds notification sounds as base64 data URIs within `frontend/src/utils/sounds.generated.js` (generated by `scripts/generate_notification_sounds.py`) [frontend/src/utils/sound.js:1-9](). 

### WebKitGTK & GStreamer Constraints
WebKitGTK's `<audio>` element rejects custom URI schemes such as Wails' internal `wails://` protocol unless standard schemes (`data:`, `file:`, `http:`) are used [frontend/src/utils/sound.js:1-8](). Embedding audio data directly as `data:` URIs bypasses this scheme validation entirely [frontend/src/utils/sound.js:1-8]().

### Sound Playback (`sound.js`)
* **`audioCache`**: Caches a single `Audio` instance per sound ID in memory to prevent premature garbage collection by the WebKit JS engine [frontend/src/utils/sound.js:56-69]().
* **`playNotificationSound(id, volumePct, segment)`**: Resolves sound data URIs, applies system/app volume scaling (capped at `1.0`), enforces a maximum sound duration (`MAX_SOUND_SECONDS = 5`), and triggers automated fade-outs (`FADE_MS = 400`) [frontend/src/utils/sound.js:13-21, 148-162]().
* **`probeSound(url)`**: Validates data URIs asynchronously using `loadedmetadata` events [frontend/src/utils/sound.js:95-111]().

### Sound Trimming (`SoundTrimmer.svelte`)
`SoundTrimmer.svelte` permits custom sound clipping [frontend/src/components/SoundTrimmer.svelte:4-7](). It uses an `OfflineAudioContext` to decode audio data payloads at low sample rates (8 kHz) to generate normalized visualization peak arrays (`PEAKS_PER_SEC = 400`) without high memory overhead [frontend/src/components/SoundTrimmer.svelte:11-17, 106-135]().

Sources: `frontend/src/utils/sound.js:1-162`, `frontend/src/components/SoundTrimmer.svelte:1-171`, `frontend/src/utils/sounds.generated.js:1-1`

---
