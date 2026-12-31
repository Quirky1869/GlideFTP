<script>
  import { onDestroy, setContext } from 'svelte';
  import { openReleaseNotes } from '../stores/releaseNotes.js';
  import { t, locale } from '../i18n/index.js';
  import SettingRow from './SettingRow.svelte';
  import HintButton from './HintButton.svelte';
  import { settings, saveSettings, gradientAngle, animationsOn, DEFAULT_ACCENT, DEFAULT_ACCENT_2, DEFAULT_GRADIENT_ANGLE, LIGHT_THEMES } from '../stores/settings.js';
  import { BrowseLocalDir, ExportSettings, ImportSettings, GetSearchIndexInfo, ClearSearchIndex, ChooseCustomSound, InstallCustomSound, RemoveCustomSound, GetAppVersion, GetLocalPlaces } from '../../wailsjs/go/main/App.js';
  import SearchIndexModal from './SearchIndexModal.svelte';
  import { formatBytes } from '../stores/transfers.js';
  import ColorPicker from './ColorPicker.svelte';
  import ThemeSelect from './ThemeSelect.svelte';
  import BgEditor from './BgEditor.svelte';
  import { bgPreview, activeBgSite, setSiteBgEffects } from '../stores/background.js';
  import { connectedEffects } from '../utils/background.js';
  import FlashbangConfirm from './FlashbangConfirm.svelte';
  import SoundTrimmer from './SoundTrimmer.svelte';
  import MasterPasswordModal from './MasterPasswordModal.svelte';
  import PlacesList from './PlacesList.svelte';
  import { security, refreshSecurity, lockApp, resetActivity } from '../stores/security.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { jellySlide, jellyZoom, slidingPill } from '../utils/motion.js';
  import { NOTIFICATION_SOUNDS, CUSTOM_SOUND_ID, MAX_SOUND_SECONDS, playNotificationSound, probeSound, setCustomSoundUrl, getCustomSoundUrl, customSegment } from '../utils/sound.js';
  import { notify } from '../stores/notify.js';
  import { checkForUpdateNow, previewUpdateBanner } from '../stores/update.js';
  import { WindowGetSize } from '../../wailsjs/runtime/runtime.js';
  import { DEFAULT_DATE_FORMAT, SYSTEM_DATE_FORMAT, DATE_FORMAT_PRESETS, DATE_FORMAT_TOKENS, normalizeDateFormat, formatDateWith } from '../utils/dateFormat.js';

  export let onClose = () => {};
  export let onSaved = (_settings) => {};

  let form = {};
  // Interface animations (v1.8.2 #168): the opening follows the setting as it
  // was when the panel opened (the class can't change while it is open, it
  // would replay the slide-in); the closing follows the switch as it is now.
  const animAtOpen = $settings?.animations !== false;
  $: anim = (formReady ? form.animations : animAtOpen) !== false;
  let saved = false;
  let formReady = false;
  let showColorPicker = false;

  // Alphabetical order depends on the active language (translated labels sort
  // differently in en vs fr) - sorted reactively rather than baked into
  // NOTIFICATION_SOUNDS's fixed array order.
  $: sortedSounds = [...NOTIFICATION_SOUNDS].sort((a, b) =>
    $t(a.label).localeCompare($t(b.label), $locale)
  );

  $: if ($settings && !formReady) {
    form = { ...$settings, dateFormat: normalizeDateFormat($settings.dateFormat) };
    lastSavedJson = JSON.stringify(form);
    syncDateAdvanced();
    formReady = true;
  }

  // ── Instant save (v1.8.0 #141) ──
  // Every change is saved on its own, no "Save" button: switches, buttons,
  // lists and +/- right away (short debounce to group quick clicks); a text
  // or number field only once the user leaves it (focusout), so a path or a
  // number being typed is never saved half-way (the local panel would jump
  // to each partial "default local directory"). Pending changes are saved
  // when the panel closes. "Settings saved ✓" shows after each save.
  const SAVE_DELAY_MS = 300;
  let lastSavedJson = '';
  let saveTimer = null;
  let savedTimer = null;

  const isTyping = () => {
    const el = document.activeElement;
    return !!el && (el.tagName === 'TEXTAREA' || (el.tagName === 'INPUT' && el.type !== 'checkbox' && el.type !== 'range'));
  };

  $: if (formReady) scheduleSave(form);

  function scheduleSave(f, delay = SAVE_DELAY_MS) {
    if (JSON.stringify(f) === lastSavedJson || isTyping()) return;
    clearTimeout(saveTimer);
    saveTimer = setTimeout(save, delay);
  }

  // A number field emptied or half-typed: wait for a valid value.
  function formValid(f) {
    return Object.keys(DEFAULTS).every(k => typeof DEFAULTS[k] !== 'number' || (f[k] !== '' && Number.isFinite(Number(f[k]))));
  }

  // Backgrounds (v1.8.2 #188): two tabs. Home = the home screen's picture
  // and effects (shown live, even while connected, until the panel
  // closes). Connected = the switch + the panels' opacity, and while
  // connected the effects of the active site's background (each site has
  // its own; the picture is chosen in the Sites window) - or, for a
  // connection without a saved site, form.backgroundConnected.
  const BG_TABS = [
    { id: 'home', label: 'bgTabHome' },
    { id: 'connected', label: 'bgTabConnected' },
  ];
  let bgTab = localStorage.getItem('glideftp_settings_bg_tab') === 'connected' ? 'connected' : 'home';
  $: bgTabIndex = bgTab === 'connected' ? 1 : 0;
  let bgTabMoves = 0;
  function setBgTab(id) {
    if (id !== bgTab) bgTabMoves++;
    bgTab = id;
    try { localStorage.setItem('glideftp_settings_bg_tab', id); } catch {}
  }
  let bgTouched = null; // 'background' | 'backgroundConnected' last edited
  function setBackground(key, b) {
    form = { ...form, [key]: b };
    bgTouched = key;
  }
  $: bgPreview.set(bgTouched === 'background' ? (form.background || {})
    : bgTouched === 'backgroundConnected' && form.background?.image ? { ...form.backgroundConnected, image: form.background.image }
    : null);
  $: connSite = $activeBgSite.site;
  $: connImage = connSite?.bgMode === 'custom' ? connSite.bg?.image : form.background?.image;
  $: connFx = connectedEffects(form, connSite);
  function setConnFx(b) {
    const { image, ...fx } = b;
    if (connSite) { bgTouched = null; setSiteBgEffects(connSite.id, fx); }
    else setBackground('backgroundConnected', { ...fx, image: '' });
  }
  onDestroy(() => bgPreview.set(null));
  // Typed percentages of the card / panel opacity rows
  let editingPct = {};
  function commitPct(key) {
    const v = parseInt(String(editingPct[key] ?? '').replace(/[^\d]/g, ''), 10);
    delete editingPct[key];
    editingPct = editingPct;
    if (!Number.isNaN(v)) form = { ...form, [key]: Math.max(40, Math.min(100, v)) };
  }

  // The small up / down arrows of those percentages
  function stepPct(key, d) {
    delete editingPct[key];
    editingPct = editingPct;
    form = { ...form, [key]: Math.max(40, Math.min(100, Number(form[key]) + d)) };
  }

  onDestroy(() => {
    clearTimeout(savedTimer);
    if (formReady && JSON.stringify(form) !== lastSavedJson) save();
  });

  // ── Date format ──
  // The dropdown lists the presets + "Advanced"; advanced reveals a free text
  // input. dateAdvanced is explicit state (not derived from the value) so
  // typing a custom format that happens to match a preset doesn't hide the input.
  const DATE_ADVANCED = '__advanced';
  let dateAdvanced = false;
  let showDateTip = false;
  let dateTipPos = { x: 0, y: 0, above: true };
  let now = new Date();
  // "?" hints next to some labels: themed tooltip on hover/focus, position:
  // fixed like the date tip so .panel-body's overflow can't clip it.
  let hint = null; // { text, x, y, above }

  function syncDateAdvanced() {
    dateAdvanced = !DATE_FORMAT_PRESETS.includes(form.dateFormat);
  }

  function onDatePresetChange(e) {
    const v = e.target.value;
    if (v === DATE_ADVANCED) {
      dateAdvanced = true;
      // start from the current format so the user edits rather than retypes
      if (form.dateFormat === SYSTEM_DATE_FORMAT) form = { ...form, dateFormat: DEFAULT_DATE_FORMAT };
    } else {
      dateAdvanced = false;
      form = { ...form, dateFormat: v };
    }
  }

  // The tooltip is position:fixed so .panel-body's overflow can't clip it.
  function openDateTip(e) {
    const r = e.currentTarget.getBoundingClientRect();
    const above = r.top > window.innerHeight / 2;
    dateTipPos = { x: r.right, y: above ? r.top - 8 : r.bottom + 8, above };
    now = new Date();
    showDateTip = true;
  }

  // The tip opens beside the "?" (to its right, or its left near the window's
  // right edge), never under the pointer: on Windows the larger cursor hid
  // the start of the text when it opened just below the button. Its top edge
  // is level with the button in the upper half of the window, its bottom
  // edge in the lower half.
  const HINT_GAP = 36;      // clear of the pointer resting on the "?"
  const HINT_MAX_W = 320;   // .hint-tip max-width
  function openHint(e, key, vars = {}) {
    const r = e.currentTarget.getBoundingClientRect();
    const above = r.top > window.innerHeight / 2;
    const left = r.right + HINT_GAP + HINT_MAX_W > window.innerWidth - 8;
    let text = $t(key);
    for (const [k, v] of Object.entries(vars)) text = text.replace(`{${k}}`, v);
    hint = {
      text,
      x: left ? r.left - HINT_GAP : r.right + HINT_GAP,
      y: above ? r.bottom + 6 : r.top - 6,
      above,
      left,
    };
  }
  function closeHint() { hint = null; }

  async function save() {
    clearTimeout(saveTimer);
    saveTimer = null;
    if (!formValid(form)) return;
    const snapshot = { ...form };
    for (const k of Object.keys(DEFAULTS)) {
      if (typeof DEFAULTS[k] === 'number') snapshot[k] = Number(snapshot[k]);
    }
    // Default FTP port typed by hand: out of range or 22 (SFTP) → back to 21.
    const fp = snapshot.defaultPort;
    if (!Number.isInteger(fp) || fp < 1 || fp > 65535 || fp === 22) {
      snapshot.defaultPort = DEFAULTS.defaultPort;
      form = { ...form, defaultPort: DEFAULTS.defaultPort };
    }
    const json = JSON.stringify(snapshot);
    if (json === lastSavedJson) return;
    lastSavedJson = json;
    try {
      await saveSettings(snapshot);
    } catch (e) {
      lastSavedJson = '';
      notify(e?.toString() || $t('unknownError'), 'error');
      return;
    }
    saved = true;
    clearTimeout(savedTimer);
    savedTimer = setTimeout(() => saved = false, 2000);
    onSaved(snapshot);
  }

  // Default local directory: usual locations listed under the field while it
  // has the focus (v1.8.1 #161). Fixed position, the card clips overflow.
  let dirInput;
  let dirPlaces = [];
  let dirPlacesPos = null; // { left, top, width, above }
  let dirHighlighted = -1;

  function placeDirList() {
    if (!dirInput) return;
    const r = dirInput.getBoundingClientRect();
    const above = r.bottom + 350 > window.innerHeight && r.top > 350;
    dirPlacesPos = { left: r.left, top: above ? r.top : r.bottom, width: r.width, above };
  }
  function openDirPlaces() {
    dirHighlighted = -1;
    GetLocalPlaces()
      .then(list => {
        dirPlaces = list || [];
        if (document.activeElement === dirInput && dirPlaces.length) placeDirList();
      })
      .catch(() => {});
    document.addEventListener('scroll', closeDirPlaces, true);
  }
  function closeDirPlaces() {
    dirPlacesPos = null;
    document.removeEventListener('scroll', closeDirPlaces, true);
  }
  function pickDirPlace(p) {
    form = { ...form, defaultLocalDir: p.path };
    closeDirPlaces();
    dirInput?.blur(); // saved when the field is left, like a typed path
  }
  function dirKeydown(e) {
    if (!dirPlacesPos) return;
    if (e.key === 'ArrowDown') { e.preventDefault(); dirHighlighted = Math.min(dirHighlighted + 1, dirPlaces.length - 1); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); dirHighlighted = Math.max(dirHighlighted - 1, -1); }
    else if (e.key === 'Enter' && dirHighlighted >= 0) { e.preventDefault(); pickDirPlace(dirPlaces[dirHighlighted]); }
    else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); closeDirPlaces(); }
  }
  onDestroy(() => document.removeEventListener('scroll', closeDirPlaces, true));

  async function browseDir() {
    const dir = await BrowseLocalDir();
    if (dir) form = { ...form, defaultLocalDir: dir };
  }

  function toggle(key) {
    form = { ...form, [key]: !form[key] };
  }

  function step(key, delta, min, max) {
    const current = Number(form[key]) || 0;
    const next = Math.max(min, Math.min(max, current + delta));
    form = { ...form, [key]: next };
  }

  // Default FTP port: skips 22 (SFTP's port), like the connection screen.
  function stepFtpPort(delta) {
    let next = (Number(form.defaultPort) || 21) + delta;
    if (next === 22) next += delta;
    form = { ...form, defaultPort: Math.max(1, Math.min(65535, next)) };
  }

  // ── Custom notification sound ──
  // Pick → check WebKit can decode it → copy to the config dir → select it and
  // save immediately (like the color picker). Played for MAX_SOUND_SECONDS at most.
  let loadingSound = false;

  function soundErrorText(e) {
    const msg = e?.toString() || '';
    if (msg.includes('too_large')) return $t('customSoundTooLarge');
    if (msg.includes('unsupported_format')) return $t('customSoundUnsupported');
    return $t('customSoundError') + (msg ? '\n' + msg : '');
  }

  async function loadCustomSound() {
    if (loadingSound) return;
    loadingSound = true;
    try {
      const file = await ChooseCustomSound();
      if (!file) return;
      let duration;
      try {
        duration = await probeSound(file.dataUrl);
      } catch {
        notify($t('customSoundUnreadable'), 'error');
        return;
      }
      if (isFinite(duration) && duration > MAX_SOUND_SECONDS) {
        // too long: the trimmer opens first, and the sound is only installed
        // when its section is saved - Cancel leaves everything as it was
        // (the previous custom sound included)
        trimmer = { url: file.dataUrl, isNew: true, path: file.path, name: file.path.split(/[\\/]/).pop() };
        return;
      }
      await installSound(file, null);
    } catch (e) {
      notify(soundErrorText(e), 'error');
    } finally {
      loadingSound = false;
    }
  }

  async function removeCustomSound() {
    try {
      await RemoveCustomSound();
      setCustomSoundUrl('');
      form = {
        ...form,
        customSoundName: '',
        customSoundStart: 0,
        customSoundEnd: 0,
        notificationSound: form.notificationSound === CUSTOM_SOUND_ID ? DEFAULTS.notificationSound : form.notificationSound,
      };
      await save();
    } catch (e) {
      notify(soundErrorText(e), 'error');
    }
  }

  // ── Sound trimmer (v1.8.1) ──
  // null | { url, isNew } - isNew: opened right after loading a long sound
  let trimmer = null;

  // Copies the chosen file to the config dir, selects it and saves.
  // segment: { start, end } from the trimmer, null = none (first seconds).
  async function installSound(file, segment) {
    const name = await InstallCustomSound(file.path);
    setCustomSoundUrl(file.dataUrl);
    form = {
      ...form,
      notificationSound: CUSTOM_SOUND_ID,
      customSoundName: name,
      customSoundStart: segment ? segment.start : 0,
      customSoundEnd: segment ? segment.end : 0,
    };
    await save();
    if (!segment) playNotificationSound(CUSTOM_SOUND_ID, soundVolume(), soundSegment());
    notify($t('customSoundLoaded').replace('{name}', name));
  }

  async function openTrimmer() {
    const url = await getCustomSoundUrl();
    if (!url) {
      notify($t('customSoundError'), 'error');
      return;
    }
    trimmer = { url, isNew: false };
  }

  async function onTrimSave({ start, end }) {
    const tr = trimmer;
    trimmer = null;
    if (tr?.isNew) {
      try {
        await installSound({ path: tr.path, dataUrl: tr.url }, { start, end });
      } catch (e) {
        notify(soundErrorText(e), 'error');
      }
      return;
    }
    form = { ...form, customSoundStart: start, customSoundEnd: end, notificationSound: CUSTOM_SOUND_ID };
    await save();
  }

  // Cancel: nothing changes (a new long sound is not installed at all)
  function onTrimCancel() {
    trimmer = null;
  }

  // "12,0 - 15,7 s" for the scissors button tooltip ('' = no section chosen)
  function segmentText(f, loc) {
    const seg = customSegment(f);
    if (!seg) return '';
    const n = (v) => v.toFixed(1).replace('.', loc === 'fr' ? ',' : '.');
    return `${n(seg.start)} - ${n(seg.end)} s`;
  }

  async function onColorApply({ color, gradient, color2, angle }) {
    form = { ...form, accentColor: color, accentGradient: gradient, accentColor2: color2, accentGradientAngle: angle };
    showColorPicker = false;
    await save();
  }

  const DEFAULTS = {
    theme: 'dark',
    language: 'en',
    maxConcurrentTransfers: 3,
    defaultPort: 21,
    connectionTimeoutSec: 60,
    showHiddenFiles: false,
    confirmOnDelete: true,
    dateFormat: DEFAULT_DATE_FORMAT,
    maxTransferSpeedKBps: 0,
    maxConnections: 3,
    connectCardShadow: false,
    animations: true,
    windowWidth: 1400,
    windowHeight: 900,
    startMaximized: false,
    showWindowSizeBadge: true,
    closeSiteManagerOnClickOutside: true,
    doubleClickNavigateUp: false,
    notificationSoundEnabled: false,
    notificationSound: 'ring',
    notificationVolume: 100,
    notificationMuted: false,
    customSoundName: '',
    customSoundStart: 0,
    customSoundEnd: 0,
    queueDoneBubble: false,
    searchIndexEnabled: false,
    checkUpdates: true,
    syncCreateMissing: false,
    compareBy: 'size',
    compareHideIdentical: false,
    compareAlign: false,
    caseSensitiveSort: false,
    autoLockValue: 0,
    autoLockUnit: 'minutes',
    holdToDelete: false,
    holdToDeleteSeconds: 2,
    previewSpaceMode: 'hold',
    backgroundCardOpacity: 100,
    backgroundConnectedOn: false,
    backgroundPanelOpacity: 85,
  };

  // SettingRow / HintButton (every row of the panel) use these
  setContext('settings', { openHint, closeHint, resetSetting, toggle, DEFAULTS });

  // ── Interface section split into tabs (v1.8.1 #163), last one remembered ──
  const INTERFACE_TABS = [
    { id: 'display', label: 'interfaceTabDisplay' },
    { id: 'files', label: 'interfaceTabFiles' },
    { id: 'window', label: 'interfaceTabWindow' },
  ];
  let interfaceTab = localStorage.getItem('glideftp_settings_interface_tab') || 'display';
  if (!INTERFACE_TABS.some(tb => tb.id === interfaceTab)) interfaceTab = 'display';
  $: tabIndex = Math.max(0, INTERFACE_TABS.findIndex(tb => tb.id === interfaceTab));
  let tabMoves = 0; // number of tab changes since the panel opened (pill animation)
  function setInterfaceTab(id) {
    if (id !== interfaceTab) tabMoves++;
    interfaceTab = id;
    closeHint();
    try { localStorage.setItem('glideftp_settings_interface_tab', id); } catch {}
  }

  // Window width / height typed by hand: kept inside their limits.
  function clampSize(key, min, max) {
    const n = Math.round(Number(form[key]));
    form = { ...form, [key]: Number.isFinite(n) && n > 0 ? Math.max(min, Math.min(max, n)) : DEFAULTS[key] };
  }

  // ── Hold Delete to delete (v1.8.1 #162): hold time 1-3 s, to the tenth ──
  // Text field (a number input refuses the French decimal comma): accepts
  // "2,5" or "2.5", shown with the language's separator.
  let holdSecText = '';
  let holdSecEditing = false;
  const clampHoldSec = (v) => Math.max(1, Math.min(3, Math.round(v * 10) / 10));
  $: if (!holdSecEditing) holdSecText = (Number(form.holdToDeleteSeconds) || 2)
    .toLocaleString($locale, { minimumFractionDigits: 1, maximumFractionDigits: 1 });
  function stepHoldSec(delta) {
    form = { ...form, holdToDeleteSeconds: clampHoldSec((Number(form.holdToDeleteSeconds) || 2) + delta) };
  }
  function commitHoldSec() {
    holdSecEditing = false;
    const n = parseFloat(String(holdSecText).replace(',', '.'));
    form = { ...form, holdToDeleteSeconds: Number.isFinite(n) ? clampHoldSec(n) : form.holdToDeleteSeconds };
  }

  // ── Security (v1.8.1): master password ──
  // Its on/off state is not a setting (security.json on the Go side, so an
  // imported settings file can't turn it off); only the auto-lock delay is.
  let masterModal = null; // 'enable' | 'change' | 'disable'
  refreshSecurity();

  function onMasterDone(mode) {
    masterModal = null;
    refreshSecurity();
    resetActivity();
    notify($t(mode === 'enable' ? 'masterEnabledDone' : mode === 'change' ? 'masterChangedDone' : 'masterDisabledDone'));
  }

  // Delay changed: the inactivity count starts again from now.
  $: form.autoLockValue, form.autoLockUnit, resetActivity();

  // ── Updates (section "Mises à jour") ──
  // Version comes from the Go side (version.go, set at build time by make.sh).
  let appVersion = '';
  GetAppVersion().then(v => appVersion = v).catch(() => {});
  let checkingUpdate = false;
  async function checkUpdateNow() {
    checkingUpdate = true;
    try {
      const info = await checkForUpdateNow();
      if (info?.available) {
        notify($t('updateFoundNotify').replace('{latest}', info.latest), 'success', { label: $t('updateShowBanner'), run: onClose });
      } else {
        notify($t('updateUpToDate').replace('{current}', info?.current || appVersion));
      }
    } catch (e) {
      notify($t('updateCheckFailed') + (e ? `\n${e}` : ''), 'error');
    } finally {
      checkingUpdate = false;
    }
  }
  // Shows the real banner (links of the latest published release), then
  // closes Settings so it is visible.
  async function testUpdateBanner() {
    checkingUpdate = true;
    try {
      await previewUpdateBanner();
      onClose();
    } catch (e) {
      notify($t('updateCheckFailed') + (e ? `\n${e}` : ''), 'error');
    } finally {
      checkingUpdate = false;
    }
  }

  // ── Search index (section "Recherche") ──
  let showSearchIndexHelp = false;
  let searchIndexSize = 0;
  async function refreshSearchIndexSize() {
    try { searchIndexSize = (await GetSearchIndexInfo())?.sizeBytes || 0; } catch {}
  }
  refreshSearchIndexSize();

  // "Activer" in the "?" popup: switch on and save right away (one click,
  // like the color picker's Save).
  async function enableSearchIndexFromHelp() {
    showSearchIndexHelp = false;
    form = { ...form, searchIndexEnabled: true, searchIndexAsked: true };
    await save();
  }

  // "Clear cache" asks first (v1.8.2 #169), in a small popup.
  let confirmClearIndex = false;
  function answerClearIndex(yes) {
    confirmClearIndex = false;
    if (yes) clearSearchIndex();
  }

  async function clearSearchIndex() {
    try {
      await ClearSearchIndex();
      searchIndexSize = 0;
      notify($t('searchIndexCleared'));
    } catch (e) {
      notify(e?.toString() || $t('unknownError'), 'error');
    }
  }

  // Fills Window width/height with the current window size (same units as
  // main.go's options.Width/Height), clamped to the fields' min/max, and
  // saves right away - same one-click behavior as onColorApply().
  let sizeCopied = false;
  let sizeCopiedTimer = null;
  async function useCurrentWindowSize() {
    try {
      const { w, h } = await WindowGetSize();
      form = {
        ...form,
        windowWidth: Math.max(800, Math.min(3840, w)),
        windowHeight: Math.max(600, Math.min(2160, h)),
      };
      await save();
      sizeCopied = true;
      clearTimeout(sizeCopiedTimer);
      sizeCopiedTimer = setTimeout(() => sizeCopied = false, 2000);
    } catch (e) {
      notify(e?.toString() || $t('unknownError'), 'error');
    }
  }

  // Light themes (Light, Light glass): a (joke) warning first - "flashbang
  // mode" - only when coming from a dark one (Dark, Glass). confirmFlashbang
  // = the light theme asked for, false = no warning shown.
  let confirmFlashbang = false;
  function pickTheme(theme) {
    if (form.theme === theme) return;
    if (LIGHT_THEMES.includes(theme) && !LIGHT_THEMES.includes(form.theme)) confirmFlashbang = theme;
    else form = { ...form, theme };
  }
  function answerFlashbang(yes) {
    const theme = confirmFlashbang;
    confirmFlashbang = false;
    if (yes && theme) form = { ...form, theme };
  }
  function focusOnOpen(node) {
    requestAnimationFrame(() => node.focus());
  }

  // v1.8.1 - click the "N %" of the volume slider to type a value (0-100).
  let editingVolume = false;
  let volumeInput = '';
  let volumeCancelled = false;

  function startVolumeEdit() {
    volumeInput = String(form.notificationVolume);
    volumeCancelled = false;
    editingVolume = true;
  }

  function focusSelect(node) {
    requestAnimationFrame(() => { node.focus(); node.select(); });
  }

  function commitVolume() {
    if (!editingVolume) return;
    editingVolume = false;
    if (volumeCancelled) return;
    const n = parseInt(String(volumeInput).replace(/[^\d-]/g, ''), 10);
    if (!Number.isFinite(n)) return; // empty / not a number: keep the old value
    const v = Math.min(100, Math.max(0, n));
    if (v === form.notificationVolume) return;
    form.notificationVolume = v;
    onVolumeChange();
  }

  function volumeKeydown(e) {
    if (e.key === 'Enter') { e.preventDefault(); e.currentTarget.blur(); }
    else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); volumeCancelled = true; e.currentTarget.blur(); }
  }

  // Volume actually used (0 while muted): every preview goes through it.
  const soundVolume = () => (form.notificationMuted ? 0 : form.notificationVolume);
  // Section of the custom sound chosen in the trimmer (null = first seconds)
  const soundSegment = () => customSegment(form);

  // v1.8.1 - speaker icon of the volume row: mute / unmute (volume kept).
  // At 0 % and not muted, the click brings the volume back to the default.
  function toggleMute() {
    if (!form.notificationMuted && form.notificationVolume === 0) {
      form = { ...form, notificationVolume: DEFAULTS.notificationVolume };
    } else {
      form = { ...form, notificationMuted: !form.notificationMuted };
    }
    if (!form.notificationMuted) playNotificationSound(form.notificationSound, soundVolume(), soundSegment());
  }

  // Moving the slider or typing a value while muted unmutes.
  function onVolumeChange() {
    if (form.notificationMuted) form = { ...form, notificationMuted: false };
    playNotificationSound(form.notificationSound, soundVolume(), soundSegment());
  }

  // Accent colour ↺ (v1.8.2 #175): back to the default plain blue - colour,
  // second colour, gradient off and its angle together.
  $: accentChanged = (form.accentColor || DEFAULT_ACCENT).toLowerCase() !== DEFAULT_ACCENT.toLowerCase()
    || !!form.accentGradient
    || (form.accentColor2 || DEFAULT_ACCENT_2).toLowerCase() !== DEFAULT_ACCENT_2.toLowerCase()
    || gradientAngle(form.accentGradientAngle) !== DEFAULT_GRADIENT_ANGLE;
  function resetAccent() {
    form = { ...form, accentColor: DEFAULT_ACCENT, accentGradient: false, accentColor2: DEFAULT_ACCENT_2, accentGradientAngle: DEFAULT_GRADIENT_ANGLE };
  }

  function resetSetting(key) {
    if (key in DEFAULTS) form = { ...form, [key]: DEFAULTS[key] };
    if (key === 'notificationVolume') form = { ...form, notificationMuted: false };
    if (key === 'autoLockValue') form = { ...form, autoLockUnit: DEFAULTS.autoLockUnit };
    if (key === 'dateFormat') syncDateAdvanced();
  }

  async function exportSettings() {
    try {
      await ExportSettings();
    } catch (e) {
      if (e) notify(e.toString(), 'error');
    }
  }

  async function importSettings() {
    try {
      const imported = await ImportSettings();
      if (!imported) return;
      await saveSettings(imported);
      form = { ...imported, dateFormat: normalizeDateFormat(imported.dateFormat) };
      lastSavedJson = JSON.stringify(form);
      syncDateAdvanced();
      onSaved(form);
      notify($t('settingsImported'));
    } catch (e) {
      if (e) notify(e.toString(), 'error');
    }
  }
