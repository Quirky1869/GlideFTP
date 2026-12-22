package main

// Folders of the site manager (v1.8.2 #183), storage in internal/sites/folders.go.
// Errors sent to the frontend are keys: folder_invalid_name, folder_exists,
// folder_into_itself.

// GetSiteFolders returns every folder path ("Work/Clients"), sorted.
func (a *App) GetSiteFolders() []string {
	return a.siteMgr.Folders()
}

// CreateSiteFolder adds name inside parent ("" = top level), returns its path.
func (a *App) CreateSiteFolder(parent, name string) (string, error) {
	return a.siteMgr.CreateFolder(parent, name)
}

// MoveSiteFolder renames or moves a folder with its sites and sub-folders.
func (a *App) MoveSiteFolder(from, to string) error {
	return a.siteMgr.MoveFolder(from, to)
}

// DeleteSiteFolder removes a folder. keepSites: its content moves up one
// level; else its sites are deleted too (with their stored passwords).
func (a *App) DeleteSiteFolder(folder string, keepSites bool) error {
	removed, err := a.siteMgr.DeleteFolder(folder, keepSites)
	for _, id := range removed {
		_ = a.vault.Delete(id)
	}
	return err
}

// MoveSite puts a site in folder, before the site beforeID ("" = last).
func (a *App) MoveSite(id, folder, beforeID string) error {
	return a.siteMgr.MoveSite(id, folder, beforeID)
}
