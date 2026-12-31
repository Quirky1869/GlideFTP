import { writable, get } from 'svelte/store';
import { EventsOn } from '../../wailsjs/runtime/runtime.js';
import {
  Connect, ConnectAdditional, Disconnect, GetConnectionStatus,
  ConnectToSite, ConnectToSiteAdditional, ConnectWithPassword,
  GetConnections, SwitchConnection, CloseConnection,
  RemoteListDir, RemoteMkDir, RemoteDelete, RemoteRename, RemoteCopy, RemoteCopyDir, RemoteSearch, CancelSearch,
  LocalListDir, LocalMkDir, LocalDelete, LocalRename, LocalCopy, LocalSearch,
  GetLocalHome, GetLocalParent, ExpandLocalPath,
} from '../../wailsjs/go/main/App.js';
import { favKey, favoritesRenamed, favoritesDeleted } from './favorites.js';
import { guardTransfers } from './transferGuard.js';

// 'disconnected' | 'connecting' | 'connected'
export const connectionStatus = writable('disconnected');
export const connectionError = writable('');
export const activeConnectionConfig = writable(null);


// Multi-connection state.
// Each entry: { id, name, host, protocol, port, user, remotePath }
export const connections = writable([]);
export const activeConnectionId = writable(null);

export const localPath = writable('');
export const localEntries = writable([]);
export const localSelected = writable([]);

export const remotePath = writable('/');
export const remoteEntries = writable([]);
export const remoteSelected = writable([]);

export async function initLocalDir(startDir) {
  const dir = startDir ? await ExpandLocalPath(startDir) : await GetLocalHome();
  localPath.set(dir);
  await refreshLocal(dir);
}

// Throws when the folder can't be listed, so the panel can show the error.
export async function navigateLocal(path) {
  const entries = await LocalListDir(path);
  localPath.set(path);
  localEntries.set(entries || []);
  localSelected.set([]);
}

export async function refreshLocal(path) {
  try {
    await navigateLocal(path);
  } catch (e) {
    console.error('Local list error', e);
  }
}

export async function navigateLocalUp(currentPath) {
  const parent = await GetLocalParent(currentPath);
  if (parent && parent !== currentPath) {
    await navigateLocal(parent);
  }
}

export async function refreshRemote(path) {
  try {
    const entries = await RemoteListDir(path);
    remotePath.set(path);
    remoteEntries.set(entries || []);
    remoteSelected.set([]);
    // Keep the stored remotePath in sync for the active tab
    const id = get(activeConnectionId);
    if (id) {
      connections.update(cs => cs.map(c => c.id === id ? { ...c, remotePath: path } : c));
    }
  } catch (e) {
    console.error('Remote list error', e);
    try {
      const status = await GetConnectionStatus();
      if (status !== 'connected') {
        connectionStatus.set('disconnected');
        remoteEntries.set([]);
        remotePath.set('/');
      }
    } catch {}
    throw e;
  }
}

// ── Helpers ──────────────────────────────────────────────────────────────────

function entryFromInfo(info) {
  return {
    id:       info.id,
    name:     info.name,
    host:     info.host,
    protocol: info.protocol,
    port:     info.port,
    user:     info.user,
    siteId:   info.siteId || '',
    remotePath: '/',
  };
}

function configFromInfo(info) {
  return { protocol: info.protocol, host: info.host, port: info.port, user: info.user };
}

function clearRemoteState() {
  remoteEntries.set([]);
  remotePath.set('/');
  remoteSelected.set([]);
  activeConnectionConfig.set(null);
}

// ── Direct connect (ConnectionBar) ───────────────────────────────────────────

export async function connect(cfg) {
  connectionStatus.set('connecting');
  connectionError.set('');
  try {
    const info = await Connect(cfg);
    const oldId = get(activeConnectionId);
    connectionStatus.set('connected');
    activeConnectionConfig.set(configFromInfo(info));
    connections.update(cs => {
      const without = cs.filter(c => c.id !== oldId);
      return [...without, entryFromInfo(info)];
    });
    activeConnectionId.set(info.id);
    await refreshRemote('/');
  } catch (e) {
    connectionStatus.set('disconnected');
    connectionError.set(e?.toString() || 'Connection failed');
    throw e;
  }
}

// ── Disconnect all ───────────────────────────────────────────────────────────

// Returns false when the user kept the connections (transfers question
// answered "Cancel") - nothing changed then.
export async function disconnect() {
  if (!(await guardTransfers(get(connections).map(c => c.id)))) return false;
  await Disconnect();
  connectionStatus.set('disconnected');
  connections.set([]);
  activeConnectionId.set(null);
  clearRemoteState();
  return true;
}

// ── Connect via saved site (replace active) ──────────────────────────────────

// Replaces the active connection: returns false (nothing done) when the
// user cancelled the transfers question for it.
export async function connectBySite(id, config = null) {
  const oldId = get(activeConnectionId);
  if (!(await guardTransfers([oldId]))) return false;
  connectionStatus.set('connecting');
  connectionError.set('');
  try {
    const info = await ConnectToSite(id);
    connectionStatus.set('connected');
    activeConnectionConfig.set(config || configFromInfo(info));
    connections.update(cs => {
      const without = cs.filter(c => c.id !== oldId);
      return [...without, entryFromInfo(info)];
    });
    activeConnectionId.set(info.id);
    return true;
  } catch (e) {
    connectionStatus.set('disconnected');
    connectionError.set(e?.toString() || 'Connection failed');
    throw e;
  }
}

