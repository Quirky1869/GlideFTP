package main

// Usual local locations (home, Desktop, Documents..., drives / mounted disks)
// listed under the local path bar and the Settings "Default local directory"
// field (v1.8.1 #161). Read on each call: a disk plugged in since is listed.

import localfs "GlideFTP/internal/fs"

func (a *App) GetLocalPlaces() []localfs.Place {
	return localfs.Places()
}