</script>

<div class="panel-backdrop" on:click|self={onClose}></div>

<!-- Interface animations on (v1.8.2 #168): slides in from the right with the
     jelly bounce, like the transfer queue; off = the old quick slide-in. -->
<div class="settings-panel" class:slide-in={!animAtOpen} use:trapFocus on:focusout={() => setTimeout(() => scheduleSave(form, 0))}
  transition:jellySlide|global={{ enabled: anim }}>
  <div class="panel-header">
    <span class="panel-title">{$t('settingsTitle')}</span>
    <button class="close-btn" on:click={onClose}>✕</button>
  </div>

  <div class="panel-body">

    <!-- Appearance -->
    <section>
      <h3>{$t('appearance')}</h3>
      <div class="card">
        <SettingRow setting="theme" hint={false} value={form.theme}>
          <!-- Compact list with a preview of each theme (v1.8.2 #171) -->
          <ThemeSelect value={form.theme} onPick={pickTheme} />
        </SettingRow>
        <SettingRow setting="language" hint={false} value={form.language}>
          <div class="toggle-group" use:slidingPill>
            <span class="toggle-pill" aria-hidden="true"></span>
            <button class="toggle-btn" class:active={form.language === 'en'} on:click={() => form = { ...form, language: 'en' }}>
              🇬🇧 English
            </button>
            <button class="toggle-btn" class:active={form.language === 'fr'} on:click={() => form = { ...form, language: 'fr' }}>
              🇫🇷 Français
            </button>
          </div>
        </SettingRow>
        <SettingRow label="accentColor" hint={false} changed={accentChanged} onReset={resetAccent}>
          <div class="color-row">
            {#if form.accentGradient}
              <div class="color-swatch" style="background: linear-gradient({gradientAngle(form.accentGradientAngle)}deg, {form.accentColor || '#5B8AF5'}, {form.accentColor2 || '#C15BF5'})"></div>
              <span class="color-hex">{form.accentColor || '#5B8AF5'} → {form.accentColor2 || '#C15BF5'}</span>
            {:else}
              <div class="color-swatch" style="background: {form.accentColor || '#5B8AF5'}"></div>
              <span class="color-hex">{form.accentColor || '#5B8AF5'}</span>
            {/if}
            <button class="color-pick-btn" on:click={() => showColorPicker = true}>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="4"/><line x1="12" y1="2" x2="12" y2="4"/><line x1="12" y1="20" x2="12" y2="22"/><line x1="2" y1="12" x2="4" y2="12"/><line x1="20" y1="12" x2="22" y2="12"/></svg>
              {$t('accentColor')}
            </button>
          </div>
        </SettingRow>
      </div>
    </section>

    <!-- Window backgrounds: home screen / once connected (v1.8.2 #188) -->
    <section>
      <div class="section-title">
        <h3>{$t('bgSection')}</h3>
        <HintButton key="bgSectionHint" />
      </div>
      <div class="sub-tabs two" role="tablist" style="--tab-i: {bgTabIndex}">
        <span class="sub-tab-pill" class:flip-a={bgTabMoves % 2 === 1} class:flip-b={bgTabMoves > 0 && bgTabMoves % 2 === 0} aria-hidden="true"></span>
        {#each BG_TABS as tab}
          <button
            type="button"
            role="tab"
            class="sub-tab"
            class:active={bgTab === tab.id}
            aria-selected={bgTab === tab.id}
            on:click={() => setBgTab(tab.id)}
          >{$t(tab.label)}</button>
        {/each}
      </div>
      <div class="card">
        {#if bgTab === 'home'}
          <SettingRow setting="backgroundCardOpacity" value={form.backgroundCardOpacity}>
            <div class="bg-alpha">
            <input
              type="range"
              class="volume-slider"
              min="40"
              max="100"
              step="1"
              bind:value={form.backgroundCardOpacity}
              style="--pct: {((form.backgroundCardOpacity - 40) / 60) * 100}%"
              aria-label={$t('backgroundCardOpacity')}
            />
            <span class="bg-alpha-box">
              <input
              class="bg-alpha-num"
              type="text"
              inputmode="numeric"
              maxlength="3"
              value={editingPct.backgroundCardOpacity ?? form.backgroundCardOpacity}
              on:input={(e) => { editingPct.backgroundCardOpacity = e.currentTarget.value; }}
              on:blur={() => commitPct('backgroundCardOpacity')}
              on:keydown={(e) => { if (e.key === 'Enter') e.currentTarget.blur(); if (e.key === 'Escape') { e.stopPropagation(); delete editingPct.backgroundCardOpacity; editingPct = editingPct; e.currentTarget.blur(); } }}
              aria-label={$t('backgroundCardOpacity')}
            />
              <span class="bg-alpha-steps">
                <button type="button" tabindex="-1" disabled={form.backgroundCardOpacity >= 100} on:click={() => stepPct('backgroundCardOpacity', 1)} aria-label="+1">
                  <svg viewBox="0 0 10 6"><path d="M1 5l4-4 4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>
                </button>
                <button type="button" tabindex="-1" disabled={form.backgroundCardOpacity <= 40} on:click={() => stepPct('backgroundCardOpacity', -1)} aria-label="-1">
                  <svg viewBox="0 0 10 6"><path d="M1 1l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>
                </button>
              </span>
            </span>
            <span class="bg-alpha-unit">%</span>
          </div>
          </SettingRow>
          <div class="bg-editor-wrap">
            <BgEditor bg={form.background} onChange={(b) => setBackground('background', b)} />
          </div>
        {:else}
          <SettingRow setting="backgroundConnectedOn" value={form.backgroundConnectedOn} toggle />
          <SettingRow setting="backgroundPanelOpacity" value={form.backgroundPanelOpacity}>
            <div class="bg-alpha">
            <input
              type="range"
              class="volume-slider"
              min="40"
              max="100"
              step="1"
              bind:value={form.backgroundPanelOpacity}
              style="--pct: {((form.backgroundPanelOpacity - 40) / 60) * 100}%"
              aria-label={$t('backgroundPanelOpacity')}
            />
            <span class="bg-alpha-box">
              <input
              class="bg-alpha-num"
              type="text"
              inputmode="numeric"
              maxlength="3"
              value={editingPct.backgroundPanelOpacity ?? form.backgroundPanelOpacity}
              on:input={(e) => { editingPct.backgroundPanelOpacity = e.currentTarget.value; }}
              on:blur={() => commitPct('backgroundPanelOpacity')}
              on:keydown={(e) => { if (e.key === 'Enter') e.currentTarget.blur(); if (e.key === 'Escape') { e.stopPropagation(); delete editingPct.backgroundPanelOpacity; editingPct = editingPct; e.currentTarget.blur(); } }}
              aria-label={$t('backgroundPanelOpacity')}
            />
              <span class="bg-alpha-steps">
                <button type="button" tabindex="-1" disabled={form.backgroundPanelOpacity >= 100} on:click={() => stepPct('backgroundPanelOpacity', 1)} aria-label="+1">
                  <svg viewBox="0 0 10 6"><path d="M1 5l4-4 4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>
                </button>
                <button type="button" tabindex="-1" disabled={form.backgroundPanelOpacity <= 40} on:click={() => stepPct('backgroundPanelOpacity', -1)} aria-label="-1">
                  <svg viewBox="0 0 10 6"><path d="M1 1l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>
                </button>
              </span>
            </span>
            <span class="bg-alpha-unit">%</span>
          </div>
          </SettingRow>
          {#if form.backgroundConnectedOn}
            {#if !$activeBgSite.conn}
              <div class="bg-note">
                <span>{$t('bgConnectFirst')}</span>
                <HintButton key="bgConnectFirstHint" />
              </div>
            {:else if connSite?.bgMode === 'none'}
              <div class="bg-note">
                <span>{$t('bgSiteNoneNote').replace('{name}', connSite.name)}</span>
                <HintButton key="bgSiteImageHint" />
              </div>
            {:else if !connImage}
              <div class="bg-note">
                <span>{$t('bgNoImageNote')}</span>
                <HintButton key="bgSiteImageHint" />
              </div>
            {:else}
              <div class="bg-note title">
                <span>{connSite ? $t('bgEffectsOf').replace('{name}', connSite.name) : $t('bgEffectsAdhoc').replace('{name}', $activeBgSite.conn.host)}</span>
                <HintButton key={connSite ? 'bgEffectsOfHint' : 'bgEffectsAdhocHint'} />
              </div>
              <div class="bg-editor-wrap">
                <BgEditor bg={{ ...connFx, image: connImage }} showImage={false} onChange={setConnFx} />
              </div>
            {/if}
          {/if}
        {/if}
      </div>
    </section>

    <!-- Transfers -->
    <section>
      <h3>{$t('transfers')}</h3>
      <div class="card">
        <SettingRow setting="maxConcurrentTransfers" label="maxConcurrent" value={form.maxConcurrentTransfers}>
          <div class="num-input">
            <button class="num-btn" on:click={() => step('maxConcurrentTransfers', -1, 1, 10)}>−</button>
            <input type="number" bind:value={form.maxConcurrentTransfers} min="1" max="10" />
            <button class="num-btn" on:click={() => step('maxConcurrentTransfers', 1, 1, 10)}>+</button>
          </div>
        </SettingRow>
        <SettingRow setting="maxTransferSpeedKBps" label="transferSpeedLimit" value={form.maxTransferSpeedKBps}>
          <div class="num-input">
            <button class="num-btn" on:click={() => step('maxTransferSpeedKBps', -100, 0, 100000)}>−</button>
            <input type="number" bind:value={form.maxTransferSpeedKBps} min="0" max="100000" style="width: 80px" />
            <button class="num-btn" on:click={() => step('maxTransferSpeedKBps', 100, 0, 100000)}>+</button>
          </div>
        </SettingRow>
        <SettingRow label="defaultLocalDir">
          <div class="input-with-btn">
            <input
              type="text"
              bind:this={dirInput}
              bind:value={form.defaultLocalDir}
              on:focus={openDirPlaces}
              on:blur={closeDirPlaces}
              on:input={closeDirPlaces}
              on:keydown={dirKeydown}
            />
            {#if dirPlacesPos}
              <div class="dir-places" style="left: {dirPlacesPos.left}px; top: {dirPlacesPos.top}px; width: {dirPlacesPos.width}px;">
                <PlacesList places={dirPlaces} highlighted={dirHighlighted} current={form.defaultLocalDir} above={dirPlacesPos.above} onPick={pickDirPlace} />
              </div>
            {/if}
            <button class="browse-btn" on:click={browseDir}>…</button>
          </div>
        </SettingRow>
      </div>
    </section>

    <!-- Notifications -->
    <section>
      <h3>{$t('notifications')}</h3>
      <div class="card">
        <SettingRow setting="notificationSoundEnabled" value={form.notificationSoundEnabled} toggle />
        {#if form.notificationSoundEnabled}
          <SettingRow setting="notificationSound" value={form.notificationSound}>
            <div class="sound-row">
              <select bind:value={form.notificationSound}>
                {#each sortedSounds as sound (sound.id)}
                  <option value={sound.id}>{$t(sound.label)}</option>
                {/each}
                {#if form.customSoundName}
                  <option value={CUSTOM_SOUND_ID}>{$t('soundCustom')} : {form.customSoundName}</option>
                {/if}
              </select>
              <button
                type="button"
                class="sound-test-btn"
                title={$t('testSound')}
                on:click={() => playNotificationSound(form.notificationSound, soundVolume(), soundSegment())}
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
                  <path d="M15.54 8.46a5 5 0 0 1 0 7.07"/>
                  <path d="M19.07 4.93a10 10 0 0 1 0 14.14"/>
                </svg>
              </button>
              <button
                type="button"
                class="sound-test-btn"
                title={$t('customSoundLoad').replace('{n}', MAX_SOUND_SECONDS)}
                on:click={loadCustomSound}
                disabled={loadingSound}
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M9 18V5l12-2v13"/>
                  <circle cx="6" cy="18" r="3"/>
                  <circle cx="18" cy="16" r="3"/>
                </svg>
              </button>
              {#if form.customSoundName}
                <button
                  type="button"
                  class="sound-test-btn"
                  class:has-seg={!!segmentText(form, $locale)}
                  title={$t('trimOpen').replace('{n}', MAX_SOUND_SECONDS) + (segmentText(form, $locale) ? ' (' + segmentText(form, $locale) + ')' : '')}
                  on:click={openTrimmer}
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><line x1="20" y1="4" x2="8.12" y2="15.88"/><line x1="14.47" y1="14.48" x2="20" y2="20"/><line x1="8.12" y1="8.12" x2="12" y2="12"/></svg>
                </button>
                <button
                  type="button"
                  class="sound-test-btn sound-remove-btn"
                  title={$t('customSoundRemove')}
                  on:click={removeCustomSound}
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/></svg>
                </button>
              {/if}
            </div>
          </SettingRow>
          <SettingRow setting="notificationVolume" value={form.notificationVolume} changed={form.notificationVolume !== DEFAULTS.notificationVolume || form.notificationMuted}>
            <div class="volume-row">
              <button
                type="button"
                class="volume-mute-btn"
                class:muted={form.notificationMuted || form.notificationVolume === 0}
                on:click={toggleMute}
                title={$t(form.notificationMuted ? 'volumeUnmute' : 'volumeMute')}
                aria-label={$t(form.notificationMuted ? 'volumeUnmute' : 'volumeMute')}
                aria-pressed={form.notificationMuted}
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>{#if form.notificationMuted || form.notificationVolume === 0}<line x1="16" y1="9" x2="22" y2="15"/><line x1="22" y1="9" x2="16" y2="15"/>{:else}<path d="M15.54 8.46a5 5 0 0 1 0 7.07"/>{/if}</svg>
              </button>
              <!-- releasing the slider (or an arrow key) plays the sound at the new volume -->
              <input
                type="range"
                class="volume-slider"
                min="0"
                max="100"
                step="1"
                bind:value={form.notificationVolume}
                class:muted={form.notificationMuted}
                on:change={onVolumeChange}
                style="--pct: {form.notificationVolume}%"
                aria-label={$t('notificationVolume')}
              />
              {#if editingVolume}
                <span class="volume-value editing">
                  <input
                    type="text"
                    inputmode="numeric"
                    maxlength="3"
                    class="volume-input"
                    bind:value={volumeInput}
                    use:focusSelect
                    on:keydown={volumeKeydown}
                    on:blur={commitVolume}
                    aria-label={$t('notificationVolume')}
                  />%
                </span>
              {:else}
                <button type="button" class="volume-value" on:click={startVolumeEdit} title={$t('volumeTypeValue')}>{form.notificationVolume} %</button>
              {/if}
            </div>
          </SettingRow>
        {/if}
        <SettingRow setting="queueDoneBubble" label="queueDoneBubbleSetting" value={form.queueDoneBubble} toggle />
      </div>
    </section>

    <!-- Connection -->
    <section>
      <h3>{$t('connection')}</h3>
      <div class="card">
        <SettingRow setting="defaultPort" value={form.defaultPort}>
          <div class="num-input">
            <button class="num-btn" on:click={() => stepFtpPort(-1)}>−</button>
            <input type="number" bind:value={form.defaultPort} min="1" max="65535" />
            <button class="num-btn" on:click={() => stepFtpPort(1)}>+</button>
          </div>
        </SettingRow>
        <SettingRow setting="connectionTimeoutSec" label="timeout" value={form.connectionTimeoutSec}>
          <div class="num-input">
            <button class="num-btn" on:click={() => step('connectionTimeoutSec', -5, 5, 300)}>−</button>
            <input type="number" bind:value={form.connectionTimeoutSec} min="5" max="300" />
            <button class="num-btn" on:click={() => step('connectionTimeoutSec', 5, 5, 300)}>+</button>
          </div>
        </SettingRow>
        <SettingRow setting="maxConnections" value={form.maxConnections}>
          <div class="num-input">
            <button class="num-btn" on:click={() => step('maxConnections', -1, 1, 5)}>−</button>
            <input type="number" bind:value={form.maxConnections} min="1" max="5" />
            <button class="num-btn" on:click={() => step('maxConnections', 1, 1, 5)}>+</button>
          </div>
        </SettingRow>
      </div>
    </section>

    <!-- Interface: three tabs (v1.8.1 #163) -->
    <section>
      <h3>{$t('interface')}</h3>
      <div class="sub-tabs" role="tablist" style="--tab-i: {tabIndex}">
        <!-- Accent pill sliding to the chosen tab (v1.8.2 #168); the a/b class
             flips on each change so the jelly stretch replays every time. -->
        <span class="sub-tab-pill" class:flip-a={tabMoves % 2 === 1} class:flip-b={tabMoves > 0 && tabMoves % 2 === 0} aria-hidden="true"></span>
        {#each INTERFACE_TABS as tab}
          <button
            type="button"
            role="tab"
            class="sub-tab"
            class:active={interfaceTab === tab.id}
            aria-selected={interfaceTab === tab.id}
            on:click={() => setInterfaceTab(tab.id)}
          >{$t(tab.label)}</button>
        {/each}
      </div>
      <div class="card">
        {#if interfaceTab === 'display'}
          <SettingRow setting="connectCardShadow" value={form.connectCardShadow} toggle />
          <SettingRow setting="animations" value={form.animations} toggle />
          <SettingRow setting="dateFormat" value={form.dateFormat}>
            <select class="date-select" value={dateAdvanced ? DATE_ADVANCED : form.dateFormat} on:change={onDatePresetChange} on:focus={() => now = new Date()}>
              {#each DATE_FORMAT_PRESETS as preset}
                <option value={preset}>
                  {preset === SYSTEM_DATE_FORMAT ? `${$t('dateFormatSystem')} (${formatDateWith(now, preset, $locale)})` : formatDateWith(now, preset, $locale)}
                </option>
              {/each}
              <option value={DATE_ADVANCED}>{$t('dateFormatAdvanced')}</option>
            </select>
          </SettingRow>
          {#if dateAdvanced}
            <SettingRow label="dateFormatCustom" hint={false}>
              <div class="date-custom">
                <input type="text" bind:value={form.dateFormat} placeholder={DEFAULT_DATE_FORMAT} spellcheck="false" />
                <button
                  type="button"
                  class="info-btn"
                  aria-label={$t('dateFormatTokens')}
                  on:mouseenter={openDateTip}
                  on:mouseleave={() => showDateTip = false}
                  on:focus={openDateTip}
                  on:blur={() => showDateTip = false}
                >i</button>
              </div>
            </SettingRow>
            <div class="date-preview">
              {$t('dateFormatPreview')} : <strong>{formatDateWith(now, form.dateFormat, $locale) || '-'}</strong>
            </div>
          {/if}
        {:else if interfaceTab === 'files'}
          <SettingRow setting="showHiddenFiles" value={form.showHiddenFiles} toggle />
          <SettingRow setting="caseSensitiveSort" value={form.caseSensitiveSort} toggle />
          <SettingRow setting="doubleClickNavigateUp" value={form.doubleClickNavigateUp} toggle />
          <SettingRow setting="confirmOnDelete" value={form.confirmOnDelete} toggle />
          <SettingRow setting="holdToDelete" value={form.holdToDelete} toggle />
          {#if form.holdToDelete}
            <SettingRow setting="holdToDeleteSeconds" value={form.holdToDeleteSeconds} sub>
              <div class="num-input">
                <button class="num-btn" disabled={form.holdToDeleteSeconds <= 1} on:click={() => stepHoldSec(-0.1)}>−</button>
                <input
                  type="text"
                  class="dec-input"
                  inputmode="decimal"
                  bind:value={holdSecText}
                  on:focus={() => holdSecEditing = true}
                  on:blur={commitHoldSec}
                  on:keydown={(e) => {
                    if (e.key === 'Enter') e.currentTarget.blur();
                    else if (e.key === 'ArrowUp') { e.preventDefault(); stepHoldSec(0.1); }
                    else if (e.key === 'ArrowDown') { e.preventDefault(); stepHoldSec(-0.1); }
                  }}
                />
                <button class="num-btn" disabled={form.holdToDeleteSeconds >= 3} on:click={() => stepHoldSec(0.1)}>+</button>
              </div>
            </SettingRow>
          {/if}
          <SettingRow setting="previewSpaceMode" value={form.previewSpaceMode}>
            <select class="date-select" bind:value={form.previewSpaceMode}>
              <option value="hold">{$t('previewSpaceHold')}</option>
              <option value="mixed">{$t('previewSpaceMixed')}</option>
            </select>
          </SettingRow>
        {:else}
          <SettingRow setting="startMaximized" value={form.startMaximized} toggle />
          <SettingRow label="windowSize" hint={false} changed={form.windowWidth !== DEFAULTS.windowWidth || form.windowHeight !== DEFAULTS.windowHeight} onReset={() => { resetSetting('windowWidth'); resetSetting('windowHeight'); }} sub disabled={form.startMaximized}>
            <div class="size-inputs">
              <input type="number" class="size-input" aria-label={$t('windowWidth')} title={$t('windowWidth')} bind:value={form.windowWidth} min="800" max="3840" disabled={form.startMaximized} on:change={() => clampSize('windowWidth', 800, 3840)} />
              <span class="size-x">×</span>
              <input type="number" class="size-input" aria-label={$t('windowHeight')} title={$t('windowHeight')} bind:value={form.windowHeight} min="600" max="2160" disabled={form.startMaximized} on:change={() => clampSize('windowHeight', 600, 2160)} />
              <span class="size-unit">px</span>
            </div>
          </SettingRow>
          <SettingRow label="windowSizeCurrent" sub disabled={form.startMaximized}>
            <div class="current-size-row">
              {#if sizeCopied}<span class="saved-msg">{form.windowWidth} × {form.windowHeight} ✓</span>{/if}
              <button class="browse-btn" disabled={form.startMaximized} on:click={useCurrentWindowSize}>{$t('useCurrentWindowSize')}</button>
            </div>
          </SettingRow>
          <SettingRow setting="showWindowSizeBadge" value={form.showWindowSizeBadge} toggle />
          <SettingRow setting="closeSiteManagerOnClickOutside" value={form.closeSiteManagerOnClickOutside} toggle />
        {/if}
      </div>
    </section>

    <!-- Panel comparison (v1.8.0 point 5) -->
    <section>
      <!-- The ? sits next to the h3, not inside: the h3's gradient text would make it transparent -->
      <div class="section-title">
        <h3>{$t('compareSection')}</h3>
        <HintButton key="compareSectionHint" />
      </div>
      <div class="card">
        <SettingRow setting="compareBy" value={form.compareBy}>
          <select class="date-select" bind:value={form.compareBy}>
            <option value="size">{$t('compareBySize')}</option>
            <option value="date">{$t('compareByDate')}</option>
          </select>
        </SettingRow>
        <SettingRow setting="compareHideIdentical" value={form.compareHideIdentical} toggle />
        <SettingRow setting="compareAlign" value={form.compareAlign} toggle />
      </div>
    </section>

    <!-- Synchronized browsing (v1.8.0 point 6) -->
    <section>
      <!-- The ? sits next to the h3, not inside: the h3's gradient text would make it transparent -->
      <div class="section-title">
        <h3>{$t('syncSection')}</h3>
        <HintButton key="syncSectionHint" />
      </div>
      <div class="card">
        <SettingRow setting="syncCreateMissing" value={form.syncCreateMissing} toggle />
      </div>
    </section>

    <!-- Search -->
    <section>
      <h3>{$t('searchSection')}</h3>
      <div class="card">
        <SettingRow setting="searchIndexEnabled" hint={false} value={form.searchIndexEnabled} toggle>
          <svelte:fragment slot="label"><button type="button" class="help-btn icon-help-btn" on:click|stopPropagation={() => showSearchIndexHelp = true} aria-label={$t('searchIndexHelp')}><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M2 4h6a4 4 0 0 1 4 4v13a3 3 0 0 0-3-3H2z"/><path d="M22 4h-6a4 4 0 0 0-4 4v13a3 3 0 0 1 3-3h7z"/></svg></button></svelte:fragment>
        </SettingRow>
        <SettingRow label="searchIndexCache">
          <svelte:fragment slot="label"><span class="cache-size">({formatBytes(searchIndexSize)})</span></svelte:fragment>
          <button class="browse-btn" disabled={searchIndexSize === 0} on:click={() => confirmClearIndex = true}>{$t('searchIndexClear')}</button>
        </SettingRow>
      </div>
    </section>

    <!-- Security (v1.8.1) -->
    <section>
      <!-- The ? sits next to the h3, not inside: the h3's gradient text would make it transparent -->
      <div class="section-title">
        <h3>{$t('securitySection')}</h3>
        <HintButton key="securityHint" />
      </div>
      <div class="card">
        <SettingRow label="masterPassword" hintVars={{ n: $security.minLength }}>
          <svelte:fragment slot="label">{#if $security.enabled}<span class="master-on">{$t('masterOn')}</span>{/if}</svelte:fragment>
          <div class="master-actions">
            {#if $security.enabled}
              <button class="browse-btn" on:click={() => masterModal = 'change'}>{$t('masterChange')}</button>
              <button class="browse-btn danger-outline" on:click={() => masterModal = 'disable'}>{$t('masterDisable')}</button>
            {:else}
              <button class="browse-btn" disabled={!$security.keyringAvailable} title={$security.keyringAvailable ? '' : $t('masterNoKeyring')} on:click={() => masterModal = 'enable'}>{$t('masterEnable')}</button>
            {/if}
          </div>
        </SettingRow>
        {#if !$security.keyringAvailable && !$security.enabled}
          <div class="setting-note">{$t('masterNoKeyring')}</div>
        {/if}
        {#if $security.enabled}
          <SettingRow setting="autoLockValue" value={form.autoLockValue} label="autoLock" changed={form.autoLockValue !== DEFAULTS.autoLockValue || form.autoLockUnit !== DEFAULTS.autoLockUnit}>
            <div class="autolock-inputs">
              <div class="num-input">
                <button class="num-btn" on:click={() => step('autoLockValue', -1, 0, 9999)}>−</button>
                <input type="number" bind:value={form.autoLockValue} min="0" max="9999" on:change={() => { const n = Math.round(Number(form.autoLockValue)); form = { ...form, autoLockValue: Number.isFinite(n) ? Math.max(0, Math.min(9999, n)) : 0 }; }} />
                <button class="num-btn" on:click={() => step('autoLockValue', 1, 0, 9999)}>+</button>
              </div>
              <select class="date-select autolock-unit" bind:value={form.autoLockUnit}>
                <option value="minutes">{$t('autoLockMinutes')}</option>
                <option value="hours">{$t('autoLockHours')}</option>
              </select>
            </div>
          </SettingRow>
          <SettingRow label="lockNow">
            <button class="browse-btn lock-now-btn" on:click={lockApp}>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/></svg>
              {$t('lockBtn')}
            </button>
          </SettingRow>
        {/if}
      </div>
    </section>

    <!-- Updates -->
    <section>
      <h3>{$t('updatesSection')}</h3>
      <div class="card">
        <SettingRow setting="checkUpdates" value={form.checkUpdates} toggle>
          <svelte:fragment slot="after-hint"><button type="button" class="help-btn test-banner-btn" disabled={checkingUpdate} on:click|stopPropagation={testUpdateBanner} title={$t('updateTestBannerBtn')} aria-label={$t('updateTestBannerBtn')}><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg></button></svelte:fragment>
        </SettingRow>
        <SettingRow label="currentVersion">
          <svelte:fragment slot="label"><span class="cache-size">v{appVersion}</span></svelte:fragment>
          <button class="browse-btn" disabled={checkingUpdate} on:click={checkUpdateNow}>
            {checkingUpdate ? $t('updateChecking') : $t('checkUpdatesNow')}
          </button>
        </SettingRow>
        <SettingRow label="releaseNotes">
          <button class="browse-btn" disabled={!appVersion} on:click={() => openReleaseNotes(appVersion)}>{$t('releaseNotesShow')}</button>
        </SettingRow>
      </div>
    </section>

  </div>

  <div class="panel-footer">
    <button class="version-badge" disabled={!appVersion} on:click={() => openReleaseNotes(appVersion)} title={$t('releaseNotesShowTitle')}>v{appVersion}</button>
    <button class="io-icon-btn" on:click={exportSettings} title={$t('exportSettings')} aria-label={$t('exportSettings')}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
    </button>
    <button class="io-icon-btn" on:click={importSettings} title={$t('importSettings')} aria-label={$t('importSettings')}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
    </button>
    <div class="footer-spacer"></div>
    {#if saved}
      <span class="saved-msg">{$t('settingsSaved')} ✓</span>
    {/if}
  </div>
</div>

<!-- "Clear cache" confirmation (v1.8.2 #169), same look as the one below;
     Escape stays here, it must not close Settings -->
{#if confirmClearIndex}
  <div class="flash-overlay" on:click|self={() => answerClearIndex(false)} on:keydown={(e) => { if (e.key === 'Escape') { e.stopPropagation(); answerClearIndex(false); } }}>
    <div in:jellyZoom|global={{ enabled: $animationsOn, duration: 900 }} out:jellyZoom|global={{ enabled: $animationsOn }} class="flash-box small" use:trapFocus role="dialog" aria-modal="true">
      <div class="flash-title">{$t('searchIndexClearConfirm')}</div>
      <div class="flash-msg">{$t('searchIndexClearConfirmMsg')}</div>
      <div class="flash-actions row">
        <button class="flash-no" use:focusOnOpen on:click={() => answerClearIndex(false)}>{$t('cancel')}</button>
        <button class="flash-yes danger" on:click={() => answerClearIndex(true)}>{$t('searchIndexClearConfirmYes')}</button>
      </div>
    </div>
  </div>
{/if}

<!-- Light theme warning ("flashbang mode") - Escape stays here, it must not close Settings -->
{#if confirmFlashbang}
  <FlashbangConfirm onAnswer={answerFlashbang} />
{/if}

{#if showDateTip}
  <div
    class="date-tip"
    class:above={dateTipPos.above}
    style="left: {dateTipPos.x}px; top: {dateTipPos.y}px"
  >
    <div class="date-tip-title">{$t('dateFormatTokens')}</div>
    <div class="date-tip-grid">
      {#each DATE_FORMAT_TOKENS as tok}
        <code>{tok.token}</code>
        <span>{$t(tok.label)}</span>
      {/each}
    </div>
    <div class="date-tip-example">
      <code>%dd/%MM/%yyyy %hh:%mm</code> → {formatDateWith(now, '%dd/%MM/%yyyy %hh:%mm', $locale)}
    </div>
  </div>
{/if}

{#if hint}
  <div class="hint-tip" class:above={hint.above} class:left={hint.left} style="left: {hint.x}px; top: {hint.y}px">{hint.text}</div>
{/if}

{#if showSearchIndexHelp}
  <!-- Option off: same choice as the first-launch popup (Activer / Non merci).
       Option on: explanations only (Fermer). -->
  <SearchIndexModal
    mode={form.searchIndexEnabled ? 'info' : 'intro'}
    onEnable={enableSearchIndexFromHelp}
    onDecline={() => showSearchIndexHelp = false}
    onClose={() => showSearchIndexHelp = false}
  />
{/if}

{#if masterModal}
  <MasterPasswordModal
    mode={masterModal}
    minLength={$security.minLength}
    onDone={onMasterDone}
    onCancel={() => masterModal = null}
  />
{/if}

{#if trimmer}
  <SoundTrimmer
    url={trimmer.url}
    name={trimmer.isNew ? trimmer.name : form.customSoundName}
    start={trimmer.isNew ? 0 : form.customSoundStart}
    end={trimmer.isNew ? 0 : form.customSoundEnd}
    volume={form.notificationVolume}
    onSave={onTrimSave}
    onCancel={onTrimCancel}
  />
{/if}

{#if showColorPicker}
  <ColorPicker
    value={form.accentColor || '#5B8AF5'}
    gradient={!!form.accentGradient}
    value2={form.accentColor2 || '#C15BF5'}
    angle={gradientAngle(form.accentGradientAngle)}
    onClose={() => showColorPicker = false}
    onApply={onColorApply}
    {anim}
  />
{/if}

<style>
.panel-backdrop {
  position: fixed;
  inset: 0;
  z-index: 300;
}

.settings-panel {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  width: 75%;
  max-width: 700px;
  background: var(--bg-secondary);
  border-left: 1px solid var(--border);
  box-shadow: -8px 0 32px rgba(0,0,0,0.4);
  z-index: 400;
  display: flex;
  flex-direction: column;
}
.settings-panel.slide-in {
  animation: slideIn 0.22s ease;
}

@keyframes slideIn {
  from { transform: translateX(100%); opacity: 0; }
  to { transform: translateX(0); opacity: 1; }
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.panel-title { font-size: 16px; font-weight: 600; color: var(--text-primary); }

.close-btn {
  background: none;
  border: none;
  color: var(--text-muted);
  cursor: pointer;
  font-size: 18px;
}
.close-btn:hover { color: var(--text-primary); }

.panel-body {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 26px;
  /* darker than the cards so each section stands out as a block */
  background: var(--bg-primary);
}

h3 {
  font-size: 11.5px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--accent);
  margin: 0 0 10px 4px;
}

/* Section title with a "?" hint next to it */
.section-title {
  display: flex;
  align-items: center;
  gap: 2px;
  margin: 0 0 10px 4px;
}
.section-title h3 { margin: 0; }

/* One framed card per section, rows separated inside it */
.card {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  overflow: hidden;
}

/* rows are SettingRow components (their own CSS); the card only drops the first separator */
.card > :global(.setting-row:first-child) { border-top: none; }
.bg-editor-wrap { padding: 2px 16px 6px; border-top: 1px solid var(--border); }
.bg-note {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
  font-size: 13px;
  color: var(--text-muted);
}
.bg-note.title { color: var(--text-primary); font-weight: 600; }
.bg-alpha { display: flex; align-items: center; gap: 8px; }
.bg-alpha-box { position: relative; display: inline-flex; }
.bg-alpha-steps {
  position: absolute;
  top: 1px;
  bottom: 1px;
  right: 1px;
  width: 18px;
  display: flex;
  flex-direction: column;
  border-left: 1px solid var(--border);
}
.bg-alpha-steps button {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: none;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}
.bg-alpha-steps button:first-child { border-radius: 0 3px 0 0; border-bottom: 1px solid var(--border); }
.bg-alpha-steps button:last-child { border-radius: 0 0 3px 0; }
.bg-alpha-steps button:hover:not(:disabled) { color: var(--text-primary); background: var(--bg-hover); }
.bg-alpha-steps button:disabled { opacity: 0.35; cursor: default; }
.bg-alpha-steps svg { width: 9px; height: 6px; }
.bg-alpha-num {
  padding-right: 22px !important;
  width: 52px;
  text-align: right;
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-primary);
  font-size: 12px;
  padding: 3px 5px;
  outline: none;
}
.bg-alpha-num:focus { border-color: var(--accent); }
.bg-alpha-unit { font-size: 11px; color: var(--text-muted); }

/* Interface tabs (v1.8.1 #163) */
.sub-tabs {
  position: relative;
  overflow: hidden; /* the pill's bounce never leaves the frame (focus outlines fit in the 5px padding) */
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 4px;
  padding: 5px;
  margin-bottom: 12px;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
}
.sub-tab {
  background: transparent;
  border: 1px solid transparent;
  border-radius: 7px;
  color: var(--text-secondary);
  font-size: 13px;
  font-weight: 600;
  padding: 9px 12px;
  cursor: pointer;
  transition: background 0.12s, color 0.12s;
}
.sub-tab:hover:not(.active) { background: var(--bg-hover); color: var(--text-primary); }
.sub-tab.active {
  background: transparent;
  border-color: transparent;
  color: #fff;
}
.sub-tab { position: relative; z-index: 1; }
/* The accent background of the active tab is one pill that slides from tab
   to tab (v1.8.2 #168): 3 equal columns, 5px padding, 4px gaps. It goes a
   little too far (cubic-bezier overshoot) and stretches on the way, like
   the other jelly animations. Off: jumps at once, like before. */
.sub-tab-pill {
  position: absolute;
  top: 5px;
  bottom: 5px;
  width: calc((100% - 18px) / 3);
  left: calc(5px + var(--tab-i) * ((100% - 18px) / 3 + 4px));
  background: var(--accent-bg);
  border-radius: 7px;
  transition: left 0.42s cubic-bezier(0.34, 1.2, 0.64, 1);
  pointer-events: none;
}
.sub-tab-pill.flip-a { animation: tab-pill-a 0.42s ease-out; }
.sub-tab-pill.flip-b { animation: tab-pill-b 0.42s ease-out; }
@keyframes tab-pill-a {
  0% { transform: scale(1, 1); }
  35% { transform: scale(1.08, 0.9); }
  70% { transform: scale(0.97, 1.04); }
  100% { transform: scale(1, 1); }
}
@keyframes tab-pill-b {
  0% { transform: scale(1, 1); }
  35% { transform: scale(1.08, 0.9); }
  70% { transform: scale(0.97, 1.04); }
  100% { transform: scale(1, 1); }
}
:global(html[data-no-anim]) .sub-tab-pill.flip-a,
:global(html[data-no-anim]) .sub-tab-pill.flip-b,
:global(html[data-no-anim]) .sub-tab-pill { transition: none; animation: none; }
.sub-tab:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
/* Two tabs (Backgrounds: home / connected) */
.sub-tabs.two { grid-template-columns: repeat(2, 1fr); }
.sub-tabs.two .sub-tab-pill {
  width: calc((100% - 14px) / 2);
  left: calc(5px + var(--tab-i) * ((100% - 14px) / 2 + 4px));
}

/* Window size: width × height px */
.size-inputs { display: flex; align-items: center; gap: 8px; }
.size-inputs input.size-input {
  width: 84px;
  text-align: center;
  -moz-appearance: textfield;
  -webkit-appearance: none;
}
.size-inputs input.size-input::-webkit-inner-spin-button,
.size-inputs input.size-input::-webkit-outer-spin-button { -webkit-appearance: none; margin: 0; }
.size-x, .size-unit { color: var(--text-muted, var(--text-secondary)); font-size: 12px; }

.toggle-group { display: flex; gap: 4px; position: relative; }

.toggle-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  background: var(--bg-button);
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--text-secondary);
  padding: 5px 14px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.12s;
}
.toggle-btn { position: relative; z-index: 1; }
/* The accent background of the active button is the sliding .toggle-pill
   (utils/motion.js slidingPill, v1.8.2 #168; its moving / no-trans / flip-*
   classes are set by the action, hence :global). */
.toggle-btn.active {
  background: transparent;
  border-color: transparent;
  color: white;
}
.toggle-group:global(.moving) .toggle-btn { background: transparent; border-color: transparent; }
.toggle-pill {
  position: absolute;
  z-index: 0;
  background: var(--accent-bg);
  border-radius: 5px;
  pointer-events: none;
  transition: left 0.42s cubic-bezier(0.34, 1.2, 0.64, 1), width 0.42s cubic-bezier(0.34, 1.2, 0.64, 1);
}
.toggle-pill:global(.no-trans) { transition: none; }
.toggle-pill:global(.flip-a) { animation: tab-pill-a 0.42s ease-out; }
.toggle-pill:global(.flip-b) { animation: tab-pill-b 0.42s ease-out; }
:global(html[data-no-anim]) .toggle-pill:global(.flip-a),
:global(html[data-no-anim]) .toggle-pill:global(.flip-b),
:global(html[data-no-anim]) .toggle-pill { transition: none; animation: none; }

/* ── Color row ── */
.color-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.color-swatch {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 2px solid var(--border);
  flex-shrink: 0;
}

.color-hex {
  font-size: 12px;
  color: var(--text-muted);
  font-family: monospace;
}

.color-pick-btn {
  display: flex;
  align-items: center;
  gap: 5px;
  background: var(--bg-button);
  border: 1px solid var(--border);
  border-radius: 5px;
  color: var(--text-secondary);
  padding: 4px 10px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.12s;
}
.color-pick-btn:hover { background: var(--bg-button-hover); color: var(--text-primary); }
.color-pick-btn svg { width: 13px; height: 13px; }

/* ── Number stepper ── */
.num-input {
  display: flex;
  align-items: stretch;
  height: 32px;
  box-sizing: border-box;
  border: 1px solid var(--border);
  border-radius: 4px;
  overflow: hidden;
  background: var(--bg-input);
}
.num-input:focus-within { border-color: var(--accent); }

/* .num-input input[type="number"] beats the generic input[type="number"] rule further down
   (same specificity before, so its own border, radius and padding won and
   the field sat as a smaller box inside the stepper). */
.num-input input[type="number"],
.num-input input.dec-input {
  width: 60px;
  height: auto;
  box-sizing: border-box;
  text-align: center;
  background: var(--bg-input);
  border: none;
  border-left: 1px solid var(--border);
  border-right: 1px solid var(--border);
  border-radius: 0;
  color: var(--text-primary);
  padding: 0 4px;
  margin: 0;
  font-size: 13px;
  outline: none;
  -moz-appearance: textfield;
  -webkit-appearance: none;
}
.num-input input[type="number"]:focus,
.num-input input.dec-input:focus { border-color: var(--border); }
.num-input input::-webkit-inner-spin-button,
.num-input input::-webkit-outer-spin-button { -webkit-appearance: none; margin: 0; }

.num-btn {
  background: var(--bg-button);
  border: none;
  color: var(--text-secondary);
  padding: 0 10px;
  height: auto;
  font-size: 16px;
  cursor: pointer;
  transition: background 0.1s, color 0.1s;
  user-select: none;
}
.num-btn:hover { background: var(--bg-button-hover); color: var(--text-primary); }
.num-btn:active { background: var(--accent-bg); color: white; }

/* ── Text / number inputs ── */
input[type="text"], input[type="number"] {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-primary);
  padding: 5px 8px;
  font-size: 13px;
  outline: none;
}
input:focus { border-color: var(--accent); }

.input-with-btn { display: flex; gap: 6px; flex: 1; }
.input-with-btn input { flex: 1; }
/* anchor of the locations list (PlacesList is absolute inside it) */
.dir-places { position: fixed; height: 0; z-index: 650; }

.browse-btn {
  background: var(--bg-button);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-secondary);
  padding: 5px 10px;
  cursor: pointer;
}

/* "Tester le bandeau" (Mises à jour, eye) and the search index book (opens its window
   on click, no hover text): same round button as "?", with an icon */
.test-banner-btn, .icon-help-btn { display: inline-flex; align-items: center; justify-content: center; }
.test-banner-btn svg, .icon-help-btn svg { width: 11px; height: 11px; }
.test-banner-btn:disabled { opacity: 0.5; cursor: default; }
.hint-tip {
  position: fixed;
  z-index: 600;
  max-width: 320px;
  background: var(--bg-secondary);
  border: 1px solid var(--accent);
  border-radius: 6px;
  box-shadow: 0 6px 24px rgba(0,0,0,0.35);
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--text-primary);
  white-space: pre-line;
  pointer-events: none;
}
.hint-tip.above { transform: translateY(-100%); }
.hint-tip.left { transform: translateX(-100%); }
.hint-tip.left.above { transform: translate(-100%, -100%); }
.cache-size { color: var(--text-muted); font-size: 12px; }
.browse-btn:disabled { opacity: 0.5; cursor: default; }

.current-size-row { display: flex; align-items: center; gap: 10px; }
.browse-btn:hover:not(:disabled) { background: var(--bg-button-hover); color: var(--accent); }

/* ── Notification sound row ── */
.sound-row { display: flex; align-items: center; gap: 8px; }

/* v1.8.1 - notification volume slider (accent fill up to the thumb) */
.volume-row { display: flex; align-items: center; gap: 10px; }
.volume-mute-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  padding: 0;
  background: none;
  border: 1px solid transparent;
  border-radius: 50%;
  color: var(--accent);
  cursor: pointer;
}
.volume-mute-btn svg { width: 16px; height: 16px; }
.volume-mute-btn:hover { background: var(--bg-hover); border-color: var(--border); }
.volume-mute-btn.muted { color: var(--danger); }
.volume-mute-btn.muted:hover { border-color: var(--danger); }
.volume-slider.muted { opacity: 0.45; }
.volume-slider {
  width: 160px;
  -webkit-appearance: none;
  appearance: none;
  height: 4px;
  border-radius: 2px;
  background: linear-gradient(to right, var(--accent) var(--pct), var(--border) var(--pct));
  outline: none;
  cursor: pointer;
}
.volume-slider::-webkit-slider-thumb {
  -webkit-appearance: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #fff;
  border: 2px solid var(--accent);
  box-shadow: 0 1px 4px rgba(0,0,0,0.3);
  cursor: pointer;
}
.volume-slider::-moz-range-thumb {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #fff;
  border: 2px solid var(--accent);
  cursor: pointer;
}
.volume-slider:focus-visible::-webkit-slider-thumb { box-shadow: 0 0 0 3px var(--accent-subtle); }
.volume-value {
  width: 58px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 3px;
  background: none;
  border: 1px solid transparent;
  border-radius: 4px;
  padding: 3px 6px;
  font-size: 13px;
  color: var(--text-secondary);
  font-variant-numeric: tabular-nums;
  cursor: text;
}
button.volume-value:hover { border-color: var(--border); background: var(--bg-input); color: var(--text-primary); }
.volume-value.editing { padding: 0; border: none; cursor: default; color: var(--text-secondary); }
.volume-value input.volume-input {
  width: 40px;
  padding: 3px 5px;
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.sound-row select {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-primary);
  padding: 5px 8px;
  font-size: 13px;
  outline: none;
  min-width: 130px;
}
.sound-row select:focus { border-color: var(--accent); }

.sound-test-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-button);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-secondary);
  width: 30px;
  height: 30px;
  flex-shrink: 0;
  cursor: pointer;
  transition: all 0.12s;
}
.sound-test-btn:hover:not(:disabled) { background: var(--bg-button-hover); color: var(--accent); }
.sound-test-btn:disabled { opacity: 0.5; cursor: default; }
.sound-remove-btn:hover:not(:disabled) { color: var(--danger); }
.sound-test-btn svg { width: 15px; height: 15px; }
/* scissors: a section of the custom sound is chosen */
.sound-test-btn.has-seg { color: var(--accent); }

/* ── Date format ── */
.date-select {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-primary);
  padding: 5px 8px;
  font-size: 13px;
  outline: none;
  min-width: 200px;
}
.date-select:focus { border-color: var(--accent); }

.date-custom { display: flex; align-items: center; gap: 8px; }
.date-custom input { width: 200px; font-family: monospace; }

.info-btn {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: var(--bg-button);
  color: var(--text-secondary);
  font: italic 700 12px/1 Georgia, serif;
  cursor: help;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  flex-shrink: 0;
}
.info-btn:hover, .info-btn:focus-visible { color: var(--accent); border-color: var(--accent); outline: none; }

.date-preview {
  font-size: 12px;
  color: var(--text-muted);
  text-align: right;
  padding: 0 16px 10px;
  margin-top: -4px;
}
.date-preview strong { color: var(--accent); font-weight: 600; }

.date-tip {
  position: fixed;
  transform: translateX(-100%);
  z-index: 600;
  background: var(--bg-secondary);
  border: 1px solid var(--accent);
  border-radius: 6px;
  box-shadow: 0 6px 24px rgba(0,0,0,0.35);
  padding: 10px 12px;
  font-size: 12px;
  color: var(--text-primary);
  pointer-events: none;
  min-width: 260px;
}
.date-tip.above { transform: translate(-100%, -100%); }
.date-tip-title { font-weight: 700; color: var(--accent); margin-bottom: 8px; }
.date-tip-grid {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 3px 14px;
}
.date-tip code { font-family: monospace; color: var(--accent); }
.date-tip-example {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--border-subtle);
  color: var(--text-secondary);
}



.panel-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  padding: 14px 20px;
  border-top: 1px solid var(--border);
  flex-shrink: 0;
}

.version-badge { font-size: 12px; color: var(--accent); background: none; border: none; padding: 0; font-family: inherit; cursor: pointer; }
.version-badge:hover:not(:disabled) { text-decoration: underline; }

.footer-spacer { flex: 1; }

.io-icon-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  background: transparent;
  border: 1px solid var(--border);
  border-radius: 50%;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 0;
  transition: background 0.12s, color 0.12s, border-color 0.12s;
}
.io-icon-btn:hover { background: var(--bg-button-hover); color: var(--accent); border-color: var(--accent); }
.io-icon-btn svg { width: 15px; height: 15px; }

/* ── Security (v1.8.1) ── */
.master-actions, .autolock-inputs { display: flex; align-items: center; gap: 8px; }
.master-on {
  font-size: 11px;
  font-weight: 600;
  color: var(--success);
  border: 1px solid var(--success);
  border-radius: 10px;
  padding: 1px 8px;
  margin-left: 4px;
}
.browse-btn:disabled { opacity: 0.5; cursor: default; }
.browse-btn.danger-outline { color: var(--danger); border-color: var(--danger); }
.browse-btn.danger-outline:hover { background: var(--danger); color: white; }
.lock-now-btn { display: flex; align-items: center; gap: 6px; }
.lock-now-btn svg { width: 13px; height: 13px; }
.autolock-unit { width: auto; }
.setting-note {
  font-size: 12px;
  color: var(--warning, var(--text-secondary));
  padding: 0 16px 10px;
}

.saved-msg { font-size: 13px; color: var(--success); }

/* ── Light theme warning ── */
.flash-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 700;
}
.flash-box {
  background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box,
              var(--accent-gradient) border-box;
  border: 2px solid transparent;
  border-radius: 10px;
  padding: 22px 26px;
  width: 400px;
  max-width: 95vw;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  text-align: center;
  box-shadow: 0 16px 48px rgba(0,0,0,0.5);
}
.flash-icon { font-size: 34px; line-height: 1; }
.flash-title { font-size: 16px; font-weight: 700; color: var(--text-primary); }
.flash-msg { font-size: 13px; color: var(--text-secondary); white-space: pre-line; }
.flash-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
  margin-top: 6px;
}
.flash-yes, .flash-no {
  width: 100%;
  border-radius: 6px;
  padding: 8px 14px;
  font-size: 13px;
  cursor: pointer;
}
.flash-no {
  background: var(--accent-bg) border-box;
  border: 1px solid transparent;
  color: white;
  font-weight: 600;
}
.flash-no:hover { background: var(--accent-hover-bg) border-box; }
.flash-yes {
  background: var(--bg-button);
  border: 1px solid var(--border);
  color: var(--text-secondary);
}
.flash-yes:hover { background: var(--bg-button-hover); color: var(--text-primary); }
/* Small variant ("Clear cache" confirmation): narrower, buttons side by side */
.flash-box.small { width: 340px; padding: 18px 22px; }
.flash-actions.row { flex-direction: row; }
.flash-yes.danger { color: var(--danger); border-color: var(--danger); }
.flash-yes.danger:hover { background: var(--danger); color: white; }

.btn-primary {
  background: var(--accent-bg);
  border: none;
  border-radius: 5px;
  color: white;
  padding: 8px 20px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}
.btn-primary:hover { background: var(--accent-hover-bg); }

/* ── Accent gradient mode ── */
:global(html[data-accent-gradient]) h3,
:global(html[data-accent-gradient]) .version-badge,
:global(html[data-accent-gradient]) .date-preview strong,
:global(html[data-accent-gradient]) .date-tip-title,
:global(html[data-accent-gradient]) .date-tip code {
  background: var(--accent-gradient);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}
/* block elements: shrink to the text so the whole gradient shows on it */
:global(html[data-accent-gradient]) h3,
:global(html[data-accent-gradient]) .date-tip-title { width: fit-content; }
:global(html[data-accent-gradient]) .date-tip {
  border-color: transparent;
  background: linear-gradient(var(--bg-frame), var(--bg-frame)) padding-box, var(--accent-gradient) border-box;
}
</style>
