# Internationalization & Keyboard Shortcuts

<details>
<summary>Relevant source files</summary>

The following files were used as context for generating this wiki page:

- [frontend/src/components/ShortcutsModal.svelte](frontend/src/components/ShortcutsModal.svelte)
- [frontend/src/i18n/en.js](frontend/src/i18n/en.js)
- [frontend/src/i18n/fr.js](frontend/src/i18n/fr.js)
- [frontend/src/utils/focusTrap.js](frontend/src/utils/focusTrap.js)
- [frontend/src/utils/shortcuts.js](frontend/src/utils/shortcuts.js)

</details>



## Purpose and Scope
This page documents the localization infrastructure, global keyboard shortcut definitions, interactive shortcut modal, and accessibility focus-trapping utilities implemented in GlideFTP's Svelte frontend. It covers the English and French dictionary files (`i18n/en.js`, `i18n/fr.js`), the structured shortcut definitions (`utils/shortcuts.js`), the rendered dialog (`ShortcutsModal.svelte`), and the accessibility helper (`focusTrap.js`).

---

## 1. Localization Dictionaries (i18n)

GlideFTP supports multi-language UI rendering through static JavaScript dictionary files located under `frontend/src/i18n/`. The core locales are English (`frontend/src/i18n/en.js`) and French (`frontend/src/i18n/fr.js`).

Each dictionary exports a flat JavaScript object mapping string keys to translated template strings. Templates support parameter interpolation using bracketed placeholders (e.g., `{name}`, `{host}`, `{n}`, `{error}`).

```
+-------------------------------------------------------+
|                Natural Language Space                 |
|   (User facing strings: English & French UI text)     |
+-------------------------------------------------------+
                           |
                           v
+-------------------------------------------------------+
|                  Code Entity Space                    |
|  - frontend/src/i18n/en.js (Default Dictionary)       |
|  - frontend/src/i18n/fr.js (French Dictionary)        |
|  - $t(key, params) (Translation Lookup Function)      |
+-------------------------------------------------------+
```

*Title: Localization Natural Language to Code Entity Mapping*
```mermaid
graph TD
    subgraph NaturalLanguage["Natural Language Space"]
        EN["English User Interface"]
        FR["French User Interface"]
    end

    subgraph CodeSpace["Code Entity Space"]
        ENFile["frontend/src/i18n/en.js"]
        FRFile["frontend/src/i18n/fr.js"]
        Resolver["$t() Translation Function"]
    end

    EN -->|"Defines strings"| ENFile
    FR -->|"Defines strings"| FRFile
    ENFile -->|"Indexed by key"| Resolver
    FRFile -->|"Indexed by key"| Resolver
```
Sources: `frontend/src/i18n/en.js:1-182` [frontend/src/i18n/en.js:1-182](), `frontend/src/i18n/fr.js:1-166` [frontend/src/i18n/fr.js:1-166]()

---

## 2. Keyboard Shortcut Definitions (`utils/shortcuts.js`)

All keyboard shortcuts and mouse gestures available in GlideFTP are centralized in `frontend/src/utils/shortcuts.js` under the exported constant `SHORTCUT_GROUPS`. This registry populates the interactive help modal (`ShortcutsModal.svelte`).

The array groups shortcuts into functional categories: navigation, file operations, panel management, application-level commands, and mouse interactions.

```javascript
// Example structural extract from frontend/src/utils/shortcuts.js
export const SHORTCUT_GROUPS = [
  {
    title: 'scGroupNavigation',
    items: [
      { keys: [['↑'], ['↓']], label: 'scMove' },
      { keys: [['kEnter']], label: 'scOpen' },
      // ...
    ]
  }
];
```

Each item specifies an array of key combinations (`keys`) and an internationalization key (`label`). Tokens starting with an uppercase letter following a `k` prefix (e.g., `kEnter`, `kSpace`, `kEsc`, `kTab`) are treated as i18n lookup keys and translated dynamically at render time. Literal keys (e.g., `Ctrl`, `F5`, `↑`) are rendered directly.

