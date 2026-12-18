//go:build linux

package fs

import (
	"bufio"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

// userPlaces: home + the XDG user folders, with their real (translated)
// names read from ~/.config/user-dirs.dirs (e.g. ~/Téléchargements), English
// names when that file doesn't say.
func userPlaces() []Place {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	dirs := map[string]string{
		"DESKTOP": "Desktop", "DOCUMENTS": "Documents", "DOWNLOAD": "Downloads",
		"PICTURES": "Pictures", "MUSIC": "Music", "VIDEOS": "Videos",
	}
	full := map[string]string{}
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if cfg == "" {
		cfg = filepath.Join(home, ".config")
	}
	if f, err := os.Open(filepath.Join(cfg, "user-dirs.dirs")); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if !strings.HasPrefix(line, "XDG_") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSuffix(strings.TrimPrefix(k, "XDG_"), "_DIR")
			v = strings.Trim(v, `"`)
			v = strings.Replace(v, "$HOME", home, 1)
			if v == home || !filepath.IsAbs(v) {
				continue // "$HOME" = folder disabled
			}
			full[k] = v
		}
		f.Close()
	}
	get := func(k string) string {
		if p, ok := full[k]; ok {
			return p
		}
		return filepath.Join(home, dirs[k])
	}
	return keepDirs([]Place{
		{Kind: "home", Path: home},
		{Kind: "desktop", Path: get("DESKTOP")},
		{Kind: "documents", Path: get("DOCUMENTS")},
		{Kind: "downloads", Path: get("DOWNLOAD")},
		{Kind: "pictures", Path: get("PICTURES")},
		{Kind: "music", Path: get("MUSIC")},
		{Kind: "videos", Path: get("VIDEOS")},
	})
}

// drivePlaces: "/" then the mounted disks (/run/media/<user>/*,
// /media/<user>/*, /media/*, /mnt/*).
func drivePlaces() []Place {
	out := []Place{{Kind: "drive", Path: "/", Name: "/"}}
	name := ""
	if u, err := user.Current(); err == nil {
		name = u.Username
	}
	if name != "" {
		out = append(out, subDirs(filepath.Join("/run/media", name))...)
		out = append(out, subDirs(filepath.Join("/media", name))...)
	}
	for _, p := range subDirs("/media") {
		if p.Name != name {
			out = append(out, p)
		}
	}
	out = append(out, subDirs("/mnt")...)
	return keepDirs(out)
}
