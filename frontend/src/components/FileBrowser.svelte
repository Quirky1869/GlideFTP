<script>
  import { tick, onDestroy } from 'svelte';
  import { get } from 'svelte/store';
  import { t, locale } from '../i18n/index.js';
  import { formatBytes } from '../stores/transfers.js';
  import { settings } from '../stores/settings.js';
  import { QueueUpload, QueueDownload, QueueUploadResume, QueueDownloadResume, QueueUploadDir, QueueDownloadDir, LocalListDir, RemoteListDir, ExpandLocalPath, GetLocalPlaces, LocalCreateFile, RemoteCreateFile, DirSize, CancelDirSizes } from '../../wailsjs/go/main/App.js';
  import { EventsOn } from '../../wailsjs/runtime/runtime.js';
  import { queueVisible } from '../stores/transfers.js';
  import { trapFocus } from '../utils/focusTrap.js';
  import { formatDateWith } from '../utils/dateFormat.js';
  import { selectBaseName } from '../utils/selectBaseName.js';
  import { openEntry } from '../stores/openfile.js';
  import {
    clipboard, localCopy, remoteCopy, remoteCopyDir,
    localRename, remoteRename, refreshLocal, refreshRemote, localPath, remotePath,
    activeConnectionConfig,
  } from '../stores/connection.js';
  import { favorites, favKey, isFavorite, addFavorites, removeFavorites } from '../stores/favorites.js';
  import { syncBrowsing, toggleSyncBrowsing, planSync } from '../stores/syncBrowse.js';
  import { compareMode, toggleCompare, alignedScroll } from '../stores/compare.js';
  import { compareEntries, alignEntries } from '../utils/compare.js';
  import { compareNames } from '../utils/sortNames.js';
  import SendDiffModal from './SendDiffModal.svelte';
  import PlacesList from './PlacesList.svelte';

  export let side = 'local';
  export let path = '';
  export let entries = [];
  export let selected = [];
  export let onNavigate = async (_path) => {};
  export let onNavigateUp = async () => {};
  export let onRefresh = async () => {};
  export let onMkDir = async (_path) => {};
  export let onDelete = async (_path) => {};
  export let onRename = async (_old, _new) => {};
  export let onSearch = async (_path, _query, _recursive) => [];
  export let onCancelSearch = () => {};
  export let otherPath = '';
  export let otherEntries = [];

  let refreshing = false;

  async function handleRefresh() {
    if (refreshing) return;
    refreshing = true;
    resetDirSizes();
    if (treeMode) {
      await Promise.all([enterTreeMode(), new Promise(r => setTimeout(r, 500))]);
    } else {
      await Promise.all([onRefresh(), new Promise(r => setTimeout(r, 500))]);
    }
    refreshing = false;
  }

  let renamingEntry = null;
  let renameValue = '';
  let newFolderMode = false;
  let newFolderName = '';
  let contextMenu = null;
  let contextEntry = null;
  let contextIsEmpty = false;
  let contextFromSearch = false; // right-click on a search result: extra "go to" / "copy path" entries
  let contextFavorite = null; // right-click on a row of the favourites block
  let dragOver = false;
  let rowDragOverPath = null; // path of the folder row currently hovered during drag
  let pasteMsg = null; // { text, kind } - kind 'ok' green, 'warn' orange (failed paste / path copy), 'error' red
  let panelEl;
  let fileListEl;

  // ── Copy / Cut / Paste ────────────────────────────────────────────────────

  $: parentPath = (() => {
    const parts = path.replace(/\/+$/, '').split('/').filter(Boolean);
    parts.pop();
    return '/' + parts.join('/') || '/';
  })();

  function cutEntries(ents) {
    if (!ents || ents.length === 0) return;
    clipboard.set({ entries: ents.map(e => ({ path: e.path, name: e.name, isDir: e.isDir })), operation: 'cut', side });
    showClipboardMsg(ents, 'cut');
  }

  function copyEntries(ents) {
    if (!ents || ents.length === 0) return;
    clipboard.set({ entries: ents.map(e => ({ path: e.path, name: e.name, isDir: e.isDir })), operation: 'copy', side });
    showClipboardMsg(ents, 'copy');
  }

  // "file.txt" copied / 3 items cut - confirms Ctrl+C/X and the context menu,
  // which otherwise give no visual feedback until the paste.
  function showClipboardMsg(ents, operation) {
    const key = operation === 'cut' ? 'clipboardCut' : 'clipboardCopied';
    const text = ents.length === 1
      ? $t(key + 'One').replace('{name}', ents[0].name)
      : $t(key + 'Many').replace('{n}', ents.length);
    showPasteMsg(text, 'ok');
  }

  // One shared timer: a new message restarts the 4s countdown instead of
  // being erased early by the previous message's pending timeout.
  let pasteMsgTimer = null;
  function showPasteMsg(text, kind) {
    pasteMsg = { text, kind };
    clearTimeout(pasteMsgTimer);
    pasteMsgTimer = setTimeout(() => { pasteMsg = null; }, 4000);
  }

  // A folder that can't be listed (permission denied, removed...) used to fail
  // silently: the error now shows in the red bar. Returns false on failure.
  // jump: typed path, favourite, search result - turns synchronized browsing
  // off (no clear match on the other side).
  async function navigate(p, { jump = false } = {}) {
    const plan = await planSync(side, path, p, { jump });
    if (!plan) return false; // missing-folder dialog cancelled: stay here
    try {
      await onNavigate(p);
    } catch (e) {
      showOpenDirError(p, e);
      return false;
    }
    await followSync(plan);
    return true;
  }

  async function navigateUp() {
    const plan = await planSync(side, path, null, { up: 1 });
    if (!plan) return;
    try {
      await onNavigateUp();
    } catch (e) {
      showOpenDirError(parentPath, e);
      return;
    }
    await followSync(plan);
  }

  // Synchronized browsing: the other panel's matching step, after this one
  // moved. A failure turns the sync off and says why.
  async function followSync(plan) {
    if (plan.notice) showPasteMsg($t(plan.notice), 'ok');
    if (!plan.follow) return;
    try {
      await plan.follow();
    } catch (e) {
      syncBrowsing.set(false);
      showPasteMsg($t('syncFollowFailed').replace('{error}', e?.message || String(e)), 'error');
    }
  }

  function showOpenDirError(p, e) {
    const text = $t('openDirFailed')
      .replace('{name}', folderBaseName(p))
      .replace('{error}', e?.message || String(e));
    showPasteMsg(text, 'error');
  }

  // Returns a unique name like "file (copie).txt", "file (copie 1).txt", etc.
  // usedNames is a Set of names already taken (updated in-place as names are reserved).
  function uniqueCopyName(name, usedNames) {
    const dotIdx = name.indexOf('.', name.startsWith('.') ? 1 : 0);
    const base = dotIdx > 0 ? name.slice(0, dotIdx) : name;
    const ext  = dotIdx > 0 ? name.slice(dotIdx)    : '';
    const candidates = [`${base} (copie)${ext}`,
      ...[...Array(100).keys()].map(i => `${base} (copie ${i + 1})${ext}`)];
    const chosen = candidates.find(c => !usedNames.has(c));
    usedNames.add(chosen);
    return chosen;
  }

  async function pasteToFolder(destFolder) {
    const cb = $clipboard;
    if (!cb || cb.side !== side) return;
    pasteMsg = null;

    // Track names present in current dir + names generated during this batch.
    const usedNames = new Set(entries.map(e => e.name));

    // Progressive refresh: first at 1s, then every 4s while the operation runs
    let progressTimer = setTimeout(async () => {
      await onRefresh();
      progressTimer = setInterval(() => onRefresh(), 4000);
    }, 1000);
    const stopProgress = () => { clearTimeout(progressTimer); clearInterval(progressTimer); };

    try {
      for (const entry of cb.entries) {
        const base = destFolder.replace(/\/?$/, '/');
        // Same-location paste: generate a "(copie)" name instead of skipping.
        const sameLocation = entry.path === base + entry.name;
        const destName = sameLocation ? uniqueCopyName(entry.name, usedNames) : entry.name;
        const dest = base + destName;
        if (cb.operation === 'cut') {
          await onRename(entry.path, dest);
        } else if (side === 'local') {
          await localCopy(entry.path, dest);
        } else {
          if (entry.isDir) await remoteCopyDir(entry.path, dest);
          else await remoteCopy(entry.path, dest);
        }
      }
      if (cb.operation === 'cut') clipboard.set(null);
      stopProgress();
      await onRefresh();
      if (treeMode) {
        if (cb.operation === 'cut') treeRemoveEntries(cb.entries);
        await treeRefreshDir(destFolder);
      }
      showPasteMsg($t(cb.operation === 'cut' ? 'cutDone' : 'copyDone'), 'ok');
    } catch (e) {
      stopProgress();
      await onRefresh();
      if (treeMode) await treeRefreshDir(destFolder);
      showPasteMsg(e?.message || String(e), 'warn');
    }
  }

  // ── Intra-panel drag-and-drop ─────────────────────────────────────────────

  function handleRowDragOver(e, folderPath) {
    e.preventDefault();
    e.stopPropagation();
    rowDragOverPath = folderPath;
  }

  function handleRowDragLeave(e) {
    if (!e.currentTarget.contains(e.relatedTarget)) rowDragOverPath = null;
  }

  async function handleDropOnFolder(e, destFolder) {
    e.preventDefault();
    e.stopPropagation();
    rowDragOverPath = null;
    dragOver = false;
    const raw = e.dataTransfer.getData('application/glideftp');
    if (!raw) return;
    try {
      const { entries: dragged, fromSide } = JSON.parse(raw);
      if (fromSide === side) {
        // Same-panel: move into destFolder
        for (const { path: srcPath, name } of dragged) {
          const dest = destFolder.replace(/\/?$/, '/') + name;
          if (srcPath !== dest) await onRename(srcPath, dest);
        }
        if (treeMode) {
          treeRemoveEntries(dragged);
          await treeRefreshDir(destFolder);
        } else {
          await onRefresh();
        }
      } else {
        // Cross-panel: transfer to this specific folder
        await dropTransfer(dragged, destFolder);
      }
    } catch {}
  }

  // ── Delete confirmation ───────────────────────────────────────────────────

  let confirmDeleteEntries = null; // array when confirmation pending
  let deleteError = '';
  // { done, total } while doDeleteAll runs: the dialog shows the progress and
  // ignores clicks/keys, so a slow server can't start a second run in parallel
  let deleting = null;

  function handleDelete(entries) {
    closeContext();
    if (deleting || !entries || entries.length === 0) return;
    if ($settings?.confirmOnDelete) {
      confirmDeleteEntries = entries;
    } else {
      doDeleteAll(entries);
    }
  }

  // ── Hold Delete to delete (v1.8.1 #162, setting holdToDelete) ──
  // Pressing Delete fills a red bar on the selected rows; at the end of
  // holdToDeleteSeconds they are deleted without the dialog. Released
  // earlier = the normal Delete (dialog, or direct delete when "Confirm
  // before deleting" is off). Escape, another key, a click or the window
  // losing the focus cancel without deleting.
  let holdDelete = null; // { entries, paths: Set, timer }
  let holdRelease = null; // keyup → short press, slightly delayed (see onHoldKeyup)
  $: holdPaths = holdDelete?.paths;
  $: holdMs = Math.round(Math.min(3, Math.max(1, Number($settings?.holdToDeleteSeconds) || 2)) * 1000);

  function startHoldDelete(entries) {
    stopHoldDelete();
    holdDelete = {
      entries,
      paths: new Set(entries.map(e => e.path)),
      timer: setTimeout(finishHoldDelete, holdMs),
    };
    window.addEventListener('keyup', onHoldKeyup, true);
    window.addEventListener('mousedown', cancelHoldDelete, true);
    window.addEventListener('blur', cancelHoldDelete);
  }

  // Removes the bar and the listeners, returns the hold that was running.
  function stopHoldDelete() {
    const h = holdDelete;
    if (h) clearTimeout(h.timer);
    clearTimeout(holdRelease);
    holdRelease = null;
    holdDelete = null;
    window.removeEventListener('keyup', onHoldKeyup, true);
    window.removeEventListener('mousedown', cancelHoldDelete, true);
    window.removeEventListener('blur', cancelHoldDelete);
    return h;
  }

  function cancelHoldDelete() { stopHoldDelete(); }

  // Some systems send a key release between auto-repeats: wait a moment, a
  // repeated keydown (handlePanelKeydown) cancels this short press.
  function onHoldKeyup(e) {
    if (e.key !== 'Delete' || !holdDelete) return;
    clearTimeout(holdRelease);
    holdRelease = setTimeout(() => {
      const h = stopHoldDelete();
      if (h) handleDelete(h.entries);
    }, 40);
  }

  function finishHoldDelete() {
    const h = stopHoldDelete();
    if (h && !deleting && !confirmDeleteEntries) doDeleteAll(h.entries);
  }

  onDestroy(stopHoldDelete);

  function cancelDelete() {
    if (deleting) return;
    confirmDeleteEntries = null;
    panelEl?.focus({ preventScroll: true }); // the focused dialog button is gone
  }

  // Focus "Supprimer" when the dialog opens: keys go to the dialog (Enter
  // confirms, Escape cancels) instead of the panel behind it, which kept the
  // focus before and still reacted to Enter/Delete/arrows.
  function focusOnOpen(node) {
    requestAnimationFrame(() => node.focus());
  }

  async function doDeleteAll(entries) {
    if (deleting) return;
    deleting = { done: 0, total: entries.length };
    deleteError = '';
    let lastError = null;
    try {
      for (const entry of entries) {
        try {
          await onDelete(entry.path);
        } catch (e) {
          lastError = `${entry.name} : ${e?.message || e?.toString() || 'Delete failed'}`;
        }
        deleting = { ...deleting, done: deleting.done + 1 };
      }
    } finally {
      // Close as soon as the deletes are done, before the (possibly slow) refresh
      confirmDeleteEntries = null;
      deleting = null;
      panelEl?.focus({ preventScroll: true });
    }
    selected = [];
    if (lastError) {
      deleteError = lastError;
      setTimeout(() => { deleteError = ''; }, 4000);
    }
    if (showSearchResults) {
      await refreshAfterSearchMutation();
    } else if (treeMode) {
      treeRemoveEntries(entries);
      treeSelected = null;
    } else {
      await onRefresh();
    }
  }

  // ── Editable path bar ─────────────────────────────────────────────────────

  let editingPath = false;
  let editPathValue = '';
  let pathSuggestions = [];
  let highlightedSugg = -1;
  let suggDebounce = null;
  // Local side (v1.8.1 #161): usual locations listed as soon as the bar is
  // clicked, until something is typed (then the folder autocomplete).
  let places = [];
  let showPlaces = false;

  function startEditPath() {
    editPathValue = path;
    editingPath = true;
    pathSuggestions = [];
    highlightedSugg = -1;
    showPlaces = false;
    if (side === 'local') {
      GetLocalPlaces()
        .then(list => {
          places = list || [];
          if (editingPath && editPathValue === path) showPlaces = places.length > 0;
        })
        .catch(() => {});
    }
  }

  function pickPlace(p) {
    editingPath = false;
    showPlaces = false;
    pathSuggestions = [];
    if (p.path !== path) navigate(p.path, { jump: true });
  }

  async function confirmEditPath() {
    editingPath = false;
    showPlaces = false;
    pathSuggestions = [];
    if (editPathValue && editPathValue !== path) {
      // Only the local side has real environment variables/~ to resolve -
      // a remote path like "$logs" or "%DATA%" is a literal server directory name.
      const target = side === 'local' ? await ExpandLocalPath(editPathValue) : editPathValue;
      await navigate(target, { jump: true });
    }
  }

  function handlePathKeydown(e) {
    if (showPlaces) {
      if (e.key === 'ArrowDown') { e.preventDefault(); highlightedSugg = Math.min(highlightedSugg + 1, places.length - 1); return; }
      if (e.key === 'ArrowUp') { e.preventDefault(); highlightedSugg = Math.max(highlightedSugg - 1, -1); return; }
      if (e.key === 'Enter' && highlightedSugg >= 0 && places[highlightedSugg]) { e.preventDefault(); pickPlace(places[highlightedSugg]); return; }
    }
    if (e.key === 'ArrowDown') {
      highlightedSugg = Math.min(highlightedSugg + 1, pathSuggestions.length - 1);
      e.preventDefault();
    } else if (e.key === 'ArrowUp') {
      highlightedSugg = Math.max(highlightedSugg - 1, -1);
      e.preventDefault();
    } else if (e.key === 'Enter') {
      e.preventDefault();
      if (highlightedSugg >= 0 && pathSuggestions[highlightedSugg]) {
        editPathValue = pathSuggestions[highlightedSugg];
        pathSuggestions = [];
        highlightedSugg = -1;
      } else {
        confirmEditPath();
      }
    } else if (e.key === 'Escape') {
      editingPath = false;
      showPlaces = false;
      pathSuggestions = [];
    }
  }

  function onPathInput(value) {
    clearTimeout(suggDebounce);
    highlightedSugg = -1;
    // Typing replaces the list of locations by the folder autocomplete; an
    // emptied field shows the locations again.
    showPlaces = side === 'local' && !value && places.length > 0;
    suggDebounce = setTimeout(() => fetchSuggestions(value), 350);
  }

  async function fetchSuggestions(value) {
    if (!value || value.length < 2) { pathSuggestions = []; return; }
    // "/" or, for Windows local paths, "\\" (C:\Users\mi → list C:\Users)
    const lastSepIdx = Math.max(value.lastIndexOf('/'), value.lastIndexOf('\\'));
    if (lastSepIdx < 0) { pathSuggestions = []; return; }
    let parentDir = lastSepIdx === 0 ? '/' : value.substring(0, lastSepIdx);
    if (/^[A-Za-z]:$/.test(parentDir)) parentDir += '\\'; // drive root
    const prefix = value.substring(lastSepIdx + 1).toLowerCase();
    try {
      const list = side === 'local' ? await LocalListDir(parentDir) : await RemoteListDir(parentDir);
      pathSuggestions = (list || [])
        .filter(e => e.isDir && e.name.toLowerCase().startsWith(prefix))
        .map(e => e.path)
        .slice(0, 8);
    } catch {
      pathSuggestions = [];
    }
  }

  function selectSuggestion(s) {
    editPathValue = s;
    pathSuggestions = [];
    highlightedSugg = -1;
  }

  // ── Sort ──────────────────────────────────────────────────────────────────

  let sortKey = 'name';
  let sortDir = 'asc';

  // Panel comparison (v1.8.0 point 5, Ctrl+O): path → { kind, here, there }
  // for the entries that differ from the other panel's (list view only).
  // A Windows folder on either side compares names case-insensitively.
  $: cmpMarks = $compareMode && !treeMode
    ? compareEntries(entries, otherEntries, $settings?.compareBy === 'date' ? 'date' : 'size',
        /^[A-Za-z]:/.test(path) || /^[A-Za-z]:/.test(otherPath || ''))
    : null;
  // "Hide identical files": folders always stay, to keep browsing.
  $: cmpHide = !!cmpMarks && !!$settings?.compareHideIdentical;

  // "Align the rows of both panels" (FileZilla): every name of both sides,
  // with gaps where it is missing here, in the same order in both panels
  // (by name, whatever the column sort), and the two lists scroll together.
  $: cmpCaseInsensitive = /^[A-Za-z]:/.test(path) || /^[A-Za-z]:/.test(otherPath || '');
  $: alignRows = cmpMarks && $settings?.compareAlign && !showSearchResults
    ? alignEntries(entries, otherEntries, cmpMarks,
        compareEntries(otherEntries, entries, $settings?.compareBy === 'date' ? 'date' : 'size', cmpCaseInsensitive),
        cmpHide, cmpCaseInsensitive, (a, b) => compareNames(a, b, strictSort))
    : null;

  function onListScroll() {
    if (alignRows && fileListEl) alignedScroll.set({ side, top: fileListEl.scrollTop });
  }
  $: if (alignRows && fileListEl && $alignedScroll.side && $alignedScroll.side !== side
         && Math.abs(fileListEl.scrollTop - $alignedScroll.top) > 1) {
    fileListEl.scrollTop = $alignedScroll.top;
  }

  // Reason of a row's colour, for its tooltip.
  function cmpTitle(mark, t, fmt, loc) {
    if (!mark) return null;
    if (mark.kind === 'only') return t('cmpOnlyHere');
    if (mark.kind === 'newer') {
      return t('cmpNewer').replace('{here}', formatDate(mark.here, fmt, loc)).replace('{there}', formatDate(mark.there, fmt, loc));
    }
    return t(side === 'local' ? 'cmpSizeLocal' : 'cmpSizeRemote')
      .replace('{here}', formatBytes(mark.here)).replace('{there}', formatBytes(mark.there));
  }

  // "Envoyer les différences": every entry of this folder marked by the
  // comparison (even the hidden identical ones aside, the marks cover them
  // all), folders first, then checked one by one in SendDiffModal and sent
  // through transferEntries. null = dialog closed.
  let sendDiffItems = null;
  $: diffCount = cmpMarks ? entries.filter(e => cmpMarks.has(e.path)).length : 0;
  $: if (!cmpMarks) sendDiffItems = null;

  function openSendDiff() {
    closeContext();
    if (!cmpMarks || !diffCount) return;
    sendDiffItems = entries
      .filter(e => cmpMarks.has(e.path))
      .sort((a, b) => (b.isDir - a.isDir) || compareNames(a.name, b.name, strictSort))
      .map(e => {
        const mark = cmpMarks.get(e.path);
        return { entry: e, mark, title: cmpTitle(mark, $t, dateFormat, $locale) };
      });
  }

  function sendDiff(list) {
    sendDiffItems = null;
    transferEntries(list);
  }

  // "Sort names like FileZilla" setting (case-sensitive, upper case first).
  $: strictSort = !!$settings?.caseSensitiveSort;

  $: sortedEntries = (() => {
    // Aligned comparison: same order as the rows shown (gaps left out), so
    // the keyboard moves through the rows as they appear.
    if (alignRows) return alignRows.filter(r => !r.gap);
    const shown = cmpHide ? entries.filter(e => e.isDir || cmpMarks.has(e.path)) : entries;
    const dirs = shown.filter(e => e.isDir);
    const files = shown.filter(e => !e.isDir);
    const cmp = (a, b) => {
      let v = 0;
      if (sortKey === 'name') v = compareNames(a.name, b.name, strictSort);
      else if (sortKey === 'size') v = (a.size || 0) - (b.size || 0);
      else if (sortKey === 'date') v = (new Date(a.modTime || 0)) - (new Date(b.modTime || 0));
      return sortDir === 'asc' ? v : -v;
    };
    return [...dirs.sort(cmp), ...files.sort(cmp)];
  })();

  function toggleSort(key) {
    if (resizingCol) return; // mouseup of a column resize also fires a click on the header
    if (sortKey === key) sortDir = sortDir === 'asc' ? 'desc' : 'asc';
    else { sortKey = key; sortDir = 'asc'; }
  }

  $: dateFormat = $settings?.dateFormat;
  // Size the Date column to the configured format, measured on a wide sample
  // date (longest month name, 2-digit everything) - 130px stays the minimum.
  $: dateColWidth = Math.max(130, Math.ceil(formatDateWith(new Date(2026, 8, 28, 23, 59, 59), dateFormat, $locale).length * 7.2) + 12);

  // ── Resizable columns ─────────────────────────────────────────────────────
  // Widths in px per panel side, null = default (Name fills the space, Size 80px,
  // Date sized from the date format). Dragging the divider at a header cell's right
  // edge resizes that column, double-clicking it fits the column to its content.

  const COL_MIN = { name: 80, size: 45, date: 60 };
  const colStorageKey = `glideftp_col_widths_${side}`;
  let colW = loadColWidths();
  let resizingCol = null;

  function loadColWidths() {
    try {
      const saved = JSON.parse(localStorage.getItem(colStorageKey) || 'null');
      if (saved && typeof saved === 'object') return { name: saved.name ?? null, size: saved.size ?? null, date: saved.date ?? null };
    } catch {}
    return { name: null, size: null, date: null };
  }

  function setColWidth(col, w) {
    colW = { ...colW, [col]: Math.max(COL_MIN[col], Math.round(w)) };
    try { localStorage.setItem(colStorageKey, JSON.stringify(colW)); } catch {}
  }

  function startColResize(e, col) {
    if (e.button !== 0) return;
    e.preventDefault();
    e.stopPropagation();
    const cell = e.currentTarget.parentElement;
    const startX = e.clientX;
    const startW = cell.getBoundingClientRect().width;
    resizingCol = col;
    document.body.style.cursor = 'col-resize';
    const onMove = (ev) => setColWidth(col, startW + ev.clientX - startX);
    const onUp = () => {
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('mouseup', onUp);
      document.body.style.cursor = '';
      setTimeout(() => { resizingCol = null; }, 0); // after the click that follows mouseup
    };
    window.addEventListener('mousemove', onMove);
    window.addEventListener('mouseup', onUp);
  }

  let measureCtx;
  const fontCache = new Map();
  function textWidth(el, text) {
    measureCtx ??= document.createElement('canvas').getContext('2d');
    const key = el.className + (el.closest('.is-dir') ? ' dir' : '');
    if (!fontCache.has(key)) fontCache.set(key, getComputedStyle(el).font);
    measureCtx.font = fontCache.get(key);
    return measureCtx.measureText(text).width;
  }

  // Fits a column to the widest value currently listed (header label included)
  function autoFitColumn(col) {
    if (!fileListEl) return;
    fontCache.clear();
    let max = 0;
    const header = fileListEl.querySelector(`.file-list-header .col-${col}`);
    if (header) max = textWidth(header, header.textContent.trim()) + 16; // + sort arrow
    if (col === 'name') {
      for (const nameCell of fileListEl.querySelectorAll('.file-row .col-name')) {
        let w = 0;
        for (const child of nameCell.children) {
          if (child.tagName === 'INPUT') { w += child.getBoundingClientRect().width; continue; }
          const cs = getComputedStyle(child);
          w += textWidth(child, child.textContent.trim()) + parseFloat(cs.marginLeft) + parseFloat(cs.marginRight)
            + parseFloat(cs.paddingLeft) + parseFloat(cs.paddingRight);
        }
        max = Math.max(max, w);
      }
    } else {
      for (const cell of fileListEl.querySelectorAll(`.file-row .col-${col}`)) {
        max = Math.max(max, textWidth(cell, cell.textContent.trim()));
      }
    }
    setColWidth(col, Math.ceil(max) + 6);
  }

  // dateFormat/$locale passed in so Svelte re-renders the column when they change
  function formatDate(dateStr, fmt, loc) {
    if (!dateStr) return '';
    return formatDateWith(dateStr, fmt, loc);
  }

  // ── Selection ─────────────────────────────────────────────────────────────

  function handleClick(e, entry) {
    parentFocused = false;
    if (renamingEntry && renamingEntry.path !== entry.path) cancelRename();
    if (e.ctrlKey || e.metaKey) {
      selected = selected.some(s => s.path === entry.path)
        ? selected.filter(s => s.path !== entry.path)
        : [...selected, entry];
    } else if (e.shiftKey && selected.length > 0) {
      const all = showSearchResults ? sortedSearchResults : sortedEntries;
      const lastPath = selected[selected.length - 1].path;
      const li = all.findIndex(e => e.path === lastPath);
      const ci = all.findIndex(e => e.path === entry.path);
      const [s, en_] = [Math.min(li, ci), Math.max(li, ci)];
      selected = all.slice(s, en_ + 1);
      window.getSelection()?.removeAllRanges();
    } else {
      selected = [entry];
    }
    panelEl?.focus({ preventScroll: true });
  }

  function handleDblClick(entry) {
    if (entry.isDir) navigate(entry.path);
  }

  // ── Rubber-band selection ─────────────────────────────────────────────────

  let rubberBand = null;

  function handleListMouseDown(e) {
    if (e.button !== 0) return;
    // Shift+click extends the native text selection from the last click
    // (WebKit-GTK ignores user-select here) - block it, rows are selected by handleClick
    if (e.shiftKey && !e.target.closest('input')) e.preventDefault();
    if (e.target.closest('.file-row')) return;
    if (e.target.closest('.file-list-header')) return;
    if (renamingEntry) cancelRename();

    const startX = e.clientX;
    const startY = e.clientY;
    let dragging = false;

    const onMove = (ev) => {
      if (!dragging) {
        const dx = ev.clientX - startX;
        const dy = ev.clientY - startY;
        if (Math.sqrt(dx * dx + dy * dy) > 5) {
          dragging = true;
          selected = [];
        }
      }
      if (dragging) {
        rubberBand = { x1: startX, y1: startY, x2: ev.clientX, y2: ev.clientY };
        updateRubberBandSelection();
      }
    };
    const onUp = () => {
      if (!dragging) selected = [];
      rubberBand = null;
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('mouseup', onUp);
      // Rubber-band selection never focuses the panel the way a row click
      // does (handleClick) - without this, Delete/F2/arrow keys silently
      // do nothing right after a drag-select.
      panelEl?.focus({ preventScroll: true });
    };
    window.addEventListener('mousemove', onMove);
    window.addEventListener('mouseup', onUp);
    e.preventDefault();
  }

  function updateRubberBandSelection() {
    if (!rubberBand || !fileListEl) return;
    const { x1, y1, x2, y2 } = rubberBand;
    const left = Math.min(x1, x2);
    const right = Math.max(x1, x2);
    const top = Math.min(y1, y2);
    const bottom = Math.max(y1, y2);
    const rows = fileListEl.querySelectorAll('.file-row:not(.parent-row)');
    const source = showSearchResults ? sortedSearchResults : sortedEntries;
    const newSelected = [];
    rows.forEach((row, idx) => {
      const rect = row.getBoundingClientRect();
      if (rect.left < right && rect.right > left && rect.top < bottom && rect.bottom > top) {
        if (source[idx]) newSelected.push(source[idx]);
      }
    });
    selected = newSelected;
  }

  // ── Context menu ──────────────────────────────────────────────────────────

  function handleFileContextMenu(e, entry, fromSearch = false) {
    e.preventDefault();
    contextEntry = entry;
    contextIsEmpty = false;
    contextFromSearch = fromSearch;
    contextFavorite = null;
    contextMenu = { x: e.clientX, y: e.clientY };
    if (!selected.some(s => s.path === entry.path)) selected = [entry];
  }

  function handleBrowserContextMenu(e) {
    e.preventDefault();
    contextEntry = null;
    contextIsEmpty = true;
    contextFromSearch = false;
    contextFavorite = null;
    contextMenu = { x: e.clientX, y: e.clientY };
  }

  function closeContext() {
    contextMenu = null;
    contextEntry = null;
    contextIsEmpty = false;
    contextFromSearch = false;
    contextFavorite = null;
  }

  // ── Rename ────────────────────────────────────────────────────────────────

  function startRename(entry) {
    renamingEntry = entry;
    renameValue = entry.name;
    renameError = '';
    renameDirEntries = null;
    closeContext();
    // Search results don't hold the whole folder: list it for the name check.
    if (showSearchResults) {
      const dir = siblingPath(entry.path, '');
      (side === 'local' ? LocalListDir : RemoteListDir)(dir)
        .then(list => { if (renamingEntry?.path === entry.path) renameDirEntries = list || []; })
        .catch(() => {});
    }
  }

  function cancelRename() {
    renamingEntry = null;
    renameError = '';
    renameDirEntries = null;
  }

  // ── Name already taken ──
  // Checked while typing against the folder's entries already in memory: the
  // input turns red with a message and the other entry gets a red dashed
  // outline, so it can be found among thousands. Enter doesn't save then.
  let renameError = '';         // backend refusal, shown under the input
  let renameDirEntries = null;  // folder listing, search results mode only
  $: renameSiblings = !renamingEntry ? []
    : treeMode ? treeNodes
    : showSearchResults ? (renameDirEntries || searchResults || [])
    : entries;
  $: renameDup = findRenameDup(renamingEntry, renameValue, renameSiblings);
  $: renameDupPath = renameDup?.path || null;
  // Entry outlined in red: taken by a rename or by a new folder / text file
  $: dupMarkPath = renameDupPath || newItemDup?.path || null;
  $: renameMsg = renameDup
    ? $t(renameDup.isDir ? 'renameExistsDir' : 'renameExistsFile')
    : renameError;

  function findRenameDup(entry, name, list) {
    if (!entry || !name || name === entry.name) return null;
    const dir = siblingPath(entry.path, '');
    const win = side === 'local' && /^[A-Za-z]:/.test(entry.path);
    const same = win ? (n) => n.toLowerCase() === name.toLowerCase() : (n) => n === name;
    return (list || []).find(e => e.path !== entry.path && same(e.name) && siblingPath(e.path, '') === dir) || null;
  }

  function renameErrorText(err) {
    const msg = err?.message || String(err);
    if (msg.includes('already_exists')) return $t('renameExistsHidden');
    return $t('renameFailed').replace('{error}', msg);
  }

  // Enter and clicking elsewhere (blur) both save, like a file explorer. The
  // checks stop a second save: blur also fires when Enter's save removes the
  // input, and Escape clears renamingEntry first so its blur saves nothing.
  // A taken name or a refused rename keeps the input open with its message
  // (Escape or a click on another row cancels).
  let renameSaving = false;
  async function doRename(entry) {
    if (renameSaving || renamingEntry?.path !== entry.path) return;
    if (!renameValue || renameValue === entry.name) { cancelRename(); return; }
    if (renameDup) return;
    renameSaving = true;
    const newName = renameValue;
    const newPath = siblingPath(entry.path, newName);
    try {
      await onRename(entry.path, newPath);
    } catch (err) {
      renameError = renameErrorText(err);
      renameSaving = false;
      return;
    }
    cancelRename();
    try { await afterRename(entry, newPath, newName); } catch {}
    renameSaving = false;
  }

  // Same folder, other name ("/a/b.txt" + "c.txt" → "/a/c.txt").
  function siblingPath(p, name) {
    const sep = p.includes('/') ? '/' : '\\';
    return p.substring(0, p.lastIndexOf(sep) + 1) + name;
  }

  // Updates this panel after one of its entries was renamed.
  async function afterRename(entry, newPath, newName) {
    if (showSearchResults) {
      await refreshAfterSearchMutation();
    } else if (treeMode) {
      const oldPath = entry.path;
      treeNodes = treeNodes.map(n => {
        if (n.path === oldPath) return { ...n, name: newName, path: newPath };
        if (n.path.startsWith(oldPath + '/')) return { ...n, path: newPath + n.path.slice(oldPath.length) };
        return n;
      });
      if (treeSelected === oldPath) treeSelected = newPath;
      const pdir = treeParentDir(oldPath);
      treeLoaded.delete(pdir);
      delete treeChildrenMap[pdir];
      if (entry.isDir) { treeLoaded.delete(oldPath); delete treeChildrenMap[oldPath]; }
    } else {
      await onRefresh();
    }
  }

  // ── Folder size (right-click "Calculate size") ────────────────────────────

  // path → { size, files, partial, running }; shown in the Size column until
  // the panel changes folder or is refreshed by hand.
  let dirSizes = {};
  let dirSizeRun = 0; // bumped on reset: results of older runs are dropped
  let dirSizeSeq = 0;
  let dirSizePath = path;
  $: if (path !== dirSizePath) { dirSizePath = path; resetDirSizes(); }
  onDestroy(() => CancelDirSizes(side + ':'));

  function resetDirSizes() {
    if (Object.values(dirSizes).some(d => d.running)) CancelDirSizes(side + ':');
    dirSizes = {};
    dirSizeRun++;
  }

  // One folder at a time: each remote walk opens its own extra connections.
  async function computeDirSizes(ents) {
    closeContext();
    const dirs = ents.filter(e => e.isDir && !dirSizes[e.path]?.running);
    if (!dirs.length) return;
    for (const d of dirs) dirSizes[d.path] = { size: 0, files: 0, running: true };
    const run = dirSizeRun;
    for (const d of dirs) {
      if (run !== dirSizeRun) return;
      const id = side + ':' + (++dirSizeSeq);
      const off = EventsOn('dirsize:progress', (p) => {
        if (p.id === id && run === dirSizeRun) dirSizes[d.path] = { ...dirSizes[d.path], size: p.size, files: p.files };
      });
      try {
        const r = await DirSize(id, side === 'remote', d.path);
        if (run === dirSizeRun) dirSizes[d.path] = { size: r.size, files: r.files, partial: r.partial, running: false };
      } catch (e) {
        if (run !== dirSizeRun) return;
        delete dirSizes[d.path];
        dirSizes = dirSizes;
        const msg = e?.message || String(e);
        if (msg !== 'cancelled') {
          showPasteMsg($t('dirSizeFailed').replace('{name}', d.name).replace('{error}', msg), 'error');
        }
      } finally {
        off();
      }
    }
  }

  function dirSizeTitle(d) {
    if (!d || d.running) return '';
    return $t('dirSizeFiles').replace('{n}', d.files.toLocaleString($locale)) + (d.partial ? '\n' + $t('dirSizePartial') : '');
  }

  // ── New folder ────────────────────────────────────────────────────────────

  let newFolderTargetPath = '';
  // The same name row and "where?" dialog create a folder or, since v1.8.0,
  // an empty text file that is then opened for editing.
  let newItemKind = 'folder'; // 'folder' | 'file'
  // { clickedPath, clickedName, kind } while asking "current folder or the
  // right-clicked folder?" after right-clicking a directory.
  let newFolderChoice = null;

  function folderBaseName(p) {
    if (!p) return '';
    const clean = p.replace(/[/\\]+$/, '');
    const sep = clean.includes('/') ? '/' : '\\';
    const idx = clean.lastIndexOf(sep);
    return (idx >= 0 ? clean.slice(idx + 1) : clean) || clean || p;
  }

  function startNewFolder(targetPath, kind = 'folder') {
    newItemKind = kind;
    newFolderTargetPath = targetPath;
    newFolderName = '';
    newFolderMode = true;
    newItemError = '';
    newItemDirEntries = null;
    closeContext();
    // Another folder than the one shown (right-clicked folder, tree, search):
    // list it for the name check.
    if (targetPath !== path || treeMode || showSearchResults) {
      (side === 'local' ? LocalListDir : RemoteListDir)(targetPath)
        .then(list => { if (newFolderMode && newFolderTargetPath === targetPath) newItemDirEntries = list || []; })
        .catch(() => {});
    }
  }

  function closeNewItem() {
    newFolderName = '';
    newFolderMode = false;
    newFolderTargetPath = '';
    newItemError = '';
    newItemDirEntries = null;
  }

  // Name already taken, checked while typing like a rename (#146): red input
  // + message under the row, red dashed outline on the entry that has it.
  let newItemError = '';
  let newItemDirEntries = null;
  $: newItemSiblings = !newFolderMode ? []
    : (newFolderTargetPath || path) === path && !treeMode && !showSearchResults ? entries
    : (newItemDirEntries || []);
  $: newItemDup = findNewItemDup(newFolderMode, newItemKind, newFolderName, newItemSiblings);
  $: newItemMsg = newItemDup
    ? $t(newItemDup.isDir ? 'renameExistsDir' : 'renameExistsFile')
    : newItemError;

  // ".txt" is added to a text file name without extension.
  const textFileName = (typed) => /\.[^.]+$/.test(typed) ? typed : typed + '.txt';

  function findNewItemDup(open, kind, typed, list) {
    const t = typed.trim();
    if (!open || !t) return null;
    const name = kind === 'file' ? textFileName(t) : t;
    const win = side === 'local' && /^[A-Za-z]:/.test(newFolderTargetPath || path);
    // A new text file is refused whatever the case (createTextFile)
    const ci = win || kind === 'file';
    const same = ci ? (n) => n.toLowerCase() === name.toLowerCase() : (n) => n === name;
    return (list || []).find(e => same(e.name)) || null;
  }

  // Right-click "New folder" on a file/folder entry: a file has no
  // ambiguity (always creates in the current folder); a folder asks
  // whether to create it in the current folder or inside that folder.
  function requestNewFolderForEntry(entry, kind = 'folder') {
    if (!entry || !entry.isDir) {
      startNewFolder(path, kind);
      return;
    }
    newFolderChoice = { clickedPath: entry.path, clickedName: entry.name, kind };
    closeContext();
  }

  function chooseNewFolderTarget(useClicked) {
    const targetPath = useClicked ? newFolderChoice.clickedPath : path;
    const { kind } = newFolderChoice;
    newFolderChoice = null;
    startNewFolder(targetPath, kind);
  }

  async function refreshAfterCreate(targetPath) {
    if (showSearchResults) await refreshAfterSearchMutation();
    else if (treeMode) await treeRefreshDir(targetPath);
    else await onRefresh();
  }

  async function handleNewFolder() {
    if (!newFolderName.trim()) { closeNewItem(); return; }
    if (newItemDup) return;
    const targetPath = newFolderTargetPath || path;
    const base = targetPath.replace(/[/\\]?$/, '/');
    if (newItemKind === 'file') {
      await createTextFile(targetPath, base, newFolderName.trim());
      closeNewItem();
      return;
    }
    try {
      await onMkDir(base + newFolderName);
    } catch (e) {
      newItemError = $t('newFolderFailed').replace('{error}', e?.message || String(e));
      return;
    }
    const name = newFolderName; // as sent to onMkDir
    closeNewItem();
    try { await refreshAfterCreate(targetPath); } catch {}
    selectCreatedFolder(targetPath, name);
  }

  // The new folder gets the selection and the panel the focus, so a second
  // Enter opens it (list view of the shown folder only: tree / search results
  // keep their own selection).
  async function selectCreatedFolder(targetPath, name) {
    if (targetPath !== path || treeMode || showSearchResults) return;
    await tick();
    const found = entries.find(e => e.isDir && (e.name === name || e.name === name.trim()));
    if (!found) return;
    parentFocused = false;
    selected = [found];
    await tick();
    fileListEl?.querySelector('.file-row.selected')?.scrollIntoView({ block: 'nearest' });
    panelEl?.focus({ preventScroll: true });
  }

  // New text file: ".txt" is added when the name has no extension, an existing
  // name is refused (a remote upload would replace it), then the file opens in
  // the default app - remote ones go through the usual "send back?" flow.
  async function createTextFile(targetPath, base, typed) {
    const name = textFileName(typed);
    const filePath = base + name;
    try {
      const siblings = targetPath === path
        ? entries
        : await (side === 'local' ? LocalListDir : RemoteListDir)(targetPath);
      if ((siblings || []).some(e => e.name.toLowerCase() === name.toLowerCase())) {
        showPasteMsg($t('newTextFileExists').replace('{name}', name), 'error');
        return;
      }
      await (side === 'local' ? LocalCreateFile : RemoteCreateFile)(filePath);
    } catch (e) {
      showPasteMsg($t('newTextFileFailed').replace('{name}', name).replace('{error}', e?.message || String(e)), 'error');
      return;
    }
    try { await refreshAfterCreate(targetPath); } catch {}
    openEntry(side, { path: filePath, name, isDir: false, size: 0 });
  }

  // ── Transfer ──────────────────────────────────────────────────────────────

  // target = { destDir, upload }: where the entries go and in which direction.
  // The transfer button / context menu send to the other panel's folder, a drop
  // sends from the other panel into this one (or into one of its folders).
  // resume: continue after the smaller file already at the destination (the
  // conflict dialog's "Resume", files only).
  function doQueueTransfer(entry, target, destNameOverride, resume = false) {
    const dest = target.destDir.replace(/[/\\]?$/, '/') + (destNameOverride || entry.name);
    if (resume) {
      if (target.upload) QueueUploadResume(entry.path, dest);
      else QueueDownloadResume(entry.path, dest);
    } else if (entry.isDir) {
      if (target.upload) QueueUploadDir(entry.path, dest);
      else QueueDownloadDir(entry.path, dest);
    } else {
      if (target.upload) QueueUpload(entry.path, dest);
      else QueueDownload(entry.path, dest);
    }
  }

  // ── Conflict resolution ───────────────────────────────────────────────────

  // conflictState:
  //   null                              → no conflict dialog
  //   { mode:'choose', conflicts:[], target, partial }   → initial dialog;
  //     partial = { size, total } when every conflict is a file whose copy at
  //     the destination is smaller (a cut transfer) → extra "Resume" button
  //   { mode:'rename', entry, remaining:[], inputVal:'', index, total, target,
  //     renameAt, takenNames, error, busy }                → rename input
  // renameAt 'dest' = only the transferred copy gets the new name; 'source' =
  // the original is renamed first, then transferred under that name.
  // takenNames = names already used at the destination (lower case).
  let conflictState = null;

  function checkConflicts(entriesToTransfer, destEntries) {
    const otherNames = new Set((destEntries || []).map(e => e.name.toLowerCase()));
    return {
      conflicts: entriesToTransfer.filter(e => otherNames.has(e.name.toLowerCase())),
      nonConflicts: entriesToTransfer.filter(e => !otherNames.has(e.name.toLowerCase())),
    };
  }

  function resolveConflict(action) {
    if (!conflictState || conflictState.mode !== 'choose') return;
    const { conflicts, target } = conflictState;
    if (action === 'resume') {
      for (const entry of conflicts) doQueueTransfer(entry, target, null, true);
      queueVisible.set(true);
      conflictState = null;
    } else if (action === 'replace') {
      for (const entry of conflicts) doQueueTransfer(entry, target);
      queueVisible.set(true);
      conflictState = null;
    } else if (action === 'rename' || action === 'renameSource') {
      conflictState = {
        mode: 'rename',
        entry: conflicts[0],
        remaining: conflicts.slice(1),
        inputVal: conflicts[0].name,
        index: 0,
        total: conflicts.length,
        target,
        renameAt: action === 'renameSource' ? 'source' : 'dest',
        takenNames: conflictState.takenNames,
        error: '',
        busy: false,
      };
    }
  }

  async function confirmRename() {
    if (!conflictState || conflictState.mode !== 'rename' || conflictState.busy) return;
    const { entry, inputVal, target, renameAt, takenNames } = conflictState;
    const name = (inputVal || '').trim();
    if (!name) {
      advanceRename(conflictState);
      return;
    }
    // The new name must not clash at the destination either.
    if (takenNames.includes(name.toLowerCase())) {
      conflictState = { ...conflictState, error: $t('conflictNameTaken').replace('{name}', name) };
      return;
    }
    if (renameAt === 'source') {
      conflictState = { ...conflictState, busy: true, error: '' };
      try {
        const renamed = await renameSource(entry, target.upload, name);
        doQueueTransfer(renamed, target);
      } catch (e) {
        conflictState = { ...conflictState, busy: false, error: e?.message || String(e) };
        return;
      }
    } else {
      doQueueTransfer(entry, target, name);
    }
    advanceRename(conflictState, [...takenNames, name.toLowerCase()]);
  }

  function skipRename() {
    if (!conflictState || conflictState.mode !== 'rename' || conflictState.busy) return;
    advanceRename(conflictState);
  }

  function closeConflict() {
    if (!conflictState?.busy) conflictState = null;
  }

  // Renames the original (local for an upload, remote for a download) before
  // it is transferred. Refuses a name already used in its folder: a local
  // rename would silently replace that file. Returns the renamed entry.
  async function renameSource(entry, upload, name) {
    const newPath = siblingPath(entry.path, name);
    const siblings = await (upload ? LocalListDir : RemoteListDir)(siblingPath(entry.path, ''));
    if ((siblings || []).some(e => e.name.toLowerCase() === name.toLowerCase())) {
      throw new Error($t('conflictNameTakenSource').replace('{name}', name));
    }
    if ((upload ? 'local' : 'remote') === side) {
      await onRename(entry.path, newPath);
      await afterRename(entry, newPath, name);
    } else {
      // Drop: the dialog belongs to the destination panel, the source is the other one.
      await (upload ? localRename : remoteRename)(entry.path, newPath);
      try {
        if (upload) await refreshLocal(get(localPath));
        else await refreshRemote(get(remotePath));
      } catch {}
    }
    return { ...entry, path: newPath, name };
  }

  function advanceRename(prev, takenNames = prev.takenNames) {
    const { remaining } = prev;
    if (remaining.length > 0) {
      conflictState = {
        ...prev,
        entry: remaining[0],
        remaining: remaining.slice(1),
        inputVal: remaining[0].name,
        index: prev.index + 1,
        takenNames,
        error: '',
        busy: false,
      };
    } else {
      queueVisible.set(true);
      conflictState = null;
    }
  }

  // Every transfer (button, context menu, tree view, drag and drop) goes
  // through here so an existing file is never overwritten without asking.
  function transferEntries(entries, target = { destDir: otherPath, upload: side === 'local' }, destEntries = otherEntries) {
    if (!entries || !entries.length) return;
    const { conflicts, nonConflicts } = checkConflicts(entries, destEntries);
    for (const e of nonConflicts) doQueueTransfer(e, target);
    if (conflicts.length > 0) {
      const takenNames = [...(destEntries || []), ...nonConflicts].map(e => e.name.toLowerCase());
      conflictState = { mode: 'choose', conflicts, target, takenNames, partial: partialCopies(conflicts, destEntries) };
      if (nonConflicts.length > 0) queueVisible.set(true);
    } else {
      queueVisible.set(true);
    }
  }

  // { size, total } (summed) when every conflicting entry is a file whose copy
  // at the destination is smaller but not empty - an earlier transfer that
  // was cut - else null. Resuming is then offered, like FileZilla.
  function partialCopies(conflicts, destEntries) {
    const dest = new Map((destEntries || []).map(e => [e.name.toLowerCase(), e]));
    let size = 0, total = 0;
    for (const e of conflicts) {
      const d = dest.get(e.name.toLowerCase());
      if (e.isDir || !d || d.isDir || !(d.size > 0) || d.size >= e.size) return null;
      size += d.size;
      total += e.size;
    }
    return { size, total };
  }

  async function transferSelected() {
    if (!selected.length) return;
    transferEntries(selected);
  }

  async function transferEntry(entry) {
    closeContext();
    transferEntries([entry]);
  }

  // Drop from the other panel into destFolder of this panel. A subfolder's
  // content isn't loaded, so it is listed first to find the conflicts.
  async function dropTransfer(dragged, destFolder) {
    let destEntries = entries;
    if (destFolder !== path) {
      try {
        destEntries = await (side === 'remote' ? RemoteListDir : LocalListDir)(destFolder);
      } catch {
        destEntries = [];
      }
    }
    transferEntries(dragged, { destDir: destFolder, upload: side === 'remote' }, destEntries);
  }

  // ── Keyboard navigation ───────────────────────────────────────────────────

  let parentFocused = false;
  $: if (path) parentFocused = false;
  // Changing folder drops a rename left open
  let renamePathSeen = path;
  $: if (path !== renamePathSeen) { renamePathSeen = path; if (renamingEntry && !treeMode) cancelRename(); }
  $: if (path) closeSearch();
  $: dblClickUp = $settings?.doubleClickNavigateUp === true;

  function handleParentClick() {
    if (dblClickUp) {
      parentFocused = true;
    } else {
      parentFocused = false;
      navigateUp();
    }
  }

  function scrollEntryIntoView(idx) {
    const rows = fileListEl?.querySelectorAll('.file-row:not(.parent-row)');
    if (rows && rows[idx]) rows[idx].scrollIntoView({ block: 'nearest' });
  }

  function handlePanelKeydown(e) {
    // Delete held: its auto-repeats keep the bar going, any other key stops it
    if (holdDelete) {
      if (e.key === 'Delete') {
        e.preventDefault();
        clearTimeout(holdRelease);
        holdRelease = null;
        return;
      }
      cancelHoldDelete();
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); return; }
    }
    // Rename input left open (taken name / refused) without the focus
    if (renamingEntry && e.key === 'Escape' && !e.target.closest?.('input')) { cancelRename(); return; }
    if (renamingEntry || editingPath || confirmDeleteEntries || sendDiffItems) return;

    const ctrl = e.ctrlKey || e.metaKey;
    const key = e.key.length === 1 ? e.key.toLowerCase() : e.key;

    if (ctrl && key === 'f') {
      e.preventDefault();
      focusSearch();
      return;
    }
    if (key === 'F5') {
      e.preventDefault();
      handleRefresh();
      return;
    }

    // Keys typed in a panel input (search, new folder) keep their text-editing
    // meaning - Backspace/Delete/Ctrl+A/C/X/V must not act on the files.
    const inField = e.target.closest?.('input, textarea');
    if (!inField) {
      // New folder. One folder selected: ask whether to create it here or
      // inside that folder, like the right-click "New folder" on a folder.
      if (ctrl && e.shiftKey && key === 'n') {
        e.preventDefault();
        const one = !parentFocused && !treeMode && selected.length === 1 ? selected[0] : null;
        if (one?.isDir) requestNewFolderForEntry(one);
        else startNewFolder(path);
        return;
      }
      // Ctrl+O (compare) and Ctrl+Y (synchronized browsing) are global:
      // App.svelte's handleKeydown, so they work outside the panels too.
      if (ctrl && key === 'a') {
        e.preventDefault();
        if (treeMode && !showSearchResults) return;
        selected = [...(showSearchResults ? sortedSearchResults : sortedEntries)];
        parentFocused = false;
        return;
      }
      if (ctrl && key === 'c' && selected.length > 0) {
        e.preventDefault();
        copyEntries(selected);
        return;
      }
      if (ctrl && key === 'x' && selected.length > 0) {
        e.preventDefault();
        cutEntries(selected);
        return;
      }
      if (ctrl && key === 'v' && $clipboard?.side === side) {
        e.preventDefault();
        pasteToFolder(path);
        return;
      }
      if (key === 'Backspace') {
        e.preventDefault();
        parentFocused = false;
        navigateUp();
        return;
      }
      if (key === 'F2' && selected.length === 1) {
        e.preventDefault();
        startRename(selected[0]);
        return;
      }
      if (key === 'Delete' && selected.length > 0) {
        e.preventDefault();
        if ($settings?.holdToDelete) {
          // Auto-repeats left over after a finished hold are ignored
          if (!e.repeat && !deleting) startHoldDelete([...selected]);
          return;
        }
        handleDelete(selected);
        return;
      }
    }

    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (e.key === 'ArrowDown') {
        if (parentFocused) {
          parentFocused = false;
          if (sortedEntries.length > 0) {
            selected = [sortedEntries[0]];
            scrollEntryIntoView(0);
          }
        } else if (selected.length > 0) {
          const idx = sortedEntries.findIndex(en => en.path === selected[0].path);
          if (idx < sortedEntries.length - 1) {
            selected = [sortedEntries[idx + 1]];
            scrollEntryIntoView(idx + 1);
          }
        } else {
          if (sortedEntries.length > 0) {
            selected = [sortedEntries[0]];
            scrollEntryIntoView(0);
          }
        }
      } else {
        if (parentFocused) {
          // already at top
        } else if (selected.length > 0) {
          const idx = sortedEntries.findIndex(en => en.path === selected[0].path);
          if (idx > 0) {
            selected = [sortedEntries[idx - 1]];
            scrollEntryIntoView(idx - 1);
          } else {
            selected = [];
            parentFocused = true;
            fileListEl?.querySelector('.parent-row')?.scrollIntoView({ block: 'nearest' });
          }
        } else {
          parentFocused = true;
          fileListEl?.querySelector('.parent-row')?.scrollIntoView({ block: 'nearest' });
        }
      }
      panelEl?.focus({ preventScroll: true });
      return;
    }

    if (e.key === 'Enter') {
      e.preventDefault();
      if (parentFocused) {
        parentFocused = false;
        navigateUp();
      } else if (selected.length === 1 && selected[0].isDir) {
        navigate(selected[0].path);
      }
    }
  }

  // ── Search ────────────────────────────────────────────────────────────────
  // Works the same in list view and tree view: while active, the results
  // replace whichever view is currently shown. Non-recursive search filters
  // the already-loaded `entries` (instant, no backend call); recursive
  // search calls onSearch() (LocalSearch/RemoteSearch) with a debounce.

  let searchMode = false;
  let searchQuery = '';
  let searchRecursive = true;
  let searching = false;
  let searchResults = [];
  let searchError = '';      // last recursive search failure (was silently shown as "no results")
  let searchTruncated = false; // remote search stopped at its folder/result limit
  let searchListed = 0;        // folders listed so far by the running remote search
  let searchDebounceTimer = null;
  let searchReqId = 0;
  let searchInputEl;

  $: searchQueryTrim = searchQuery.trim();
  $: showSearchResults = searchMode && searchQueryTrim.length > 0;
  $: nonRecursiveResults = searchQueryTrim
    ? entries.filter(e => e.name.toLowerCase().includes(searchQueryTrim.toLowerCase()))
    : [];
  $: searchDisplayResults = searchRecursive ? searchResults : nonRecursiveResults;
  $: sortedSearchResults = [...searchDisplayResults].sort((a, b) => {
    if (a.isDir !== b.isDir) return a.isDir ? -1 : 1;
    return compareNames(a.name, b.name, strictSort);
  });

  function toggleSearch() {
    if (searchMode) {
      closeSearch();
    } else {
      searchMode = true;
      setTimeout(() => searchInputEl?.focus(), 0);
    }
  }

  function focusSearch() {
    if (!searchMode) {
      toggleSearch();
      return;
    }
    searchInputEl?.focus();
    searchInputEl?.select();
  }

  function closeSearch() {
    searchMode = false;
    searchQuery = '';
    searchResults = [];
    searchError = '';
    searchTruncated = false;
    if (searching) onCancelSearch();
    searching = false;
    searchReqId++;
    clearTimeout(searchDebounceTimer);
  }

  function handleSearchKeydown(e) {
    if (e.key === 'Escape') {
      e.stopPropagation();
      closeSearch();
      panelEl?.focus({ preventScroll: true });
    }
  }

  function onSearchInput() {
    clearTimeout(searchDebounceTimer);
    if (!searchRecursive) return;
    searchDebounceTimer = setTimeout(runRecursiveSearch, 350);
  }

  async function toggleSearchRecursive() {
    searchRecursive = !searchRecursive;
    clearTimeout(searchDebounceTimer);
    if (searchRecursive && searchQueryTrim) await runRecursiveSearch();
    else searchResults = [];
  }

  async function runRecursiveSearch() {
    const q = searchQueryTrim;
    if (!q) { searchResults = []; searchError = ''; searchTruncated = false; searching = false; return; }
    const reqId = ++searchReqId;
    searching = true;
    searchResults = [];
    searchListed = 0;
    searchError = '';
    searchTruncated = false;
    // Remote search streams its matches while it runs (local search ignores this).
    const onProgress = (p) => {
      if (reqId !== searchReqId) return;
      if (p.entries?.length) searchResults = [...searchResults, ...p.entries];
      searchListed = p.listed || searchListed;
    };
    try {
      // Local search returns an array; remote search { entries, truncated }.
      const res = await onSearch(path, q, true, onProgress);
      if (reqId === searchReqId) {
        searchResults = Array.isArray(res) ? res : (res?.entries || []);
        searchTruncated = !Array.isArray(res) && !!res?.truncated;
        searchError = '';
      }
    } catch (e) {
      const msg = typeof e === 'string' ? e : e?.message || String(e);
      // 'cancelled' = superseded by a newer search (the backend runs one at a time)
      if (reqId === searchReqId && msg !== 'cancelled') {
        searchResults = [];
        searchTruncated = false;
        searchError = msg;
      }
    } finally {
      if (reqId === searchReqId) searching = false;
    }
  }

  // Called after a mutation (delete/rename) made while search results are shown.
  async function refreshAfterSearchMutation() {
    await onRefresh();
    if (searchRecursive && searchQueryTrim) await runRecursiveSearch();
  }

  function relativeSearchPath(entryPath) {
    const base = path.replace(/[\\/]+$/, '');
    if (!entryPath.startsWith(base)) return '';
    const rest = entryPath.slice(base.length).replace(/^[\\/]/, '');
    const sep = rest.includes('/') ? '/' : '\\';
    const idx = rest.lastIndexOf(sep);
    return idx > 0 ? rest.slice(0, idx) : '';
  }

  // Folder containing p ("/a/b/file" → "/a/b", "/file" → "/", "C:\\x\\f" → "C:\\x", "C:\\f" → "C:\\").
  function parentOf(p) {
    const i = Math.max(p.lastIndexOf('/'), p.lastIndexOf('\\'));
    if (i <= 0) return p.slice(0, 1) || '/';
    if (p[i - 1] === ':') return p.slice(0, i + 1);
    return p.slice(0, i);
  }

  // A search result's location: the folder itself, or the folder holding the file.
  const searchResultLocation = (entry) => (entry.isDir ? entry.path : parentOf(entry.path));

  // "Go to location": opens the folder (or the file's folder, with the file
  // selected) and leaves the search.
  async function goToSearchResult(entry) {
    closeContext();
    closeSearch();
    if (!(await navigate(searchResultLocation(entry), { jump: true }))) return;
    await tick(); // let the new folder's entries reach this component
    if (!entry.isDir) {
      const found = entries.find(e => e.path === entry.path);
      if (found) selected = [found];
    }
  }

  // ── Favourites (pinned at the top of the panel, whatever the folder) ──────

  $: favListKey = favKey(side, $activeConnectionConfig);
  $: favList = (favListKey ? ($favorites[favListKey] || []) : [])
    .map(f => ({ ...f, name: folderBaseName(f.path) }))
    .sort((a, b) => (b.isDir - a.isDir) || compareNames(a.name, b.name, strictSort));
  $: pathIsFavorite = isFavorite($favorites, favListKey, path);

  const favCollapsedKey = `glideftp_fav_collapsed_${side}`;
  let favCollapsed = false;
  try { favCollapsed = localStorage.getItem(favCollapsedKey) === '1'; } catch {}

  function toggleFavCollapsed() {
    favCollapsed = !favCollapsed;
    try { localStorage.setItem(favCollapsedKey, favCollapsed ? '1' : '0'); } catch {}
  }

  // remove: decided by the clicked entry, so the action matches the menu label.
  async function toggleFavorites(ents, remove) {
    closeContext();
    try {
      if (remove) {
        await removeFavorites(favListKey, ents.map(e => e.path));
      } else {
        await addFavorites(favListKey, ents);
      }
    } catch (e) {
      showPasteMsg(e?.message || String(e), 'error');
    }
  }

  async function removeFavorite(fav) {
    closeContext();
    try {
      await removeFavorites(favListKey, [fav.path]);
    } catch (e) {
      showPasteMsg(e?.message || String(e), 'error');
    }
  }

  // A folder opens; a file opens its folder with the file selected.
  async function openFavorite(fav) {
    closeContext();
    if (searchMode) closeSearch();
    const dir = fav.isDir ? fav.path : parentOf(fav.path);
    if (dir !== path && !(await navigate(dir, { jump: true }))) return;
    if (fav.isDir) return;
    await tick();
    if (treeMode) {
      treeSelected = fav.path;
      return;
    }
    const found = entries.find(e => e.path === fav.path);
    if (found) {
      selected = [found];
      await tick();
      fileListEl?.querySelector('.file-row.selected')?.scrollIntoView({ block: 'nearest' });
    } else {
      showPasteMsg($t('favoriteFileMissing').replace('{name}', fav.name), 'error');
    }
  }

  function handleFavoriteContextMenu(e, fav) {
    e.preventDefault();
    contextEntry = null;
    contextIsEmpty = false;
    contextFromSearch = false;
    contextFavorite = fav;
    contextMenu = { x: e.clientX, y: e.clientY };
  }

  async function copyFavoritePath(fav) {
    closeContext();
    try {
      await navigator.clipboard.writeText(fav.path);
      showPasteMsg($t('pathCopied').replace('{path}', fav.path), 'ok');
    } catch (e) {
      showPasteMsg(e?.message || String(e), 'warn');
    }
  }

  async function copySearchResultPath(entry) {
    closeContext();
    const text = searchResultLocation(entry);
    try {
      await navigator.clipboard.writeText(text);
      showPasteMsg($t('pathCopied').replace('{path}', text), 'ok');
    } catch (e) {
      showPasteMsg(e?.message || String(e), 'warn');
    }
  }

  async function handleSearchResultDblClick(entry) {
    if (entry.isDir) {
      if (await navigate(entry.path, { jump: true })) closeSearch();
    } else {
      transferEntry(entry);
    }
  }

  // ── Tree view ─────────────────────────────────────────────────────────────

  let treeMode = false;
  let treeNodes = [];      // [{path, name, depth, expanded, loading, leaf}]
  let treeLoaded = new Set();
  let treeChildrenMap = {};
  let treeSelected = null;

  async function fetchDirChildren(dirPath) {
    if (treeLoaded.has(dirPath)) return treeChildrenMap[dirPath] || [];
    try {
      const fn = side === 'local' ? LocalListDir : RemoteListDir;
      const list = await fn(dirPath);
      const cmp = (a, b) => compareNames(a.name, b.name, strictSort);
      const dirs  = (list || []).filter(e =>  e.isDir).sort(cmp);
      const files = (list || []).filter(e => !e.isDir).sort(cmp);
      const all = [...dirs, ...files];
      treeChildrenMap[dirPath] = all;
      treeLoaded.add(dirPath);
      return all;
    } catch {
      treeChildrenMap[dirPath] = [];
      treeLoaded.add(dirPath);
      return [];
    }
  }

  async function enterTreeMode() {
    treeMode = true;
    treeNodes = [];
    treeLoaded = new Set();
    treeChildrenMap = {};
    const roots = await fetchDirChildren('/');
    treeNodes = roots.map(e => ({
      path: e.path, name: e.name, depth: 0, isDir: e.isDir,
      size: e.size, modTime: e.modTime,
      expanded: false, loading: false, leaf: !e.isDir,
    }));
    await autoExpandToPath(path);
  }

  function treeParentDir(entryPath) {
    const idx = entryPath.lastIndexOf('/');
    if (idx <= 0) return '/';
    return entryPath.substring(0, idx);
  }

  // Refresh a specific directory node in the tree without collapsing the rest.
  async function treeRefreshDir(dirPath) {
    treeLoaded.delete(dirPath);
    delete treeChildrenMap[dirPath];
    if (dirPath === '/' || dirPath === '') {
      await enterTreeMode();
      return;
    }
    const idx = treeNodes.findIndex(n => n.path === dirPath && n.isDir);
    if (idx === -1 || !treeNodes[idx].expanded) return;
    const depth = treeNodes[idx].depth;
    let end = idx + 1;
    while (end < treeNodes.length && treeNodes[end].depth > depth) end++;
    treeNodes = [...treeNodes.slice(0, idx + 1), ...treeNodes.slice(end)];
    treeNodes[idx] = { ...treeNodes[idx], expanded: false, leaf: false };
    treeNodes = [...treeNodes];
    await expandTreeNode(idx);
  }

  // Remove entries from treeNodes directly after delete/move operations.
  function treeRemoveEntries(entries) {
    treeNodes = treeNodes.filter(n =>
      !entries.some(e => e.path === n.path || (e.isDir && n.path.startsWith(e.path + '/')))
    );
    entries.forEach(e => {
      const pdir = treeParentDir(e.path);
      treeLoaded.delete(pdir);
      delete treeChildrenMap[pdir];
    });
  }

  function transferTreeFile(node) {
    transferEntries([{ path: node.path, name: node.name, isDir: false }]);
  }

  async function autoExpandToPath(targetPath) {
    if (!targetPath || targetPath === '/') return;
    const parts = targetPath.split('/').filter(Boolean);
    let current = '';
    for (let i = 0; i < parts.length - 1; i++) {
      current += '/' + parts[i];
      const idx = treeNodes.findIndex(n => n.path === current);
      if (idx !== -1 && !treeNodes[idx].expanded) {
        await expandTreeNode(idx);
      }
    }
  }

  async function expandTreeNode(idx) {
    if (treeNodes[idx].loading || treeNodes[idx].leaf) return;
    treeNodes = treeNodes.map((n, i) => i === idx ? { ...n, loading: true } : n);
    const node = treeNodes[idx];
    const children = await fetchDirChildren(node.path);
    const childNodes = children.map(e => ({
      path: e.path, name: e.name, depth: node.depth + 1, isDir: e.isDir,
      size: e.size, modTime: e.modTime,
      expanded: false, loading: false, leaf: !e.isDir,
    }));
    treeNodes = [
      ...treeNodes.slice(0, idx + 1),
      ...childNodes,
      ...treeNodes.slice(idx + 1),
    ];
    treeNodes[idx] = { ...treeNodes[idx], loading: false, expanded: true, leaf: childNodes.length === 0 };
    treeNodes = [...treeNodes];
  }

  function collapseTreeNode(idx) {
    if (!treeNodes[idx].expanded) return;
    const depth = treeNodes[idx].depth;
    let end = idx + 1;
    while (end < treeNodes.length && treeNodes[end].depth > depth) end++;
    treeNodes = [
      ...treeNodes.slice(0, idx + 1),
      ...treeNodes.slice(end),
    ];
    treeNodes[idx] = { ...treeNodes[idx], expanded: false };
    treeNodes = [...treeNodes];
  }

  async function toggleTreeNode(idx) {
    const node = treeNodes[idx];
    if (node.loading || node.leaf) return;
    if (node.expanded) collapseTreeNode(idx);
    else await expandTreeNode(idx);
  }

  // ── Drag and drop ─────────────────────────────────────────────────────────

  function handleDragStart(e, entry) {
    e.dataTransfer.effectAllowed = 'copy';
    const isInSelection = selected.some(s => s.path === entry.path);
    const dragEntries = (isInSelection && selected.length > 1) ? selected : [entry];
    e.dataTransfer.setData('application/glideftp', JSON.stringify({
      entries: dragEntries.map(en => ({ path: en.path, name: en.name, isDir: en.isDir })),
      fromSide: side,
    }));
  }

  function handleDragOver(e) {
    e.preventDefault();
    e.dataTransfer.dropEffect = 'copy';
    dragOver = true;
  }

  function handleDragLeave(e) {
    if (!e.currentTarget.contains(e.relatedTarget)) dragOver = false;
  }

  async function handleDrop(e) {
    e.preventDefault();
    dragOver = false;
    const raw = e.dataTransfer.getData('application/glideftp');
    if (!raw) return;
    try {
      const { entries: dragEntries, fromSide } = JSON.parse(raw);
      if (fromSide === side) return;
      await dropTransfer(dragEntries, path);
    } catch {}
  }