*Title: Shortcut Definition to UI Rendering Pipeline*
```mermaid
graph TD
    subgraph DefinitionSpace["Shortcut Definition Space"]
        Registry["frontend/src/utils/shortcuts.js:SHORTCUT_GROUPS"]
    end

    subgraph UISpace["UI Rendering Space"]
        Modal["frontend/src/components/ShortcutsModal.svelte"]
        KeyLabel["keyLabel() Token Parser"]
        Trap["frontend/src/utils/focusTrap.js:trapFocus"]
    end

    Registry -->|"Provides groups and keys"| Modal
    Modal -->|"Evaluates k* tokens"| KeyLabel
    Modal -->|"Enforces modal accessibility"| Trap
```
Sources: `frontend/src/utils/shortcuts.js:1-60` [frontend/src/utils/shortcuts.js:1-60](), `frontend/src/components/ShortcutsModal.svelte:1-45` [frontend/src/components/ShortcutsModal.svelte:1-45]()

---

## 3. Keyboard Shortcuts Modal (`ShortcutsModal.svelte`)

The `ShortcutsModal.svelte` component renders the shortcut reference dialog triggered by pressing `F1` or clicking the keyboard icon.

### Key Implementation Details
- **Spring Animations**: Uses `jellyZoom` from `frontend/src/utils/motion.js` gated by the `$animationsOn` store state [frontend/src/components/ShortcutsModal.svelte:2-16]().
- **Accessibility & Focus Trapping**: Integrates `use:trapFocus` and sets `role="dialog"` with `aria-label` bound to the localized title [frontend/src/components/ShortcutsModal.svelte:16]().
- **Token Resolution**: The helper function `keyLabel(k, tr)` checks whether a key token starts with `k` followed by an uppercase letter, delegating to the `$t()` translation store if true [frontend/src/components/ShortcutsModal.svelte:12]().

Sources: `frontend/src/components/ShortcutsModal.svelte:1-143` [frontend/src/components/ShortcutsModal.svelte:1-143]()

---

## 4. Accessibility & Focus Trapping Utilities (`focusTrap.js`)

To ensure keyboard accessibility and modal dialog compliance (conforming to WCAG guidelines), GlideFTP provides a focus-trap utility in `frontend/src/utils/focusTrap.js`.

### Mechanism
The `trapFocus(node)` Svelte action scans the target DOM node for focusable elements matching the CSS selector:
```javascript
const FOCUSABLE = 'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';
```

It intercepts `keydown` events. Specifically, it watches for `Tab` and `ISO_Left_Tab` (vital for WebKitGTK / Linux platforms where Shift+Tab may register under alternate identifiers) [frontend/src/utils/focusTrap.js:5-6](). 

When `Shift+Tab` is pressed while focused on the first element, focus wraps around to the last focusable element. Conversely, pressing `Tab` on the last element wraps focus back to the first element.

```
+-------------------------------------------------------+
|                 DOM Element Container                 |
|                   (e.g., Dialog Modal)                |
+-------------------------------------------------------+
                           |
                           v  trapFocus(node)
+-------------------------------------------------------+
|                Event Listeners Added                  |
|          - Listens for 'Tab' / 'ISO_Left_Tab'         |
+-------------------------------------------------------+
                           |
        +------------------+------------------+
        | Tab (Forward)                       | Shift+Tab (Backward)
        v                                     v
+-----------------------+             +-----------------------+
| If on Last Element    |             | If on First Element   |
| -> Focus First Element|             | -> Focus Last Element |
+-----------------------+             +-----------------------+
```

*Title: Focus Trap Event Flow*
```mermaid
sequenceDiagram
    participant User as User Keyboard
    participant Trap as frontend/src/utils/focusTrap.js
    participant DOM as Modal DOM Node

    User->>Trap: Press Tab / Shift+Tab (or ISO_Left_Tab)
    Trap->>DOM: Query all FOCUSABLE elements
    alt Shift + Tab on First Element
        Trap->>DOM: e.preventDefault() & last.focus()
    else Tab on Last Element
        Trap->>DOM: e.preventDefault() & first.focus()
    end
```
Sources: `frontend/src/utils/focusTrap.js:1-26` [frontend/src/utils/focusTrap.js:1-26]()

---
