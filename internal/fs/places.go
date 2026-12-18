package fs

import (
	"os"
	"path/filepath"
	"sort"
)

// Place is a usual local location offered in the local path bar and in
// Settings > Default local directory (v1.8.1 #161).
// Kind: home, desktop, documents, downloads, pictures, music, videos, drive.
// The frontend translates the kind; Name is only set for drives / mounted
// disks (label shown as is).
type Place struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
	Name string `json:"name,omitempty"`
}

// Places returns the user's folders that exist, then the drives / disks.
func Places() []Place {
	out := userPlaces()
	return append(out, drivePlaces()...)
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// keepDirs keeps the places that exist, once each, in the given order.
func keepDirs(in []Place) []Place {
	seen := map[string]bool{}
	var out []Place
	for _, p := range in {
		if p.Path == "" || seen[p.Path] || !isDir(p.Path) {
			continue
		}
		seen[p.Path] = true
		out = append(out, p)
	}
	return out
}

// subDirs lists the folders inside dir (mounted disks), sorted by name.
func subDirs(dir string) []Place {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Place
	for _, e := range ents {
		p := filepath.Join(dir, e.Name())
		if isDir(p) { // follows symlinks, unlike e.IsDir()
			out = append(out, Place{Kind: "drive", Path: p, Name: e.Name()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
