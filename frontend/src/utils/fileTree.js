// Tree view of a file panel: the flat list of visible nodes (folders and
// files, children right after their parent) and the folder listings already
// fetched. No display here - FileBrowser / TreeView render it.
//
//   const tree = createFileTree({ list, compare });
//   $tree                      → [{ path, name, depth, isDir, size, modTime, expanded, loading, leaf }]
//   await tree.load(path)      → reload from "/" and unfold the folders leading to path
//
// list(dir) returns the entries of a folder (rejects on error = empty folder),
// compare(a, b) sorts names; both are read at each call, so a changed sort
// setting applies to the next listing.
import { writable } from 'svelte/store';

export function parentDir(entryPath) {
  const idx = entryPath.lastIndexOf('/');
  if (idx <= 0) return '/';
  return entryPath.substring(0, idx);
}

export function createFileTree({ list, compare }) {
  const store = writable([]);
  let nodes = [];
  let loaded = new Set();
  let childrenMap = {};

  function set(next) {
    nodes = next;
    store.set(nodes);
  }

  function toNodes(entries, depth) {
    return entries.map(e => ({
      path: e.path, name: e.name, depth, isDir: e.isDir,
      size: e.size, modTime: e.modTime,
      expanded: false, loading: false, leaf: !e.isDir,
    }));
  }

  // Folders first then files, each sorted; cached until forgotten.
  async function fetchChildren(dirPath) {
    if (loaded.has(dirPath)) return childrenMap[dirPath] || [];
    try {
      const entries = await list(dirPath);
      const dirs  = (entries || []).filter(e =>  e.isDir).sort(compare);
      const files = (entries || []).filter(e => !e.isDir).sort(compare);
      const all = [...dirs, ...files];
      childrenMap[dirPath] = all;
      loaded.add(dirPath);
      return all;
    } catch {
      childrenMap[dirPath] = [];
      loaded.add(dirPath);
      return [];
    }
  }

  function forget(dirPath) {
    loaded.delete(dirPath);
    delete childrenMap[dirPath];
  }

  async function load(currentPath) {
    set([]);
    loaded = new Set();
    childrenMap = {};
    const roots = await fetchChildren('/');
    set(toNodes(roots, 0));
    await expandTo(currentPath);
  }

  // Unfolds every ancestor of targetPath (not the folder itself).
  async function expandTo(targetPath) {
    if (!targetPath || targetPath === '/') return;
    const parts = targetPath.split('/').filter(Boolean);
    let current = '';
    for (let i = 0; i < parts.length - 1; i++) {
      current += '/' + parts[i];
      const idx = nodes.findIndex(n => n.path === current);
      if (idx !== -1 && !nodes[idx].expanded) {
        await expand(idx);
      }
    }
  }

  async function expand(idx) {
    if (nodes[idx].loading || nodes[idx].leaf) return;
    set(nodes.map((n, i) => i === idx ? { ...n, loading: true } : n));
    const node = nodes[idx];
    const children = await fetchChildren(node.path);
    const childNodes = toNodes(children, node.depth + 1);
    const next = [
      ...nodes.slice(0, idx + 1),
      ...childNodes,
      ...nodes.slice(idx + 1),
    ];
    next[idx] = { ...next[idx], loading: false, expanded: true, leaf: childNodes.length === 0 };
    set(next);
  }

  function collapse(idx) {
    if (!nodes[idx].expanded) return;
    const depth = nodes[idx].depth;
    let end = idx + 1;
    while (end < nodes.length && nodes[end].depth > depth) end++;
    const next = [
      ...nodes.slice(0, idx + 1),
      ...nodes.slice(end),
    ];
    next[idx] = { ...next[idx], expanded: false };
    set(next);
  }

  async function toggle(idx) {
    const node = nodes[idx];
    if (node.loading || node.leaf) return;
    if (node.expanded) collapse(idx);
    else await expand(idx);
  }

  // Lists one folder again without collapsing the rest ("/" = everything,
  // then unfolds down to currentPath).
  async function refreshDir(dirPath, currentPath) {
    forget(dirPath);
    if (dirPath === '/' || dirPath === '') {
      await load(currentPath);
      return;
    }
    const idx = nodes.findIndex(n => n.path === dirPath && n.isDir);
    if (idx === -1 || !nodes[idx].expanded) return;
    const depth = nodes[idx].depth;
    let end = idx + 1;
    while (end < nodes.length && nodes[end].depth > depth) end++;
    const next = [...nodes.slice(0, idx + 1), ...nodes.slice(end)];
    next[idx] = { ...next[idx], expanded: false, leaf: false };
    set(next);
    await expand(idx);
  }

  // Deleted / moved away: drop the nodes (and a folder's whole content).
  function removeEntries(entries) {
    set(nodes.filter(n =>
      !entries.some(e => e.path === n.path || (e.isDir && n.path.startsWith(e.path + '/')))
    ));
    entries.forEach(e => forget(parentDir(e.path)));
  }

  // Renamed in place: new name / paths, the listings involved are re-read later.
  function renamed(oldPath, newPath, newName, isDir) {
    set(nodes.map(n => {
      if (n.path === oldPath) return { ...n, name: newName, path: newPath };
      if (n.path.startsWith(oldPath + '/')) return { ...n, path: newPath + n.path.slice(oldPath.length) };
      return n;
    }));
    forget(parentDir(oldPath));
    if (isDir) forget(oldPath);
  }

  return {
    subscribe: store.subscribe,
    load,
    toggle,
    refreshDir,
    removeEntries,
    renamed,
  };
}
