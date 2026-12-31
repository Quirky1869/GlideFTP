package main

import (
	"os"
	"path/filepath"
	"testing"

	"GlideFTP/internal/background"
	"GlideFTP/internal/sites"
)

// Exporting sites embeds only a "custom" site's picture, without touching
// the saved site; importing installs it again (v1.8.2 #188).
func TestSiteBackgroundExportImport(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	src := filepath.Join(t.TempDir(), "p.jpg")
	os.WriteFile(src, []byte("jpeg data"), 0o600)
	name, err := background.Install(src)
	if err != nil {
		t.Fatal(err)
	}
	own := background.Default()
	own.Image, own.Blur = name, 7
	home := background.Default()
	home.Smoke = 30
	saved := []sites.Site{{Name: "a", BgMode: "custom", Bg: &own}, {Name: "b", Bg: &home}, {Name: "c"}}
	list := append([]sites.Site(nil), saved...)
	embedSiteBackgrounds(list)
	if list[0].Bg.ImageData == "" || list[1].Bg.ImageData != "" || list[2].Bg != nil {
		t.Fatalf("embedded: %+v / %+v", list[0].Bg, list[1].Bg)
	}
	if own.ImageData != "" {
		t.Fatal("the saved site was changed")
	}

	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // the other computer
	t.Setenv("APPDATA", t.TempDir())
	s := list[0]
	unembedSiteBackground(&s)
	if s.Bg.ImageData != "" || s.Bg.Blur != 7 {
		t.Fatalf("imported: %+v", s.Bg)
	}
	if _, err := background.DataURL(s.Bg.Image); err != nil {
		t.Fatalf("picture not installed: %v", err)
	}
}