</script>

<svelte:window on:click={closeContext} />

<div
  class="browser"
  class:drag-over={dragOver}
  style="--hold-ms: {holdMs}ms; --date-col-w: {colW.date ?? dateColWidth}px; --size-col-w: {colW.size ?? 80}px;{colW.name ? ` --name-col-w: ${colW.name}px;` : ''}"
  bind:this={panelEl}
  tabindex="-1"
  on:keydown={handlePanelKeydown}
  on:contextmenu={handleBrowserContextMenu}
  on:dragover={handleDragOver}
  on:dragleave={handleDragLeave}
  on:drop={handleDrop}
  role="region"
>
  <div class="browser-header" on:contextmenu|stopPropagation>
    <span class="side-label">{side === 'local' ? $t('local') : $t('remote')}</span>
    <div class="path-nav">
      <button class="icon-btn" on:click={() => { if (!dblClickUp) navigateUp(); }} on:dblclick={navigateUp} title="Parent folder">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="15 18 9 12 15 6"/></svg>
      </button>
      <div class="path-edit-wrap">
        {#if editingPath}
          <input
            class="path-edit"
            type="text"
            bind:value={editPathValue}
            on:keydown={handlePathKeydown}
            on:input={(e) => onPathInput(e.target.value)}
            on:blur={() => { if (pathSuggestions.length === 0) confirmEditPath(); }}
            autofocus
          />
          {#if showPlaces}
            <PlacesList {places} highlighted={highlightedSugg} current={path} onPick={pickPlace} />
          {/if}
          {#if pathSuggestions.length > 0 && !showPlaces}
            <div class="path-autocomplete">
              {#each pathSuggestions as s, i}
                <div
                  class="path-sugg"
                  class:highlighted={i === highlightedSugg}
                  on:mousedown|preventDefault={() => selectSuggestion(s)}
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="sugg-icon"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>
                  {s}
                </div>
              {/each}
            </div>
          {/if}
        {:else}
          <div class="path-display" title={path} on:click={startEditPath}>{path}</div>
        {/if}
      </div>
      {#if favListKey}
        <button
          class="icon-btn fav-star-btn"
          class:on={pathIsFavorite}
          on:click={() => toggleFavorites([{ path, isDir: true }], pathIsFavorite)}
          title={pathIsFavorite ? $t('removeFavoriteFolder') : $t('addFavoriteFolder')}
        >
          <svg viewBox="0 0 24 24" fill="{pathIsFavorite ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
        </button>
      {/if}
    </div>
    <div class="browser-actions">
      <button
        class="icon-btn"
        class:active={treeMode}
        on:click={() => treeMode ? (treeMode = false) : enterTreeMode()}
        title={treeMode ? $t('listView') : $t('treeView')}
      >
        {#if treeMode}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/><line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/><line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/></svg>
        {:else}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="3" y1="6" x2="3" y2="18"/><line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="12" x2="15" y2="12"/><line x1="3" y1="18" x2="21" y2="18"/><line x1="9" y1="9" x2="9" y2="15"/></svg>
        {/if}
      </button>
      <button class="icon-btn" class:active={$compareMode} on:click={toggleCompare} title={($compareMode ? $t('compareOff') : $t('compareOn')) + ' (Ctrl+O)'}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="7" height="16" rx="1"/><rect x="14" y="4" width="7" height="16" rx="1"/><line x1="5.5" y1="9" x2="7.5" y2="9"/><line x1="16.5" y1="9" x2="18.5" y2="9"/><line x1="5.5" y1="13" x2="7.5" y2="13"/><line x1="16.5" y1="13" x2="18.5" y2="13"/></svg>
      </button>
      <button class="icon-btn" class:active={$syncBrowsing} on:click={toggleSyncBrowsing} title={($syncBrowsing ? $t('syncBrowsingOff') : $t('syncBrowsingOn')) + ' (Ctrl+Y)'}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>
      </button>
      <button class="icon-btn" class:active={searchMode} on:click={toggleSearch} title={$t('search') + ' (Ctrl+F)'}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
      </button>
      <button class="icon-btn" class:spinning={refreshing} on:click={handleRefresh} title={$t('refresh') + ' (F5)'}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="23 4 23 10 17 10"/><polyline points="1 20 1 14 7 14"/><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/></svg>
      </button>
      <button class="icon-btn" on:click={() => startNewFolder(path)} title={$t('newFolder') + ' (Ctrl+Shift+N)'}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><line x1="12" y1="11" x2="12" y2="17"/><line x1="9" y1="14" x2="15" y2="14"/></svg>
      </button>
      {#if selected.length > 0}
        <button class="icon-btn transfer-btn" on:click={transferSelected} title={$t('transfer')}>
          {#if side === 'local'}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>
          {:else}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
          {/if}
        </button>
      {/if}
    </div>
  </div>

  {#if deleteError}
    <div class="error-bar">{deleteError}</div>
  {/if}
  {#if pasteMsg}
    <div class="paste-msg-bar" class:paste-ok={pasteMsg.kind === 'ok'} class:paste-warn={pasteMsg.kind === 'warn'}>{pasteMsg.text}</div>
  {/if}

  {#if newFolderMode}
    <div class="new-folder-row" on:contextmenu|stopPropagation>
      {#if newFolderTargetPath && newFolderTargetPath !== path}
        <span class="new-folder-target" title={newFolderTargetPath}>{$t('newFolderIn')} {folderBaseName(newFolderTargetPath)}</span>
      {/if}
      <input
        type="text"
        class:conflict={!!newItemMsg}
        bind:value={newFolderName}
        placeholder={newItemKind === 'file' ? $t('newTextFilePlaceholder') : $t('newFolder')}
        autofocus
        on:input={() => newItemError = ''}
        on:keydown={(e) => {
          // stopPropagation: the panel's own Enter would open the selected folder
          if (e.key === 'Enter') { e.stopPropagation(); handleNewFolder(); }
          if (e.key === 'Escape') { e.stopPropagation(); closeNewItem(); }
        }}
      />
      <button on:click={handleNewFolder} disabled={!!newItemDup}>{$t('save')}</button>
      <button on:click={closeNewItem}>{$t('cancel')}</button>
    </div>
    {#if newItemMsg}<div class="new-item-msg" role="alert">{newItemMsg}</div>{/if}
  {/if}

  {#if searchMode}
    <div class="search-row" on:contextmenu|stopPropagation>
      <svg class="search-row-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
      <input
        type="text"
        bind:value={searchQuery}
        bind:this={searchInputEl}
        placeholder={$t('searchPlaceholder')}
        autofocus
        on:input={onSearchInput}
        on:keydown={handleSearchKeydown}
      />
      <button
        class="icon-btn small"
        class:active={searchRecursive}
        on:click={toggleSearchRecursive}
        title={$t('searchRecursive')}
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="3" y1="4" x2="3" y2="14"/><path d="M3 14a4 4 0 0 0 4 4h5"/><polyline points="9 15 12 18 9 21"/></svg>
      </button>
      {#if searching}
        <svg class="tree-spin search-row-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
      {/if}
      <button class="icon-btn small" on:click={closeSearch} title={$t('close')}>✕</button>
    </div>
  {/if}

  {#if favList.length > 0}
    <!-- Favourites: pinned above the folder content, whatever the folder -->
    <div class="fav-block" class:collapsed={favCollapsed} on:contextmenu|stopPropagation>
      <button class="fav-header" on:click={toggleFavCollapsed} title={favCollapsed ? $t('favoritesExpand') : $t('favoritesCollapse')}>
        <svg class="fav-chevron" viewBox="0 0 24 24" fill="currentColor"><path d="M10 17l5-5-5-5v10z"/></svg>
        <span class="fav-header-star"><svg viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg></span>
        {$t('favorites')} ({favList.length})
      </button>
      {#if !favCollapsed}
        <div class="fav-list">
          {#each favList as fav (fav.path)}
            <div
              class="fav-row"
              class:current={fav.isDir ? fav.path === path : selected.some(s => s.path === fav.path) || treeSelected === fav.path}
              title={fav.path}
              on:click={() => openFavorite(fav)}
              on:contextmenu|stopPropagation={(e) => handleFavoriteContextMenu(e, fav)}
            >
              <span class="file-icon">{fav.isDir ? '📁' : '📄'}</span>
              <span class="fav-name">{fav.name}</span>
              <span class="fav-path">{fav.path}</span>
              <button class="fav-remove-btn" on:click|stopPropagation={() => removeFavorite(fav)} title={$t('removeFavorite')}>✕</button>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}

  {#if showSearchResults}
    <div
      class="file-list"
      class:fixed-cols={colW.name}
      bind:this={fileListEl}
      on:mousedown={handleListMouseDown}
    >
      <div class="file-list-header" on:contextmenu|stopPropagation>
        <span class="col-name">{$t('searchResults')}{sortedSearchResults.length ? ` (${sortedSearchResults.length})` : ''}</span>
      </div>

      {#if searching && sortedSearchResults.length === 0}
        <div class="tree-loading">
          <svg class="tree-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
          {#if searchListed > 0}<span class="search-listed">{$t('searchListed').replace('{n}', searchListed)}</span>{/if}
        </div>
      {:else if searchRecursive && searchError}
        <div class="empty search-error">{$t('searchFailed')}<br /><span class="search-error-detail">{searchError}</span></div>
      {:else if sortedSearchResults.length === 0}
        <div class="empty">{searchRecursive && searchTruncated ? $t('searchTruncated') : $t('noSearchResults')}</div>
      {:else}
        {#if searchRecursive && searching}
          <div class="search-truncated">{$t('searchInProgress').replace('{n}', searchListed)}</div>
        {:else if searchRecursive && searchTruncated}
          <div class="search-truncated">{$t('searchTruncated')}</div>
        {/if}
        {#each sortedSearchResults as entry (entry.path)}
          <div
            class="file-row"
            class:renaming={renamingEntry?.path === entry.path}
            class:has-msg={renamingEntry?.path === entry.path && !!renameMsg}
            class:rename-dup={dupMarkPath === entry.path}
            class:selected={selected.some(s => s.path === entry.path)}
            class:is-dir={entry.isDir}
            class:hold-delete={holdPaths?.has(entry.path)}
            draggable={true}
            on:click={(e) => handleClick(e, entry)}
            on:dblclick={() => handleSearchResultDblClick(entry)}
            on:contextmenu|stopPropagation={(e) => handleFileContextMenu(e, entry, true)}
            on:dragstart={(e) => handleDragStart(e, entry)}
          >
            <span class="col-name">
              <span class="file-icon">
                {#if entry.isDir}📁{:else}📄{/if}
              </span>
              {#if renamingEntry?.path === entry.path}
                <input
                  class="rename-input"
                  class:conflict={!!renameMsg}
                  type="text"
                  bind:value={renameValue}
                  on:input={() => renameError = ''}
                  on:click|stopPropagation
                  on:keydown={(e) => { if (e.key === 'Enter') doRename(entry); if (e.key === 'Escape') cancelRename(); }}
                  on:blur={() => doRename(entry)}
                  use:selectBaseName={entry.isDir}
                />
                {#if renameMsg}<span class="rename-msg" role="alert">{renameMsg}</span>{/if}
              {:else}
                <span class="file-name">{entry.name}</span>
                {#if searchRecursive && relativeSearchPath(entry.path)}
                  <span class="search-result-path">{relativeSearchPath(entry.path)}</span>
                {/if}
              {/if}
            </span>
            {#if entry.isDir && dirSizes[entry.path]}
              <span class="col-size" class:dir-size-running={dirSizes[entry.path].running} title={dirSizeTitle(dirSizes[entry.path])}>
                {dirSizes[entry.path].running && !dirSizes[entry.path].size ? '…' : formatBytes(dirSizes[entry.path].size)}{dirSizes[entry.path].partial ? '*' : ''}
              </span>
            {:else}
              <span class="col-size">{entry.isDir ? '' : formatBytes(entry.size)}</span>
            {/if}
            <span class="col-date">{formatDate(entry.modTime, dateFormat, $locale)}</span>
          </div>
        {/each}
      {/if}
    </div>
  {:else if treeMode}
    <div class="tree-list" on:contextmenu={handleBrowserContextMenu}>
      {#if treeNodes.length === 0}
        <div class="tree-loading">
          <svg class="tree-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
        </div>
      {/if}
      {#each treeNodes as node, i (node.path)}
        <div
          class="tree-row"
          class:renaming={renamingEntry?.path === node.path}
          class:has-msg={renamingEntry?.path === node.path && !!renameMsg}
          class:rename-dup={dupMarkPath === node.path}
          class:tree-active={node.isDir && node.path === path}
          class:tree-selected={!node.isDir && node.path === treeSelected}
          class:hold-delete={holdPaths?.has(node.path)}
          class:tree-file-row={!node.isDir}
          class:drag-target={node.isDir && rowDragOverPath === node.path}
          style="padding-left: {8 + node.depth * 16}px"
          draggable={true}
          on:click={() => { if (renamingEntry && renamingEntry.path !== node.path) cancelRename(); treeSelected = node.path; if (node.isDir) navigate(node.path); }}
          on:dblclick={() => { if (!node.isDir) transferTreeFile(node); }}
          on:dragstart={(e) => { e.dataTransfer.effectAllowed = 'copy'; e.dataTransfer.setData('application/glideftp', JSON.stringify({ entries: [{ path: node.path, name: node.name, isDir: node.isDir }], fromSide: side })); }}
          on:dragover={node.isDir ? (e) => handleRowDragOver(e, node.path) : null}
          on:dragleave={node.isDir ? handleRowDragLeave : null}
          on:drop={node.isDir ? (e) => handleDropOnFolder(e, node.path) : null}
          on:contextmenu|stopPropagation={(e) => { const ent = { path: node.path, name: node.name, isDir: node.isDir, size: node.size || 0, modTime: node.modTime || '' }; treeSelected = node.path; selected = [ent]; handleFileContextMenu(e, ent); }}
          title={node.path}
        >
          {#if node.isDir}
            <button
              class="tree-toggle"
              on:click|stopPropagation={() => toggleTreeNode(i)}
              tabindex="-1"
            >
              {#if node.loading}
                <svg class="tree-spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
              {:else if node.leaf}
                <span class="tree-leaf-dot">·</span>
              {:else if node.expanded}
                <svg viewBox="0 0 24 24" fill="currentColor"><path d="M7 10l5 5 5-5z"/></svg>
              {:else}
                <svg viewBox="0 0 24 24" fill="currentColor"><path d="M10 17l5-5-5-5v10z"/></svg>
              {/if}
            </button>
          {:else}
            <span class="tree-toggle-spacer"></span>
          {/if}
          <span class="file-icon">{node.isDir ? '📁' : '📄'}</span>
          <span class="tree-name">
            {#if renamingEntry?.path === node.path}
              <input
                class="tree-rename-input"
                class:conflict={!!renameMsg}
                type="text"
                bind:value={renameValue}
                on:input={() => renameError = ''}
                on:click|stopPropagation
                on:keydown={(e) => { if (e.key === 'Enter') doRename(renamingEntry); if (e.key === 'Escape') cancelRename(); }}
                on:blur={() => { if (renamingEntry) doRename(renamingEntry); }}
                use:selectBaseName={node.isDir}
              />
              {#if renameMsg}<span class="rename-msg" role="alert">{renameMsg}</span>{/if}
            {:else}
              {node.name}
            {/if}
          </span>
          {#if !node.isDir}
            <span class="tree-file-size">{formatBytes(node.size || 0)}</span>
            <button class="tree-transfer-btn" on:click|stopPropagation={() => transferTreeFile(node)} title={$t('transfer')}>
              {#if side === 'local'}
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>
              {:else}
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
              {/if}
            </button>
          {/if}
        </div>
      {/each}
    </div>
  {:else}
    <div
      class="file-list"
      class:fixed-cols={colW.name}
      bind:this={fileListEl}
      on:mousedown={handleListMouseDown}
      on:scroll={onListScroll}
    >
      <div class="file-list-header" on:contextmenu|stopPropagation>
        <span class="col-name col-sortable" on:click={() => toggleSort('name')}>
          {$t('name')}{#if sortKey === 'name'} <span class="sort-arr">{sortDir === 'asc' ? '↑' : '↓'}</span>{/if}
          <span class="col-resizer" on:mousedown={(e) => startColResize(e, 'name')} on:click|stopPropagation on:dblclick|stopPropagation={() => autoFitColumn('name')} title={$t('columnResizeHint')}></span>
        </span>
        <span class="col-size col-sortable" on:click={() => toggleSort('size')}>
          {$t('size')}{#if sortKey === 'size'} <span class="sort-arr">{sortDir === 'asc' ? '↑' : '↓'}</span>{/if}
          <span class="col-resizer" on:mousedown={(e) => startColResize(e, 'size')} on:click|stopPropagation on:dblclick|stopPropagation={() => autoFitColumn('size')} title={$t('columnResizeHint')}></span>
        </span>
        <span class="col-date col-sortable" on:click={() => toggleSort('date')}>
          {$t('date')}{#if sortKey === 'date'} <span class="sort-arr">{sortDir === 'asc' ? '↑' : '↓'}</span>{/if}
          <span class="col-resizer" on:mousedown={(e) => startColResize(e, 'date')} on:click|stopPropagation on:dblclick|stopPropagation={() => autoFitColumn('date')} title={$t('columnResizeHint')}></span>
        </span>
      </div>

      <!-- ".." parent row -->
      <div
        class="file-row is-dir parent-row"
        class:focused={parentFocused}
        class:drag-target={rowDragOverPath === '__parent__'}
        on:click={handleParentClick}
        on:dblclick={navigateUp}
        on:contextmenu|stopPropagation
        on:dragover={(e) => handleRowDragOver(e, '__parent__')}
        on:dragleave={handleRowDragLeave}
        on:drop={(e) => handleDropOnFolder(e, parentPath)}
      >
        <span class="col-name">
          <span class="file-icon">📁</span>
          <span class="file-name">..</span>
        </span>
        <span class="col-size"></span>
        <span class="col-date"></span>
      </div>

      {#if entries.length === 0 && !alignRows?.length}
        <div class="empty">{$t('emptyFolder')}</div>
      {:else if (alignRows || sortedEntries).length === 0}
        <div class="empty">{$t('cmpNoDifference')}</div>
      {:else}
        {#each (alignRows || sortedEntries) as entry (entry.gap ? 'gap:' + entry.key : entry.path)}
          {#if entry.gap}
            <!-- Aligned comparison: this name only exists in the other panel -->
            <div class="file-row gap-row" aria-hidden="true">
              <span class="col-name"><span class="file-icon">{entry.isDir ? '📁' : '📄'}</span></span>
            </div>
          {:else}
          {@const mark = cmpMarks?.get(entry.path)}
          <div
            class="file-row"
            class:renaming={renamingEntry?.path === entry.path}
            class:has-msg={renamingEntry?.path === entry.path && !!renameMsg}
            class:rename-dup={dupMarkPath === entry.path}
            class:cmp-only={mark?.kind === 'only'}
            class:cmp-newer={mark?.kind === 'newer'}
            class:cmp-size={mark?.kind === 'size'}
            title={cmpTitle(mark, $t, dateFormat, $locale)}
            class:selected={selected.some(s => s.path === entry.path)}
            class:is-dir={entry.isDir}
            class:hold-delete={holdPaths?.has(entry.path)}
            class:drag-target={entry.isDir && rowDragOverPath === entry.path}
            draggable={true}
            on:click={(e) => handleClick(e, entry)}
            on:dblclick={() => handleDblClick(entry)}
            on:contextmenu|stopPropagation={(e) => handleFileContextMenu(e, entry)}
            on:dragstart={(e) => handleDragStart(e, entry)}
            on:dragover={entry.isDir ? (e) => handleRowDragOver(e, entry.path) : null}
            on:dragleave={entry.isDir ? handleRowDragLeave : null}
            on:drop={entry.isDir ? (e) => handleDropOnFolder(e, entry.path) : null}
          >
            <span class="col-name">
              <span class="file-icon">
                {#if entry.isDir}📁{:else}📄{/if}
              </span>
              {#if renamingEntry?.path === entry.path}
                <input
                  class="rename-input"
                  class:conflict={!!renameMsg}
                  type="text"
                  bind:value={renameValue}
                  on:input={() => renameError = ''}
                  on:click|stopPropagation
                  on:keydown={(e) => { if (e.key === 'Enter') doRename(entry); if (e.key === 'Escape') cancelRename(); }}
                  on:blur={() => doRename(entry)}
                  use:selectBaseName={entry.isDir}
                />
                {#if renameMsg}<span class="rename-msg" role="alert">{renameMsg}</span>{/if}
              {:else}
                <span class="file-name">{entry.name}</span>
              {/if}
            </span>
            {#if entry.isDir && dirSizes[entry.path]}
              <span class="col-size" class:dir-size-running={dirSizes[entry.path].running} title={dirSizeTitle(dirSizes[entry.path])}>
                {dirSizes[entry.path].running && !dirSizes[entry.path].size ? '…' : formatBytes(dirSizes[entry.path].size)}{dirSizes[entry.path].partial ? '*' : ''}
              </span>
            {:else}
              <span class="col-size">{entry.isDir ? '' : formatBytes(entry.size)}</span>
            {/if}
            <span class="col-date">{formatDate(entry.modTime, dateFormat, $locale)}</span>
          </div>
          {/if}
        {/each}
      {/if}
    </div>
  {/if}
</div>

<!-- Context menu -->
{#if contextMenu}
  <div
    class="context-menu"
    style="left: {contextMenu.x}px; top: {contextMenu.y}px"
    on:click|stopPropagation
  >
    {#if contextFavorite}
      <button on:click={() => openFavorite(contextFavorite)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><polyline points="12 10 15 13 12 16"/><line x1="8" y1="13" x2="15" y2="13"/></svg>
        {contextFavorite.isDir ? $t('openFolderLocation') : $t('goToFileLocation')}
      </button>
      <button on:click={() => copyFavoritePath(contextFavorite)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
        {$t('copyPath')}
      </button>
      <hr class="menu-sep" />
      <button class="danger" on:click={() => removeFavorite(contextFavorite)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
        {$t('removeFavorite')}
      </button>
    {:else if contextIsEmpty}
      <button on:click={() => startNewFolder(path)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><line x1="12" y1="11" x2="12" y2="17"/><line x1="9" y1="14" x2="15" y2="14"/></svg>
        {$t('newFolder')}
      </button>
      <button on:click={() => startNewFolder(path, 'file')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="12" x2="12" y2="18"/><line x1="9" y1="15" x2="15" y2="15"/></svg>
        {$t('newTextFile')}
      </button>
      {#if cmpMarks}
        <hr class="menu-sep" />
        <button on:click={openSendDiff} disabled={!diffCount} title={diffCount ? null : $t('sendDiffNoneHint')}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="7" height="16" rx="1"/><rect x="14" y="4" width="7" height="16" rx="1"/>{#if side === 'local'}<polyline points="9 9 12 12 9 15"/>{:else}<polyline points="15 9 12 12 15 15"/>{/if}</svg>
          {side === 'local' ? $t('sendDiffMenuUpload') : $t('sendDiffMenuDownload')}{#if !diffCount}&nbsp;{$t('sendDiffNone')}{/if}
        </button>
      {/if}
    {:else}
      {#if contextFromSearch}
        <!-- Search results only: jump to / copy the result's location -->
        <button on:click={() => goToSearchResult(contextEntry)}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><polyline points="12 10 15 13 12 16"/><line x1="8" y1="13" x2="15" y2="13"/></svg>
          {contextEntry?.isDir ? $t('openFolderLocation') : $t('goToFileLocation')}
        </button>
        <button on:click={() => copySearchResultPath(contextEntry)}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
          {$t('copyPath')}
        </button>
        <hr class="menu-sep" />
      {/if}
      {#if contextEntry?.isDir}
        <button on:click={() => computeDirSizes(selected.some(s => s.path === contextEntry.path) ? selected : [contextEntry])}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21.21 15.89A10 10 0 1 1 8 2.83"/><path d="M22 12A10 10 0 0 0 12 2v10z"/></svg>
          {$t('computeDirSize')}
        </button>
        <hr class="menu-sep" />
      {/if}
      {#if !contextEntry?.isDir}
        <!-- Open with the system's default application (stores/openfile.js) -->
        <button on:click={() => { const ent = contextEntry; closeContext(); openEntry(side, ent); }}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/></svg>
          {$t('openFile')}
        </button>
        <hr class="menu-sep" />
      {/if}
      {#if favListKey}
        <button on:click={() => toggleFavorites(selected.some(s => s.path === contextEntry?.path) ? selected : [contextEntry], isFavorite($favorites, favListKey, contextEntry?.path))}>
          <svg viewBox="0 0 24 24" fill="{isFavorite($favorites, favListKey, contextEntry?.path) ? 'currentColor' : 'none'}" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
          {isFavorite($favorites, favListKey, contextEntry?.path) ? $t('removeFavorite') : $t('addFavorite')}
        </button>
        <hr class="menu-sep" />
      {/if}
      <button on:click={() => startRename(contextEntry)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
        {$t('rename')}
      </button>
      <button class="accent" on:click={() => { const ents = selected.some(s => s.path === contextEntry?.path) ? selected : [contextEntry]; closeContext(); transferEntries(ents); }}>
        {#if side === 'local'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>
        {:else}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
        {/if}
        <span class="ctx-label">{$t('transfer')}</span>
      </button>
      {#if cmpMarks && !contextFromSearch}
        <button on:click={openSendDiff} disabled={!diffCount} title={diffCount ? null : $t('sendDiffNoneHint')}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="4" width="7" height="16" rx="1"/><rect x="14" y="4" width="7" height="16" rx="1"/>{#if side === 'local'}<polyline points="9 9 12 12 9 15"/>{:else}<polyline points="15 9 12 12 15 15"/>{/if}</svg>
          {side === 'local' ? $t('sendDiffMenuUpload') : $t('sendDiffMenuDownload')}{#if !diffCount}&nbsp;{$t('sendDiffNone')}{/if}
        </button>
      {/if}
      <button on:click={() => requestNewFolderForEntry(contextEntry)}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><line x1="12" y1="11" x2="12" y2="17"/><line x1="9" y1="14" x2="15" y2="14"/></svg>
        {$t('newFolder')}
      </button>
      <button on:click={() => requestNewFolderForEntry(contextEntry, 'file')}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="12" y1="12" x2="12" y2="18"/><line x1="9" y1="15" x2="15" y2="15"/></svg>
        {$t('newTextFile')}
      </button>
      <hr class="menu-sep" />
      <button on:click={() => { cutEntries(selected.some(s => s.path === contextEntry?.path) ? selected : [contextEntry]); closeContext(); }}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="6" cy="20" r="2"/><circle cx="6" cy="4" r="2"/><line x1="6" y1="6" x2="6" y2="18"/><line x1="6" y1="12" x2="18" y2="4"/><line x1="6" y1="12" x2="18" y2="20"/></svg>
        {$t('cut')}
      </button>
      <button on:click={() => { copyEntries(selected.some(s => s.path === contextEntry?.path) ? selected : [contextEntry]); closeContext(); }}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
        {$t('copy')}
      </button>
      {#if $clipboard?.side === side}
        <button on:click={() => { pasteToFolder(contextEntry?.isDir ? contextEntry.path : path); closeContext(); }}>
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/><rect x="8" y="2" width="8" height="4" rx="1"/></svg>
          {$t('pasteHere')}
        </button>
      {/if}
      <hr class="menu-sep" />
      <button class="danger" on:click={() => handleDelete(selected.some(s => s.path === contextEntry?.path) ? selected : [contextEntry])}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/></svg>
        {$t('delete')}
      </button>
    {/if}
  </div>
{/if}

{#if sendDiffItems}
  <SendDiffModal {side} items={sendDiffItems} onSend={sendDiff} onClose={() => sendDiffItems = null} />
{/if}

<!-- New folder: choose current folder vs the right-clicked folder -->
{#if newFolderChoice}
  <div class="confirm-overlay" on:click|self={() => newFolderChoice = null}>
    <div class="confirm-box" on:click|stopPropagation use:trapFocus>
      <div class="confirm-icon confirm-icon-neutral">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/><line x1="12" y1="11" x2="12" y2="17"/><line x1="9" y1="14" x2="15" y2="14"/></svg>
      </div>
      <div class="confirm-msg">{$t(newFolderChoice.kind === 'file' ? 'newTextFileWhereTitle' : 'newFolderWhereTitle')}</div>
      <div class="conflict-actions">
        <button class="conflict-replace-btn" on:click={() => chooseNewFolderTarget(false)}>
          {$t('newFolderCurrentDir')} ({folderBaseName(path)})
        </button>
        <button class="conflict-rename-btn" on:click={() => chooseNewFolderTarget(true)}>
          {$t('newFolderClickedDir')} ({newFolderChoice.clickedName})
        </button>
        <button class="confirm-cancel-btn" on:click={() => newFolderChoice = null}>{$t('cancel')}</button>
      </div>
    </div>
  </div>
{/if}

<!-- Delete confirmation dialog -->
{#if confirmDeleteEntries}
  <div class="confirm-overlay" on:click|self={cancelDelete}>
    <div class="confirm-box" on:click|stopPropagation on:keydown|stopPropagation={(e) => { if (e.key === 'Escape') cancelDelete(); }} use:trapFocus>
      <div class="confirm-icon">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/></svg>
      </div>
      <div class="confirm-msg">{$t('confirmDeleteFile')}</div>
      {#if confirmDeleteEntries.length === 1}
        <div class="confirm-name">{confirmDeleteEntries[0].name}</div>
      {:else}
        <!-- Collapsed "N éléments" badge, click to list every selected entry -->
        <details class="confirm-details">
          <summary class="confirm-name" title={$t('deleteShowList')}>
            <svg class="confirm-details-chevron" viewBox="0 0 24 24" fill="currentColor"><path d="M10 17l5-5-5-5v10z"/></svg>
            {confirmDeleteEntries.length} {$t('items')}
          </summary>
          <ul class="confirm-list">
            {#each confirmDeleteEntries as entry (entry.path)}
              <li class:is-dir={entry.isDir} title={entry.path}>
                <span class="file-icon">{#if entry.isDir}📁{:else}📄{/if}</span>
                <span class="confirm-list-name">{entry.name}</span>
              </li>
            {/each}
          </ul>
        </details>
      {/if}
      <div class="confirm-actions">
        <button class="confirm-del-btn" disabled={!!deleting} use:focusOnOpen on:click={() => doDeleteAll(confirmDeleteEntries)}>
          {#if deleting}
            <span class="del-spinner"></span>
            {$t('deletingProgress').replace('{done}', deleting.done).replace('{total}', deleting.total)}
          {:else}
            {$t('deleteConfirm')}
          {/if}
        </button>
        <button class="confirm-cancel-btn" disabled={!!deleting} on:click={cancelDelete}>{$t('cancel')}</button>
      </div>
    </div>
  </div>
{/if}

<!-- Conflict resolution dialog -->
{#if conflictState}
  <div class="confirm-overlay" on:click|self={closeConflict}>
    <div class="confirm-box" on:click|stopPropagation use:trapFocus>

      {#if conflictState.mode === 'choose'}
        <div class="conflict-warn-icon">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
        </div>
        <div class="confirm-msg">{$t('conflictTitle')}</div>
        <div class="confirm-name">
          {#if conflictState.conflicts.length === 1}
            {conflictState.conflicts[0].name}
          {:else}
            {conflictState.conflicts.length} {$t('items')}
          {/if}
        </div>
        {#if conflictState.partial}
          <div class="conflict-partial">
            {$t('conflictPartial').replace('{size}', formatBytes(conflictState.partial.size)).replace('{total}', formatBytes(conflictState.partial.total))}
          </div>
        {/if}
        <div class="conflict-actions">
          {#if conflictState.partial}
            <button class="conflict-replace-btn" title={$t('conflictResumeHint')} on:click={() => resolveConflict('resume')}>{$t('resumeTransfer')}</button>
          {/if}
          <button class={conflictState.partial ? 'conflict-rename-btn' : 'conflict-replace-btn'} on:click={() => resolveConflict('replace')}>{$t('conflictReplace')}</button>
          <button class="conflict-rename-btn" on:click={() => resolveConflict('rename')}>{$t(conflictState.target.upload ? 'conflictRenameServer' : 'conflictRenameHost')}</button>
          <button class="conflict-rename-btn" on:click={() => resolveConflict('renameSource')}>{$t(conflictState.target.upload ? 'conflictRenameLocalThenUpload' : 'conflictRenameServerThenDownload')}</button>
          <button class="confirm-cancel-btn" on:click={() => conflictState = null}>{$t('cancel')}</button>
        </div>

      {:else if conflictState.mode === 'rename'}
        <div class="confirm-msg">{$t('conflictRenameTitle')}</div>
        {#if conflictState.total > 1}
          <div class="conflict-progress">{conflictState.index + 1} / {conflictState.total}</div>
        {/if}
        {#key conflictState.index}
          <input
            class="conflict-rename-input"
            type="text"
            bind:value={conflictState.inputVal}
            on:keydown={(e) => { if (e.key === 'Enter') confirmRename(); if (e.key === 'Escape') closeConflict(); }}
            use:selectBaseName={conflictState.entry?.isDir}
          />
        {/key}
        {#if conflictState.error}
          <div class="conflict-error">{conflictState.error}</div>
        {/if}
        <div class="confirm-actions">
          <button class="conflict-replace-btn" on:click={confirmRename} disabled={conflictState.busy}>{$t('save')}</button>
          <button class="confirm-cancel-btn" on:click={skipRename} disabled={conflictState.busy}>{$t('conflictSkip')}</button>
        </div>
      {/if}

    </div>
  </div>
{/if}

<!-- Rubber-band selection rectangle -->
{#if rubberBand}
  <div class="rubber-band" style="
    left: {Math.min(rubberBand.x1, rubberBand.x2)}px;
    top: {Math.min(rubberBand.y1, rubberBand.y2)}px;
    width: {Math.abs(rubberBand.x2 - rubberBand.x1)}px;
    height: {Math.abs(rubberBand.y2 - rubberBand.y1)}px;
  "></div>
{/if}

<style>
.browser {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  min-width: 0;
  background: var(--bg-primary);
  outline: none;
}

.browser.drag-over {
  box-shadow: inset 0 0 0 2px var(--accent);
}

.file-row.drag-target,
.tree-row.drag-target {
  background: var(--accent-subtle-bg);
  outline: 1px solid var(--accent);
  outline-offset: -1px;
}

.browser-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.side-label {
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  color: var(--accent);
  letter-spacing: 0.05em;
  white-space: nowrap;
}

.path-nav {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: 1;
  min-width: 0;
}

.path-edit-wrap {
  flex: 1;
  min-width: 0;
  position: relative;
}

.path-display {
  font-size: 12px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: text;
  border-radius: 3px;
  padding: 2px 4px;
}
.path-display:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}

.path-edit {
  width: 100%;
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 4px;
  color: var(--text-primary);
  font-size: 12px;
  padding: 2px 6px;
  outline: none;
  height: 24px;
}

.path-autocomplete {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 4px;
  box-shadow: 0 4px 16px rgba(0,0,0,0.3);
  z-index: 200;
  max-height: 200px;
  overflow-y: auto;
  margin-top: 2px;
}

.path-sugg {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  font-size: 12px;
  color: var(--text-primary);
  cursor: pointer;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.path-sugg:hover, .path-sugg.highlighted {
  background: var(--accent-subtle-bg);
  color: var(--accent);
}
.sugg-icon {
  width: 12px;
  height: 12px;
  flex-shrink: 0;
  color: var(--accent);
}

.browser-actions {
  display: flex;
  gap: 2px;
  flex-shrink: 0;
}

.icon-btn {
  width: 26px;
  height: 26px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.12s, color 0.12s;
  padding: 0;
}
.icon-btn:hover { background: var(--bg-button-hover); color: var(--text-primary); }
.icon-btn svg { width: 15px; height: 15px; }

.transfer-btn { color: var(--accent); }
.transfer-btn:hover { background: var(--accent-subtle-bg); color: var(--accent); }

.error-bar {
  background: var(--danger);
  color: white;
  font-size: 12px;
  padding: 4px 10px;
  flex-shrink: 0;
}

.paste-msg-bar {
  font-size: 12px;
  padding: 4px 10px;
  flex-shrink: 0;
  background: var(--danger);
  color: white;
}
.paste-msg-bar.paste-warn {
  background: #7a3a00;
  color: #ffd0a0;
}
.paste-msg-bar.paste-ok {
  background: #1a4a1a;
  color: #a0e8a0;
}

.new-folder-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.new-folder-target {
  color: var(--accent);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 40%;
  flex-shrink: 0;
}
.new-folder-row input {
  flex: 1;
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 4px;
  color: var(--text-primary);
  padding: 3px 8px;
  font-size: 12px;
  outline: none;
}
.new-folder-row button {
  background: var(--bg-button);
  border: 1px solid var(--border);
  border-radius: 4px;
  color: var(--text-secondary);
  padding: 3px 10px;
  font-size: 12px;
  cursor: pointer;
}

.search-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.search-row-icon {
  width: 14px;
  height: 14px;
  color: var(--text-muted);
  flex-shrink: 0;
}
.search-row input {
  flex: 1;
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 4px;
  color: var(--text-primary);
  padding: 3px 8px;
  font-size: 12px;
  outline: none;
  min-width: 0;
}
.icon-btn.small {
  width: 22px;
  height: 22px;
  flex-shrink: 0;
}
.icon-btn.small svg { width: 13px; height: 13px; }
.search-error { color: var(--danger); }
.search-error-detail { font-size: 11px; color: var(--text-muted); }
.search-truncated {
  font-size: 11px;
  color: var(--text-muted);
  padding: 4px 10px;
  border-bottom: 1px solid var(--border-subtle);
}

.search-row-spin {
  width: 14px;
  height: 14px;
  color: var(--accent);
  flex-shrink: 0;
}
.search-result-path {
  color: var(--text-muted);
  font-size: 11px;
  margin-left: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-list {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  -webkit-user-select: none;
  user-select: none;
}

.file-list-header {
  display: flex;
  gap: 8px;
  padding: 4px 10px;
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border);
  font-size: 11px;
  font-weight: 600;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  position: sticky;
  top: 0;
  z-index: 1;
}

.col-sortable { cursor: pointer; user-select: none; }
.col-sortable:hover { color: var(--text-primary); }
.sort-arr { color: var(--accent); font-size: 10px; }

.col-name { flex: 1; min-width: 0; }
.dir-size-running { color: var(--accent); animation: dir-size-pulse 1.2s ease-in-out infinite; }
@keyframes dir-size-pulse { 50% { opacity: 0.45; } }
.col-size { width: var(--size-col-w, 80px); text-align: right; flex-shrink: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.col-date { width: var(--date-col-w, 130px); text-align: right; flex-shrink: 0; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

/* Name column given a width by the user: columns no longer fill the panel, the
   list scrolls horizontally when they're wider than it */
.file-list.fixed-cols { overflow-x: auto; }
.fixed-cols .col-name { flex: 0 0 var(--name-col-w); }
.fixed-cols .file-row,
.fixed-cols .file-list-header { min-width: max-content; }

.file-list-header .col-name,
.file-list-header .col-size,
.file-list-header .col-date { position: relative; overflow: visible; }
.col-resizer {
  position: absolute;
  top: -4px;
  bottom: -4px;
  right: -8px;
  width: 8px;
  cursor: col-resize;
  z-index: 2;
}
.col-resizer::after {
  content: '';
  position: absolute;
  left: 3px;
  top: 4px;
  bottom: 4px;
  width: 2px;
  border-radius: 1px;
  background: var(--border);
  transition: background 0.12s;
}
.col-resizer:hover::after { background: var(--accent); }

.file-row .col-name { display: flex; align-items: center; }
.file-list-header .col-name { display: flex; align-items: center; gap: 4px; }

.file-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px;
  font-size: 13px;
  cursor: pointer;
  border-bottom: 1px solid var(--border-subtle);
  -webkit-user-select: none;
  user-select: none;
  transition: background 0.08s;
}
.file-row:hover { background: var(--bg-hover); }
/* Hold Delete to delete (v1.8.1 #162): red bar filling the row from left
   to right during the hold, then the row is deleted. */
.file-row.hold-delete, .tree-row.hold-delete { position: relative; }
.file-row.hold-delete::after, .tree-row.hold-delete::after {
  content: '';
  position: absolute;
  inset: 0;
  background: var(--danger);
  opacity: 0.35;
  transform-origin: left center;
  transform: scaleX(0);
  animation: hold-delete-fill var(--hold-ms, 2000ms) linear forwards;
  pointer-events: none;
}
@keyframes hold-delete-fill {
  to { transform: scaleX(1); }
}
/* Panel comparison - FileZilla's colours (yellow only here, green newer,
   red other size); the left bar stays visible on a selected row. */
.file-row.cmp-only  { background: var(--cmp-only-bg);  box-shadow: inset 3px 0 0 var(--cmp-only); }
.file-row.cmp-newer { background: var(--cmp-newer-bg); box-shadow: inset 3px 0 0 var(--cmp-newer); }
.file-row.cmp-size  { background: var(--cmp-size-bg);  box-shadow: inset 3px 0 0 var(--cmp-size); }
.file-row.cmp-only:hover, .file-row.cmp-newer:hover, .file-row.cmp-size:hover { filter: brightness(1.15); }
/* Aligned comparison: empty line where the name only exists on the other side */
.file-row.gap-row { cursor: default; pointer-events: none; }
.file-row.gap-row .file-icon { visibility: hidden; }
.file-row.selected { background: var(--accent-subtle-bg); }

.parent-row { color: var(--text-muted); }
.parent-row:hover { color: var(--text-primary); }
.parent-row.focused { background: var(--accent-subtle-bg); color: var(--accent); }

.file-icon { font-size: 14px; margin-right: 4px; flex-shrink: 0; }
.file-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; flex: 1; }
.is-dir .file-name { font-weight: 500; }

.fav-star-btn.on { color: var(--accent); }

.fav-block {
  display: flex;
  flex-direction: column;
  max-height: 35%;
  flex-shrink: 0;
  background: var(--bg-secondary);
  border-bottom: 2px solid var(--border);
}
.fav-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  background: none;
  border: none;
  color: var(--text-muted);
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  cursor: pointer;
  text-align: left;
  flex-shrink: 0;
}
.fav-header:hover { color: var(--text-primary); }
.fav-chevron { width: 12px; height: 12px; flex-shrink: 0; transform: rotate(90deg); transition: transform 0.12s; }
.fav-block.collapsed .fav-chevron { transform: none; }
.fav-header-star { display: flex; color: var(--accent); }
.fav-header-star svg { width: 12px; height: 12px; }
.fav-list { overflow-y: auto; min-height: 0; }
.fav-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 3px 10px 3px 18px;
  font-size: 13px;
  cursor: pointer;
  -webkit-user-select: none;
  user-select: none;
}
.fav-row:hover { background: var(--bg-hover); }
.fav-row.current .fav-name { color: var(--accent); }
.fav-name { white-space: nowrap; font-weight: 500; flex-shrink: 0; max-width: 50%; overflow: hidden; text-overflow: ellipsis; }
.fav-path { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 11px; color: var(--text-muted); }
.fav-remove-btn {
  background: none;
  border: none;
  color: var(--text-muted);
  font-size: 11px;
  padding: 0 4px;
  cursor: pointer;
  opacity: 0;
  flex-shrink: 0;
}
.fav-row:hover .fav-remove-btn { opacity: 1; }
.fav-remove-btn:hover { color: var(--danger); }

.rename-input {
  flex: 1;
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 3px;
  color: var(--text-primary);
  padding: 1px 6px;
  font-size: 13px;
  outline: none;
}

.empty {
  padding: 40px;
  text-align: center;
  color: var(--text-muted);
  font-size: 13px;
}

/* ── Context menu ── */
.context-menu {
  position: fixed;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 6px;
  box-shadow: 0 8px 24px rgba(0,0,0,0.3);
  z-index: 1000;
  overflow: hidden;
  min-width: 160px;
}
.context-menu button {
  display: flex; align-items: center; gap: 8px;
  width: 100%; background: none; border: none;
  color: var(--text-primary); padding: 8px 14px;
  font-size: 13px; text-align: left; cursor: pointer;
  transition: background 0.1s;
}
.context-menu button:hover:not(:disabled) { background: var(--bg-hover); }
.context-menu button:disabled { opacity: 0.45; cursor: default; }
.context-menu button svg { width: 14px; height: 14px; flex-shrink: 0; }
.context-menu button.danger { color: var(--danger); }
/* Transfer = the main action of the menu: accent colour (icon solid, label in
   gradient text when the gradient accent is on - never on the button itself,
   -webkit-text-fill-color would hide the SVG). */
.context-menu button.accent { color: var(--accent); font-weight: 600; }
.context-menu button.accent:hover { background: var(--accent-subtle-bg); }
:global(html[data-accent-gradient]) .context-menu button.accent .ctx-label {
  background: var(--accent-gradient);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}
.menu-sep { border: none; border-top: 1px solid var(--border); margin: 3px 0; }

/* ── Delete confirmation ── */
.confirm-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1100;
}
.confirm-box {
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 24px 28px;
  min-width: 280px;
  max-width: 90vw;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  box-shadow: 0 16px 48px rgba(0,0,0,0.4);
}
.confirm-icon svg { width: 36px; height: 36px; color: var(--danger); }
.confirm-icon-neutral svg { color: var(--accent); }
.confirm-msg { font-size: 15px; font-weight: 600; color: var(--text-primary); }
.confirm-name {
  font-size: 12px;
  color: var(--text-muted);
  background: var(--bg-hover);
  border-radius: 4px;
  padding: 3px 8px;
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.confirm-details {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  max-width: 100%;
}
.confirm-details summary {
  list-style: none;
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  user-select: none;
  transition: color 0.12s;
}
.confirm-details summary::-webkit-details-marker { display: none; }
.confirm-details summary:hover { color: var(--text-primary); }
.confirm-details summary:focus-visible { outline: 1px solid var(--accent); }
.confirm-details-chevron { width: 14px; height: 14px; flex-shrink: 0; transition: transform 0.15s; }
.confirm-details[open] .confirm-details-chevron { transform: rotate(90deg); }
.confirm-list {
  list-style: none;
  width: 320px;
  max-width: 100%;
  max-height: 220px;
  overflow-y: auto;
  background: var(--bg-primary);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 4px 0;
  text-align: left;
}
.confirm-list li {
  display: flex;
  align-items: flex-start;
  padding: 3px 10px;
  font-size: 12px;
  color: var(--text-secondary);
}
.confirm-list li.is-dir { font-weight: 500; }
.confirm-list-name { min-width: 0; overflow-wrap: anywhere; line-height: 1.4; }
.confirm-actions { display: flex; gap: 8px; margin-top: 4px; }
.confirm-del-btn {
  background: var(--danger); border: none; border-radius: 5px;
  color: white; padding: 7px 18px; font-size: 13px; font-weight: 500; cursor: pointer;
  display: flex; align-items: center; gap: 7px;
}
.confirm-del-btn:hover:not(:disabled) { background: var(--danger-hover); }
.confirm-del-btn:disabled { cursor: default; opacity: 0.85; }
.confirm-cancel-btn:disabled { cursor: default; opacity: 0.5; }
.del-spinner {
  width: 12px; height: 12px; flex-shrink: 0;
  border: 2px solid rgba(255,255,255,0.35); border-top-color: white; border-radius: 50%;
  animation: del-spin 0.75s linear infinite;
}
@keyframes del-spin { to { transform: rotate(360deg); } }
.confirm-cancel-btn {
  background: var(--bg-button); border: 1px solid var(--border); border-radius: 5px;
  color: var(--text-secondary); padding: 7px 18px; font-size: 13px; cursor: pointer;
}
.confirm-cancel-btn:hover:not(:disabled) { background: var(--bg-button-hover); }

/* ── Refresh animation ── */
.icon-btn.spinning svg {
  animation: spin-once 0.5s linear;
  transform-origin: center;
}
@keyframes spin-once {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* ── Conflict resolution ── */
.conflict-warn-icon svg { width: 36px; height: 36px; color: #f59e0b; }
.conflict-error {
  font-size: 12px;
  color: var(--danger);
  text-align: center;
}
.conflict-progress {
  font-size: 12px;
  color: var(--text-muted);
  margin-top: -4px;
}
.conflict-rename-input {
  width: 100%;
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 5px;
  color: var(--text-primary);
  font-size: 13px;
  padding: 6px 10px;
  outline: none;
  box-sizing: border-box;
}
.conflict-actions { display: flex; gap: 6px; flex-wrap: wrap; justify-content: center; margin-top: 4px; }
.conflict-replace-btn {
  background: var(--accent-bg); border: none; border-radius: 5px;
  color: white; padding: 7px 14px; font-size: 13px; font-weight: 500; cursor: pointer;
}
.conflict-replace-btn:hover { background: var(--accent-hover-bg); }
.conflict-rename-btn {
  background: var(--bg-button); border: 1px solid var(--border); border-radius: 5px;
  color: var(--text-secondary); padding: 7px 14px; font-size: 13px; cursor: pointer;
}
.conflict-rename-btn:hover { background: var(--bg-button-hover); }
.conflict-partial {
  font-size: 12px;
  color: var(--text-secondary);
  text-align: center;
  margin-top: -4px;
}

/* ── Tree view ── */
.tree-list {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  user-select: none;
}

.tree-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 32px;
  color: var(--text-muted);
}
/* Unsized inline SVGs fill their container under WebKit-GTK */
.tree-loading svg { width: 22px; height: 22px; flex-shrink: 0; }
.search-listed { font-size: 12px; }

.tree-row {
  display: flex;
  align-items: center;
  gap: 4px;
  height: 26px;
  padding-right: 10px;
  font-size: 13px;
  cursor: pointer;
  border-bottom: 1px solid var(--border-subtle);
  color: var(--text-primary);
  transition: background 0.08s;
  white-space: nowrap;
  overflow: hidden;
}
.tree-row:hover { background: var(--bg-hover); }
.tree-row.tree-active {
  background: var(--accent-subtle-bg);
  color: var(--accent);
  font-weight: 600;
}

.tree-toggle {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: none;
  border: none;
  color: var(--text-muted);
  cursor: pointer;
  padding: 0;
  border-radius: 3px;
  transition: color 0.1s, background 0.1s;
}
.tree-toggle:hover { color: var(--text-primary); background: var(--bg-button-hover); }
.tree-toggle svg { width: 14px; height: 14px; }
.tree-active .tree-toggle { color: var(--accent); }

.tree-leaf-dot {
  font-size: 16px;
  line-height: 1;
  color: var(--border);
}

.tree-name {
  overflow: hidden;
  text-overflow: ellipsis;
  flex: 1;
}

/* Name already taken while renaming: red input + message under it, red
   dashed outline on the entry that already has the name */
.rename-input.conflict,
.tree-rename-input.conflict,
.new-folder-row input.conflict {
  border-color: var(--danger);
  box-shadow: 0 0 0 1px var(--danger);
}
.file-row.renaming,
.tree-row.renaming { overflow: visible; }
.file-row.renaming .col-name,
.tree-row.renaming .tree-name { overflow: visible; position: relative; }
.file-row .rename-msg { left: 22px; }
/* The row grows to make room for the message: the rows under it stay readable */
.file-row.has-msg { padding-bottom: 28px; }
.tree-row.has-msg { height: 52px; padding-bottom: 26px; }
.rename-msg {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 20;
  padding: 2px 8px;
  border: 1px solid var(--danger);
  border-radius: 3px;
  background: var(--bg-secondary);
  color: var(--danger);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  pointer-events: none;
}
.new-folder-row button:disabled { opacity: 0.5; cursor: default; }
.new-item-msg {
  padding: 4px 10px 6px;
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border);
  color: var(--danger);
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}
.file-row.rename-dup,
.tree-row.rename-dup {
  outline: 1px dashed var(--danger);
  outline-offset: -2px;
}

.tree-rename-input {
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 3px;
  color: var(--text-primary);
  font-size: 13px;
  padding: 1px 5px;
  outline: none;
  width: 160px;
  max-width: 100%;
}

.tree-toggle-spacer {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}

.tree-file-row { color: var(--text-secondary); }
.tree-file-row:hover { color: var(--text-primary); }
.tree-file-row:hover .tree-transfer-btn { opacity: 1; }
.tree-selected { background: var(--accent-subtle-bg); color: var(--accent); }
.tree-selected .tree-transfer-btn { opacity: 1; }

.tree-file-size {
  font-size: 11px;
  color: var(--text-muted);
  flex-shrink: 0;
  margin-left: auto;
  padding-right: 4px;
}

.tree-transfer-btn {
  flex-shrink: 0;
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: none;
  border: none;
  color: var(--accent);
  cursor: pointer;
  border-radius: 3px;
  padding: 0;
  opacity: 0;
  transition: opacity 0.15s, background 0.1s;
}
.tree-transfer-btn svg { width: 14px; height: 14px; }
.tree-transfer-btn:hover { background: var(--accent-subtle-bg); }

.tree-spin {
  animation: tree-spin-anim 0.8s linear infinite;
  transform-origin: center;
}
@keyframes tree-spin-anim {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.icon-btn.active {
  color: var(--accent);
  background: var(--accent-subtle-bg);
}

/* ── Rubber band ── */
.rubber-band {
  position: fixed;
  border: 1px solid var(--accent);
  background: var(--accent-subtle-bg);
  pointer-events: none;
  z-index: 200;
}

/* ── Accent gradient mode ── */
:global(html[data-accent-gradient]) .side-label,
:global(html[data-accent-gradient]) .sort-arr {
  background: var(--accent-gradient);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}
</style>
