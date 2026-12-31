package main

// Window background pictures (v1.8.2 #188), storage in internal/background.
// Error keys: background_too_big, background_unsupported, background_not_found.

import (
	"GlideFTP/internal/background"
	"GlideFTP/internal/sites"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// BackgroundFile is a picture just installed: its file name (kept in the
// settings or the site) and the picture as a data: URI for the preview.
type BackgroundFile struct {
	Name    string `json:"name"`
	DataURL string `json:"dataUrl"`
}

// ChooseBackground opens a file dialog and installs the picked picture.
// Empty Name = dialog cancelled.
func (a *App) ChooseBackground() (BackgroundFile, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Background",
		Filters: []runtime.FileFilter{{DisplayName: "Images", Pattern: background.Patterns()}},
	})
	if err != nil || path == "" {
		return BackgroundFile{}, err
	}
	name, err := background.Install(path)
	if err != nil {
		return BackgroundFile{}, err
	}
	url, err := background.DataURL(name)
	if err != nil {
		return BackgroundFile{}, err
	}
	return BackgroundFile{Name: name, DataURL: url}, nil
}

// GetBackgroundImage returns an installed picture as a data: URI.
func (a *App) GetBackgroundImage(name string) (string, error) {
	return background.DataURL(name)
}

// cleanupBackgrounds deletes the pictures neither the settings nor a site
// use any more (startup only).
func (a *App) cleanupBackgrounds() {
	keep := map[string]bool{}
	if a.appSettings != nil {
		keep[a.appSettings.Background.Image] = true
	}
	for _, s := range a.siteMgr.GetAll() {
		if s.Bg != nil && s.Bg.Image != "" {
			keep[s.Bg.Image] = true
		}
	}
	background.Cleanup(keep)
}

// SetSiteBackgroundEffects saves the effects of a site's background, its
// picture kept (Settings > Background > Connected, while connected to it).
func (a *App) SetSiteBackgroundEffects(siteID string, bg background.Background) error {
	return a.siteMgr.SetBackgroundEffects(siteID, bg.Normalize())
}

// embedSiteBackgrounds puts each exported site's own picture into its file
// (v1.8.2 #188); its effects are already in bg. Copies bg first: the sites
// handed by GetAll share it with the manager.
func embedSiteBackgrounds(list []sites.Site) {
	for i := range list {
		if list[i].Bg == nil {
			continue
		}
		b := *list[i].Bg
		if list[i].BgMode == "custom" {
			b.Embed()
		}
		list[i].Bg = &b
	}
}

// unembedSiteBackground installs the picture an imported site carries.
func unembedSiteBackground(s *sites.Site) {
	if s.Bg == nil {
		return
	}
	b := *s.Bg
	b.Unembed()
	s.Bg = &b
}
