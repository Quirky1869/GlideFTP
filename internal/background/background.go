// Package background: the window background picture (v1.8.2 #188) - one for
// the home screen (Settings) and one per saved site, so with several servers
// open the tab in front can be told at a glance. A picture is copied into
// <UserConfigDir>/GlideFTP/backgrounds/<random>.<ext>; settings and sites
// only keep its file name. The frontend gets it as a data: URI.
package background

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Background is a picture and its effects. Image "" = no picture.
type Background struct {
	Image      string `json:"image"`
	Opacity    int    `json:"opacity"`    // 0-100 %
	Blur       int    `json:"blur"`       // 0-40 px
	Brightness int    `json:"brightness"` // 0-200 %, 100 = unchanged
	Contrast   int    `json:"contrast"`   // 0-200 %
	Saturation int    `json:"saturation"` // 0-200 %
	Smoke      int    `json:"smoke"`      // 0-100 %: veil drawn over the picture
	SmokeColor string `json:"smokeColor"` // "#rrggbb" or "accent"
	SmokeStyle string `json:"smokeStyle"` // flat | gradient (top to bottom) | vignette (edges)
	Fit        string `json:"fit"`        // cover | contain | center | tile
	Tile       int    `json:"tile"`       // tile mode: width of one tile, 40-1200 px
	// The picture itself as a data: URI, only inside export files (sites or
	// settings): set by Embed, turned back into an installed file by Unembed.
	ImageData string `json:"imageData,omitempty"`
}

// Default effects for a new picture: shown as is, no veil.
func Default() Background {
	return Background{Opacity: 100, Brightness: 100, Contrast: 100, Saturation: 100, SmokeColor: "#000000", SmokeStyle: "flat", Fit: "cover", Tile: 240}
}

func clamp(v, lo, hi, def int) int {
	if v < lo || v > hi {
		return def
	}
	return v
}

// Normalize puts every value back in its range (hand-edited or older file).
func (b Background) Normalize() Background {
	d := Default()
	b.Image = filepath.Base(strings.TrimSpace(b.Image))
	if b.Image == "." || b.Image == string(filepath.Separator) {
		b.Image = ""
	}
	b.Opacity = clamp(b.Opacity, 0, 100, d.Opacity)
	b.Blur = clamp(b.Blur, 0, 40, d.Blur)
	b.Brightness = clamp(b.Brightness, 0, 200, d.Brightness)
	b.Contrast = clamp(b.Contrast, 0, 200, d.Contrast)
	b.Saturation = clamp(b.Saturation, 0, 200, d.Saturation)
	b.Smoke = clamp(b.Smoke, 0, 100, d.Smoke)
	if b.SmokeColor == "accent" {
		// the app's accent colour, followed live by the frontend
	} else if len(b.SmokeColor) != 7 || b.SmokeColor[0] != '#' {
		b.SmokeColor = d.SmokeColor
	} else if _, err := hex.DecodeString(b.SmokeColor[1:]); err != nil {
		b.SmokeColor = d.SmokeColor
	}
	switch b.SmokeStyle {
	case "flat", "gradient", "vignette":
	default:
		b.SmokeStyle = d.SmokeStyle
	}
	switch b.Fit {
	case "cover", "contain", "center", "tile":
	default:
		b.Fit = d.Fit
	}
	b.Tile = clamp(b.Tile, 40, 1200, d.Tile)
	b.ImageData = ""
	return b
}

// MaxBytes: the picture goes to the WebView as base64 (+1/3).
const MaxBytes = 25 << 20

var mimes = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
	".gif":  "image/gif",
	".bmp":  "image/bmp",
	".avif": "image/avif",
}

// Extensions accepted by the file dialog ("*.jpg;*.png;...").
func Patterns() string {
	var p []string
	for ext := range mimes {
		p = append(p, "*"+ext)
	}
	return strings.Join(p, ";")
}

var (
	ErrTooBig      = errors.New("background_too_big")
	ErrUnsupported = errors.New("background_unsupported")
	ErrNotFound    = errors.New("background_not_found")
)

// Dir is <UserConfigDir>/GlideFTP/backgrounds.
func Dir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "GlideFTP", "backgrounds"), nil
}

// Install copies a picture into Dir under a new random name and returns it.
func Install(src string) (string, error) {
	ext := strings.ToLower(filepath.Ext(src))
	if _, ok := mimes[ext]; !ok {
		return "", ErrUnsupported
	}
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	if info.Size() > MaxBytes {
		return "", ErrTooBig
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	name := hex.EncodeToString(buf) + ext
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(filepath.Join(dir, name))
		return "", err
	}
	return name, out.Close()
}

// DataURL returns an installed picture as a data: URI.
func DataURL(name string) (string, error) {
	name = filepath.Base(name)
	mime, ok := mimes[strings.ToLower(filepath.Ext(name))]
	if !ok {
		return "", ErrUnsupported
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return "", ErrNotFound
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// Cleanup deletes the pictures nobody uses any more (keep = names in use).
// Run at startup only: a picture picked in a form that is not saved yet is
// never deleted under it.
func Cleanup(keep map[string]bool) {
	dir, err := Dir()
	if err != nil {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() && !keep[e.Name()] {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// InstallDataURL installs a picture carried by an export file (a data: URI)
// and returns its file name. Named after its contents, so importing the same
// picture again (or one already there) reuses the file.
func InstallDataURL(u string) (string, error) {
	rest, ok := strings.CutPrefix(u, "data:")
	if !ok {
		return "", ErrUnsupported
	}
	mime, payload, ok := strings.Cut(rest, ";base64,")
	if !ok {
		return "", ErrUnsupported
	}
	ext := ""
	for e, m := range mimes {
		if m == mime && (ext == "" || e == ".jpg") {
			ext = e
		}
	}
	if ext == "" {
		return "", ErrUnsupported
	}
	if base64.StdEncoding.DecodedLen(len(payload)) > MaxBytes+3 {
		return "", ErrTooBig
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", ErrUnsupported
	}
	if len(data) > MaxBytes {
		return "", ErrTooBig
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:12]) + ext
	p := filepath.Join(dir, name)
	if _, err := os.Stat(p); err == nil {
		return name, nil
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return name, os.Rename(tmp, p)
}

// Embed puts the picture into ImageData for an export file (nothing when
// there is no picture or its file is gone).
func (b *Background) Embed() {
	b.ImageData = ""
	if b.Image == "" {
		return
	}
	if u, err := DataURL(b.Image); err == nil {
		b.ImageData = u
	}
}

// Unembed installs the picture of an imported file and points Image at it.
// If it cannot be installed, the name read from the file is kept (the
// picture may already be on this computer).
func (b *Background) Unembed() {
	if b.ImageData != "" {
		if name, err := InstallDataURL(b.ImageData); err == nil {
			b.Image = name
		}
	}
	b.ImageData = ""
}
