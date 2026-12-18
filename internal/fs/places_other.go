//go:build !linux && !windows

package fs

import "os"

func userPlaces() []Place {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return keepDirs([]Place{{Kind: "home", Path: home}})
}

func drivePlaces() []Place {
	return []Place{{Kind: "drive", Path: "/", Name: "/"}}
}
