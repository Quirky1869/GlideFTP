package settings

import (
	"os"
	"path/filepath"
	"testing"
)

// A file of the first background form (one picture, scope "both") gets a
// connected background copied from the home one (v1.8.2 #188).
func TestLoadMigratesBackgroundScope(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	p := filepath.Join(dir, "GlideFTP", "settings.json")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(`{"background":{"image":"a.png","opacity":70,"blur":3},"backgroundScope":"both","backgroundCardOpacity":5}`), 0o600)
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !s.BackgroundConnectedOn || s.BackgroundConnected.Image != "a.png" || s.BackgroundConnected.Opacity != 70 || s.BackgroundConnected.Blur != 3 {
		t.Fatalf("connected background = %+v on=%v", s.BackgroundConnected, s.BackgroundConnectedOn)
	}
	if s.BackgroundScope != "" {
		t.Fatalf("scope kept: %q", s.BackgroundScope)
	}
	if s.BackgroundCardOpacity != 100 {
		t.Fatalf("card opacity out of range kept: %d", s.BackgroundCardOpacity)
	}
}
