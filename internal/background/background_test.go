package background

import (
	"os"
	"testing"
)

func TestNormalize(t *testing.T) {
	b := Background{Image: "../../etc/x.png", Opacity: 150, Blur: -1, Brightness: 300, Contrast: 50,
		Saturation: 0, Smoke: 40, SmokeColor: "red", SmokeStyle: "?", Fit: "stretch"}.Normalize()
	if b.Image != "x.png" || b.Opacity != 100 || b.Blur != 0 || b.Brightness != 100 || b.Contrast != 50 ||
		b.Saturation != 0 || b.Smoke != 40 || b.SmokeColor != "#000000" || b.SmokeStyle != "flat" || b.Fit != "cover" {
		t.Fatalf("%+v", b)
	}
	if c := (Background{SmokeColor: "accent"}).Normalize(); c.SmokeColor != "accent" {
		t.Fatalf("accent lost: %q", c.SmokeColor)
	}
	if c := (Background{SmokeColor: "#12ab9f"}).Normalize(); c.SmokeColor != "#12ab9f" {
		t.Fatalf("colour lost: %q", c.SmokeColor)
	}
}

func TestInstallAndDataURL(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	src := t.TempDir() + "/pic.PNG"
	if err := writeFile(src, []byte("png!")); err != nil {
		t.Fatal(err)
	}
	name, err := Install(src)
	if err != nil {
		t.Fatal(err)
	}
	url, err := DataURL(name)
	if err != nil || url != "data:image/png;base64,cG5nIQ==" {
		t.Fatalf("%q %v", url, err)
	}
	if _, err := Install(t.TempDir() + "/x.txt"); err != ErrUnsupported {
		t.Fatalf("txt: %v", err)
	}
	Cleanup(map[string]bool{})
	if _, err := DataURL(name); err != ErrNotFound {
		t.Fatalf("after cleanup: %v", err)
	}
}

func writeFile(p string, b []byte) error { return os.WriteFile(p, b, 0o600) }

// A picture embedded in an export file comes back as an installed file on
// another computer (empty config dir), named after its contents.
func TestEmbedUnembed(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	src := t.TempDir() + "/p.png"
	os.WriteFile(src, []byte("\x89PNG fake"), 0o600)
	name, err := Install(src)
	if err != nil {
		t.Fatal(err)
	}
	b := Background{Image: name, Blur: 4}
	b.Embed()
	if b.ImageData == "" {
		t.Fatal("not embedded")
	}

	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // the other computer
	t.Setenv("APPDATA", t.TempDir())
	b.Unembed()
	if b.ImageData != "" || b.Image == name {
		t.Fatalf("after Unembed: %+v", b)
	}
	if _, err := DataURL(b.Image); err != nil {
		t.Fatalf("installed picture: %v", err)
	}
	again := Background{Image: "x.png", ImageData: "data:image/png;base64,iVBORyBmYWtl"}
	again.Unembed()
	if again.Image != b.Image {
		t.Fatalf("same picture got a new name: %s vs %s", again.Image, b.Image)
	}
	if (Background{ImageData: "x"}).Normalize().ImageData != "" {
		t.Fatal("Normalize keeps ImageData")
	}
}
