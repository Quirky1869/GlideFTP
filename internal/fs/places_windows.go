//go:build windows

package fs

import (
	"os"

	"golang.org/x/sys/windows"
)

// userPlaces: the known folders, with their real location (moved to OneDrive
// or another drive included).
func userPlaces() []Place {
	known := func(id *windows.KNOWNFOLDERID) string {
		p, err := windows.KnownFolderPath(id, 0)
		if err != nil {
			return ""
		}
		return p
	}
	home := known(windows.FOLDERID_Profile)
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return keepDirs([]Place{
		{Kind: "home", Path: home},
		{Kind: "desktop", Path: known(windows.FOLDERID_Desktop)},
		{Kind: "documents", Path: known(windows.FOLDERID_Documents)},
		{Kind: "downloads", Path: known(windows.FOLDERID_Downloads)},
		{Kind: "pictures", Path: known(windows.FOLDERID_Pictures)},
		{Kind: "music", Path: known(windows.FOLDERID_Music)},
		{Kind: "videos", Path: known(windows.FOLDERID_Videos)},
	})
}

// drivePlaces: every drive letter in use (C:\, D:\...). Empty card readers /
// DVD drives are left out by keepDirs (os.Stat fails, nothing to open).
func drivePlaces() []Place {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var out []Place
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		l := string(rune('A' + i))
		out = append(out, Place{Kind: "drive", Path: l + `:\`, Name: l + ":"})
	}
	return keepDirs(out)
}
