package sites

// Folders of the site manager (v1.8.2 #185). A site keeps its folder as a
// path ("Work/Clients", "" = no folder). The folder list itself lives in
// site-folders.json so empty folders are kept; sites.json stays a plain
// array, which older GlideFTP versions can still read. Folders are shown in
// alphabetical order (frontend), sites keep their manual order inside them.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	ErrFolderName   = errors.New("folder_invalid_name")
	ErrFolderExists = errors.New("folder_exists")
	ErrFolderMove   = errors.New("folder_into_itself")
)

func foldersPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "GlideFTP", "site-folders.json"), nil
}

// NormalizeFolder trims every level of a folder path and drops empty ones:
// " Work / /Clients " -> "Work/Clients".
func NormalizeFolder(p string) string {
	var parts []string
	for _, seg := range strings.Split(p, "/") {
		if seg = strings.TrimSpace(seg); seg != "" {
			parts = append(parts, seg)
		}
	}
	return strings.Join(parts, "/")
}

// ParentFolder of "A/B/C" is "A/B", of "A" is "".
func ParentFolder(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i]
	}
	return ""
}

// inFolder: p is folder itself or one of its sub-folders.
func inFolder(p, folder string) bool {
	return p == folder || strings.HasPrefix(p, folder+"/")
}

// moveUnder rewrites p (inside from) so that from becomes to.
func moveUnder(p, from, to string) string {
	rest := strings.TrimPrefix(p, from)
	if to == "" {
		return strings.TrimPrefix(rest, "/")
	}
	return to + rest
}

func (m *Manager) loadFolders() {
	path, err := foldersPath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var list []string
	if json.Unmarshal(data, &list) == nil {
		m.folders = list
	}
}

func (m *Manager) saveFolders() error {
	path, err := foldersPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m.Folders(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// Folders returns every folder: the stored ones, the folders of the sites
// (an imported site can bring its own) and all their parents, sorted.
func (m *Manager) Folders() []string {
	set := map[string]bool{}
	add := func(p string) {
		for p = NormalizeFolder(p); p != ""; p = ParentFolder(p) {
			set[p] = true
		}
	}
	for _, f := range m.folders {
		add(f)
	}
	for _, s := range m.sites {
		add(s.Folder)
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) hasFolder(p string) bool {
	for _, f := range m.Folders() {
		if f == p {
			return true
		}
	}
	return false
}

// CreateFolder adds name inside parent ("" = top level).
func (m *Manager) CreateFolder(parent, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, "/") {
		return "", ErrFolderName
	}
	p := NormalizeFolder(parent + "/" + name)
	if m.hasFolder(p) {
		return "", ErrFolderExists
	}
	m.folders = append(m.Folders(), p)
	return p, m.saveFolders()
}

// MoveFolder moves (or renames) folder from to the path to, with its
// sub-folders and sites. Renaming = same parent, other name; moving by drag
// and drop = other parent, same name.
func (m *Manager) MoveFolder(from, to string) error {
	from, to = NormalizeFolder(from), NormalizeFolder(to)
	if from == "" || to == "" {
		return ErrFolderName
	}
	if from == to {
		return nil
	}
	if inFolder(to, from) {
		return ErrFolderMove
	}
	if m.hasFolder(to) {
		return ErrFolderExists
	}
	all := m.Folders()
	m.folders = m.folders[:0]
	for _, f := range all {
		if inFolder(f, from) {
			f = moveUnder(f, from, to)
		}
		m.folders = append(m.folders, f)
	}
	for i := range m.sites {
		if inFolder(m.sites[i].Folder, from) {
			m.sites[i].Folder = moveUnder(m.sites[i].Folder, from, to)
		}
	}
	if err := m.save(); err != nil {
		return err
	}
	return m.saveFolders()
}

// DeleteFolder removes folder. keepSites: its sites and sub-folders move up
// one level (into its parent); else its sites are deleted with it. Returns
// the IDs of the deleted sites (their passwords are removed by the caller).
func (m *Manager) DeleteFolder(folder string, keepSites bool) ([]string, error) {
	folder = NormalizeFolder(folder)
	if folder == "" {
		return nil, ErrFolderName
	}
	parent := ParentFolder(folder)
	all := m.Folders()
	m.folders = m.folders[:0]
	for _, f := range all {
		if f == folder {
			continue
		}
		if inFolder(f, folder) {
			if !keepSites {
				continue
			}
			f = moveUnder(f, folder, parent)
		}
		m.folders = append(m.folders, f)
	}
	var removed []string
	kept := m.sites[:0]
	for _, s := range m.sites {
		if inFolder(s.Folder, folder) {
			if !keepSites {
				removed = append(removed, s.ID)
				continue
			}
			s.Folder = moveUnder(s.Folder, folder, parent)
		}
		kept = append(kept, s)
	}
	m.sites = kept
	if err := m.save(); err != nil {
		return removed, err
	}
	return removed, m.saveFolders()
}

// MoveSite puts a site in folder, just before the site beforeID ("" = at
// the end of the list, i.e. last of its folder).
func (m *Manager) MoveSite(id, folder, beforeID string) error {
	folder = NormalizeFolder(folder)
	idx := -1
	for i, s := range m.sites {
		if s.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	m.folders = m.Folders() // the old folder stays even if it is now empty
	s := m.sites[idx]
	s.Folder = folder
	m.sites = append(m.sites[:idx], m.sites[idx+1:]...)
	pos := len(m.sites)
	for i, o := range m.sites {
		if o.ID == beforeID {
			pos = i
			break
		}
	}
	m.sites = append(m.sites[:pos], append([]Site{s}, m.sites[pos:]...)...)
	if err := m.save(); err != nil {
		return err
	}
	return m.saveFolders()
}
