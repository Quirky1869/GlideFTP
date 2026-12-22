// Folders of the site manager (v1.8.2 #183): the saved sites + the folder
// paths ("Work/Clients") turned into the rows shown in the list. No display
// here, so it can be tested on its own.
// Order: inside a folder, its sub-folders first (alphabetical, compareNames),
// then its sites in their saved (manual) order; the top level ends with the
// sites that have no folder.
import { compareNames } from './sortNames.js';

export const folderName = (p) => p.slice(p.lastIndexOf('/') + 1);
export const parentFolder = (p) => (p.includes('/') ? p.slice(0, p.lastIndexOf('/')) : '');
export const inFolder = (p, folder) => p === folder || p.startsWith(folder + '/');

// Every folder: the given ones, the sites' folders and all their parents.
export function allFolders(folders, sites) {
  const set = new Set();
  const add = (p) => { for (p = p || ''; p; p = parentFolder(p)) set.add(p); };
  (folders || []).forEach(add);
  (sites || []).forEach(s => add(s.folder));
  return [...set];
}

// Rows: { kind: 'folder', path, name, depth, open, count } (count = sites in
// it and its sub-folders) or { kind: 'site', site, depth }. closed = Set of
// folded folder paths (their content is not listed).
export function buildSiteRows(sites, folders, closed = new Set()) {
  const paths = allFolders(folders, sites);
  const children = new Map(); // parent -> sub-folder paths
  for (const p of paths) {
    const parent = parentFolder(p);
    if (!children.has(parent)) children.set(parent, []);
    children.get(parent).push(p);
  }
  for (const list of children.values()) list.sort((a, b) => compareNames(folderName(a), folderName(b)));
  const count = (p) => sites.filter(s => inFolder(s.folder || '', p)).length;

  const rows = [];
  const walk = (folder, depth) => {
    for (const p of children.get(folder) || []) {
      const open = !closed.has(p);
      rows.push({ kind: 'folder', path: p, name: folderName(p), depth, open, count: count(p) });
      if (open) walk(p, depth + 1);
    }
    for (const site of sites) {
      if ((site.folder || '') === folder) rows.push({ kind: 'site', site, depth });
    }
  };
  walk('', 0);
  return rows;
}

// Site ids inside a folder and its sub-folders (export selection).
export function siteIdsIn(sites, folder) {
  return sites.filter(s => inFolder(s.folder || '', folder)).map(s => s.id);
}
