package sites

import (
	"testing"

	"GlideFTP/internal/background"
)

// A site keeps its effects in every mode, its picture only in "custom";
// setting the effects from Settings keeps the picture (v1.8.2 #188).
func TestSiteBackgroundEffects(t *testing.T) {
	m := newTestManager(t)
	bg := background.Default()
	bg.Image = "pic.png"
	bg.Blur = 5
	s, err := m.Create(Site{Name: "a", BgMode: "", Bg: &bg})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := m.GetByID(s.ID)
	if got.Bg == nil || got.Bg.Image != "" || got.Bg.Blur != 5 {
		t.Fatalf("home mode: %+v", got.Bg)
	}

	got.BgMode = "custom"
	got.Bg.Image = "own.png"
	if err := m.Update(got); err != nil {
		t.Fatal(err)
	}
	fx := background.Default()
	fx.Image = "ignored.png"
	fx.Blur = 12
	if err := m.SetBackgroundEffects(s.ID, fx); err != nil {
		t.Fatal(err)
	}
	got, _ = NewManager().GetByID(s.ID)
	if got.Bg.Image != "own.png" || got.Bg.Blur != 12 {
		t.Fatalf("after SetBackgroundEffects: %+v", got.Bg)
	}
}