// Replaces the active connection: returns false (nothing done) when the
// user cancelled the transfers question for it.
export async function connectBySiteWithPassword(id, password, config = null) {
  const oldId = get(activeConnectionId);
  if (!(await guardTransfers([oldId]))) return false;
  connectionStatus.set('connecting');
  connectionError.set('');
  try {
    const info = await ConnectWithPassword(id, password);
    connectionStatus.set('connected');
    activeConnectionConfig.set(config || configFromInfo(info));
    connections.update(cs => {
      const without = cs.filter(c => c.id !== oldId);
      return [...without, entryFromInfo(info)];
    });
    activeConnectionId.set(info.id);
    return true;
  } catch (e) {
    connectionStatus.set('disconnected');
    connectionError.set(e?.toString() || 'Connection failed');
    throw e;
  }
}

// ── Direct connect (keep existing connections, no saved site) ────────────────

export async function addConnectionAdHoc(cfg) {
  connectionStatus.set('connecting');
  connectionError.set('');
  try {
    const info = await ConnectAdditional(cfg);
    connectionStatus.set('connected');
    activeConnectionConfig.set(configFromInfo(info));
    connections.update(cs => [...cs, entryFromInfo(info)]);
    activeConnectionId.set(info.id);
    await refreshRemote('/');
  } catch (e) {
    const conns = get(connections);
    connectionStatus.set(conns.length > 0 ? 'connected' : 'disconnected');
    connectionError.set(e?.toString() || 'Connection failed');
    throw e;
  }
}

// ── Connect via saved site (keep existing connections) ───────────────────────

export async function addConnection(siteId, overridePassword = '') {
  connectionStatus.set('connecting');
  connectionError.set('');
  try {
    const info = await ConnectToSiteAdditional(siteId, overridePassword);
    connectionStatus.set('connected');
    activeConnectionConfig.set(configFromInfo(info));
    connections.update(cs => [...cs, entryFromInfo(info)]);
    activeConnectionId.set(info.id);
    await refreshRemote('/');
  } catch (e) {
    // Restore to connected if we still have open connections
    const conns = get(connections);
    connectionStatus.set(conns.length > 0 ? 'connected' : 'disconnected');
    connectionError.set(e?.toString() || 'Connection failed');
    throw e;
  }
}

// ── Switch to a different open connection (tab click) ────────────────────────

export async function switchTab(id) {
  const conns = get(connections);
  const conn = conns.find(c => c.id === id);
  if (!conn) return;

  // Persist current path in the connections store before switching
  const currentId = get(activeConnectionId);
  const currentPath = get(remotePath);
  connections.update(cs => cs.map(c => c.id === currentId ? { ...c, remotePath: currentPath } : c));

  await SwitchConnection(id);
  activeConnectionId.set(id);
  activeConnectionConfig.set(configFromInfo(conn));
  await refreshRemote(conn.remotePath || '/');
}

// ── Close a single connection tab ────────────────────────────────────────────

// Returns false when the user kept the tab (transfers question answered
// "Cancel"). force: no question (connection already lost - its transfers
// were put aside by the backend).
export async function closeTab(id, { force = false } = {}) {
  if (!force && !(await guardTransfers([id]))) return false;
  const currentId = get(activeConnectionId);
  await CloseConnection(id);
  connections.update(cs => cs.filter(c => c.id !== id));

  const remaining = get(connections);
  if (remaining.length === 0) {
    connectionStatus.set('disconnected');
    activeConnectionId.set(null);
    clearRemoteState();
  } else if (currentId === id) {
    // Was active - switch to the last remaining tab
    const next = remaining[remaining.length - 1];
    activeConnectionId.set(next.id);
    activeConnectionConfig.set(configFromInfo(next));
    await refreshRemote(next.remotePath || '/');
  }
  return true;
}

// ── Local FS helpers (unchanged) ─────────────────────────────────────────────

export async function localMkDir(path)               { await LocalMkDir(path); }
export async function localDelete(path)               { await LocalDelete(path); favoritesDeleted('local', path).catch(() => {}); }
export async function localRename(oldPath, newPath)   { await LocalRename(oldPath, newPath); favoritesRenamed('local', oldPath, newPath).catch(() => {}); }
export async function localCopy(srcPath, destPath)    { await LocalCopy(srcPath, destPath); }
export async function remoteMkDir(path)               { await RemoteMkDir(path); }
export async function remoteDelete(path)              { await RemoteDelete(path); favoritesDeleted(remoteFavKey(), path).catch(() => {}); }
export async function remoteRename(oldPath, newPath)  { await RemoteRename(oldPath, newPath); favoritesRenamed(remoteFavKey(), oldPath, newPath).catch(() => {}); }
// Remote deletes and renames always act on the active connection.
const remoteFavKey = () => favKey('remote', get(activeConnectionConfig));
export async function remoteCopy(srcPath, destPath)   { await RemoteCopy(srcPath, destPath); }
export async function remoteCopyDir(srcPath, destPath) { await RemoteCopyDir(srcPath, destPath); }
export async function localSearch(path, query, recursive)  { return await LocalSearch(path, query, recursive); }
// Returns { entries, truncated }; rejects with 'cancelled' when superseded by a
// newer search. onProgress({ entries, listed }) receives the matches as they are
// found (backend "search:progress" events, tagged with this search's id).
let remoteSearchCounter = 0;
export async function remoteSearch(path, query, recursive, onProgress) {
  const id = `rs-${Date.now()}-${++remoteSearchCounter}`;
  const off = onProgress ? EventsOn('search:progress', (p) => { if (p.id === id) onProgress(p); }) : null;
  try {
    return await RemoteSearch(id, path, query, recursive);
  } finally {
    if (off) off();
  }
}
export function cancelRemoteSearch() { CancelSearch(); }

// Intra-panel clipboard: { entries: [{path, name, isDir}], operation: 'copy'|'cut', side: 'local'|'remote' }
export const clipboard = writable(null);
