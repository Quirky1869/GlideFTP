package main

import (
	"strings"
	"testing"
)

func TestDecodeText(t *testing.T) {
	if s, ok := decodeText([]byte("bonjour\nça va ?"), false); !ok || s != "bonjour\nça va ?" {
		t.Fatalf("utf-8: %q %v", s, ok)
	}
	if s, ok := decodeText([]byte{0xEF, 0xBB, 0xBF, 'a'}, false); !ok || s != "a" {
		t.Fatalf("bom: %q %v", s, ok)
	}
	// "été" in Windows-1252 / Latin-1
	if s, ok := decodeText([]byte{0xE9, 't', 0xE9}, false); !ok || s != "été" {
		t.Fatalf("latin-1: %q %v", s, ok)
	}
	if _, ok := decodeText([]byte{0x89, 'P', 'N', 'G', 0, 0, 1}, false); ok {
		t.Fatal("binary with NUL taken for text")
	}
	// cut in the middle of "é" (0xC3 0xA9) at the end of a truncated read
	if s, ok := decodeText([]byte{'a', 0xC3}, true); !ok || s != "a" {
		t.Fatalf("truncated rune: %q %v", s, ok)
	}
}

func TestBuildPreview(t *testing.T) {
	if p := buildPreview("x.png", []byte{1, 2}, 2); p.Kind != "image" || !strings.HasPrefix(p.Data, "data:image/png;base64,") {
		t.Fatalf("image: %+v", p)
	}
	if p := buildPreview("x.png", []byte{1, 2}, 50<<20); p.Kind != "tooLarge" {
		t.Fatalf("big image: %+v", p)
	}
	if p := buildPreview("notes", []byte("hello"), 10<<20); p.Kind != "text" || !p.Truncated {
		t.Fatalf("truncated text: %+v", p)
	}
	if p := buildPreview("doc.PDF", []byte("%PDF-1.7\n"), 9); p.Kind != "pdf" || p.Data == "" {
		t.Fatalf("pdf: %+v", p)
	}
	if p := buildPreview("doc.pdf", []byte("%PDF-1.7\n"), 50<<20); p.Kind != "tooLarge" {
		t.Fatalf("big pdf: %+v", p)
	}
	if p := buildPreview("a.bin", []byte{0, 1, 2, 0}, 4); p.Kind != "unsupported" {
		t.Fatalf("binary: %+v", p)
	}
}
