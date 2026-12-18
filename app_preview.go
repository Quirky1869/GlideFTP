package main

// Quick preview (Space in a file panel, v1.8.1 #166): an image, a PDF or the
// start of a text file shown inside GlideFTP, without opening another application.
// Images travel as data: URIs (WebKitGTK only loads media from http/file/
// data, never from the wails:// scheme). A remote file is downloaded to a
// temporary folder first; a big one is cut after its first megabyte (enough
// to show the start of a text, an image that big is refused).

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"unicode/utf8"
)

const (
	previewMaxImage = 20 << 20 // larger images: "too large"
	previewMaxText  = 1 << 20  // text shown: the first megabyte at most
)

// Preview is what the frontend shows.
type Preview struct {
	Kind      string `json:"kind"`      // "image" | "pdf" | "text" | "unsupported" | "tooLarge"
	Data      string `json:"data"`      // image: data: URI, pdf: base64, text: the content
	Size      int64  `json:"size"`      // size of the whole file
	Truncated bool   `json:"truncated"` // text: only the start is shown
}

var previewImageTypes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".bmp": "image/bmp", ".ico": "image/x-icon", ".svg": "image/svg+xml",
	".avif": "image/avif",
}

// PreviewLocalFile reads a local file for the preview.
func (a *App) PreviewLocalFile(p string) (*Preview, error) {
	st, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		return nil, fmt.Errorf("not a file")
	}
	limit := previewLimit(p, st.Size())
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return nil, err
	}
	return buildPreview(p, data, st.Size()), nil
}

// PreviewRemoteFile downloads a remote file (or its first megabyte) of the
// active connection for the preview. size = size shown in the listing.
// A new call or CancelPreview stops the previous download ("cancelled").
func (a *App) PreviewRemoteFile(remotePath string, size int64) (*Preview, error) {
	client, _, ok := a.connMgr.ClientByID(a.connMgr.ActiveID())
	if !ok {
		return nil, fmt.Errorf("not connected")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.previewMu.Lock()
	if a.previewCancel != nil {
		a.previewCancel()
	}
	a.previewCancel = cancel
	a.previewSeq++
	seq := a.previewSeq
	a.previewMu.Unlock()
	defer func() {
		a.previewMu.Lock()
		if a.previewSeq == seq {
			a.previewCancel = nil
		}
		a.previewMu.Unlock()
		cancel()
	}()

	limit := previewLimit(remotePath, size)
	if isWholeFileType(remotePath) && size > previewMaxImage {
		return &Preview{Kind: "tooLarge", Size: size}, nil // not worth downloading
	}
	dir, err := os.MkdirTemp(previewTempRoot(), "p")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, safeLocalName(path.Base(remotePath)))

	// Enough bytes received: stop the download, the start is all we need.
	var enough atomic.Bool
	progress := func(done, total int64) {
		if done >= limit && limit < size && !enough.Load() {
			enough.Store(true)
			cancel()
		}
	}
	if err := client.Download(ctx, remotePath, tmp, progress); err != nil && !enough.Load() {
		if ctx.Err() != nil {
			return nil, errors.New(openErrCancelled)
		}
		return nil, err
	}
	f, err := os.Open(tmp)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return nil, err
	}
	if size <= 0 {
		size = int64(len(data))
	}
	return buildPreview(remotePath, data, size), nil
}

// CancelPreview stops the remote download of a preview (window closed).
func (a *App) CancelPreview() {
	a.previewMu.Lock()
	defer a.previewMu.Unlock()
	if a.previewCancel != nil {
		a.previewCancel()
		a.previewCancel = nil
	}
}

func previewTempRoot() string {
	dir := filepath.Join(openTempRoot(), "preview") // wiped with the "open" folder
	_ = os.MkdirAll(dir, 0700)
	return dir
}

// isWholeFileType = images and PDF: shown only when read whole (up to
// previewMaxImage), never cut like a text.
func isWholeFileType(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return previewImageTypes[ext] != "" || ext == ".pdf"
}

// previewLimit = how many bytes to read: a whole image / PDF (up to its
// limit), else the start of a possible text.
func previewLimit(name string, size int64) int64 {
	if isWholeFileType(name) {
		return previewMaxImage
	}
	return previewMaxText
}

func buildPreview(name string, data []byte, size int64) *Preview {
	truncated := size > int64(len(data))
	if mime := previewImageTypes[strings.ToLower(path.Ext(name))]; mime != "" {
		if truncated {
			return &Preview{Kind: "tooLarge", Size: size}
		}
		return &Preview{Kind: "image", Size: size, Data: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)}
	}
	// PDF: drawn by pdf.js in the frontend (PdfView.svelte).
	if strings.ToLower(path.Ext(name)) == ".pdf" && bytes.HasPrefix(data, []byte("%PDF")) {
		if truncated {
			return &Preview{Kind: "tooLarge", Size: size}
		}
		return &Preview{Kind: "pdf", Size: size, Data: base64.StdEncoding.EncodeToString(data)}
	}
	if text, ok := decodeText(data, truncated); ok {
		return &Preview{Kind: "text", Size: size, Data: text, Truncated: truncated}
	}
	return &Preview{Kind: "unsupported", Size: size}
}

// decodeText returns the content as text when it looks like one: UTF-8
// (BOM dropped), or a single-byte encoding (Windows / Latin-1 accents) when
// there are no NUL bytes and almost no control characters. Binary = false.
func decodeText(data []byte, truncated bool) (string, bool) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	head := data
	if len(head) > 8192 {
		head = head[:8192]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return "", false
	}
	if truncated {
		// The cut may fall inside a multi-byte character.
		for i := 0; i < 3 && len(data) > 0 && !utf8.Valid(data); i++ {
			data = data[:len(data)-1]
		}
	}
	if utf8.Valid(data) {
		return string(data), true
	}
	ctrl := 0
	for _, b := range head {
		if b < 0x20 && b != '\n' && b != '\r' && b != '\t' && b != '\f' {
			ctrl++
		}
	}
	if len(head) == 0 || ctrl*20 > len(head) {
		return "", false
	}
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b) // Latin-1: each byte is its own code point
	}
	return string(runes), true
}
