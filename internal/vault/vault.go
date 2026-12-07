// Package vault stores the saved sites' passwords in the system keyring
// encrypted, never in clear (v1.8.1).
//
// Two modes:
//
//   - B (default, no master password): AES-256-GCM with a key hidden in the
//     program. Obfuscation only: it stops generic password dumpers that read
//     the keyring, not someone who studies GlideFTP itself.
//   - A (master password on): AES-256-GCM with a random data key (DEK). The DEK
//     is kept in security.json, wrapped (AES-256-GCM) by a key derived from the
//     master password with Argon2id. Changing the master password only rewraps
//     the DEK (one atomic file write), the keyring entries are not touched.
//     The DEK is only in memory while unlocked, and wiped when locking.
//
// Keyring value format: "glideftp:v1:A:" or "glideftp:v1:B:" + base64(nonce |
// ciphertext+tag), the site ID as additional data (a value copied to another
// site does not decrypt). Anything else is a clear password from an older
// version, re-encrypted by Normalize.
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	gfeCrypto "GlideFTP/internal/crypto"
	"GlideFTP/internal/keyring"
)

// Error strings are keys the frontend translates.
var (
	ErrLocked        = errors.New("locked")
	ErrWrongPassword = errors.New("wrong_password")
	ErrTooShort      = errors.New("too_short")
	ErrNotEnabled    = errors.New("not_enabled")
	ErrAlreadyOn     = errors.New("already_enabled")
	ErrNoKeyring     = errors.New("keyring_unavailable")
)

// MinPasswordLen is the minimum master password length (runes).
const MinPasswordLen = 8

const (
	prefix  = "glideftp:v1:"
	tagA    = prefix + "A:"
	tagB    = prefix + "B:"
	keyLen  = 32
	saltLen = 32
)

// fileData is security.json. Its presence = master password on.
type fileData struct {
	Version    int    `json:"version"`
	Salt       string `json:"salt"`       // base64, Argon2id salt
	WrappedKey string `json:"wrappedKey"` // base64(nonce | AES-GCM(KEK, DEK))
}

type Vault struct {
	mu      sync.Mutex
	kr      *keyring.Manager
	path    string
	enabled bool
	file    fileData
	dek     []byte // nil = locked (or mode B)
}

// New loads <configDir>/GlideFTP/security.json if present.
func New(kr *keyring.Manager) *Vault {
	v := &Vault{kr: kr}
	if dir, err := os.UserConfigDir(); err == nil {
		v.path = filepath.Join(dir, "GlideFTP", "security.json")
		if data, err := os.ReadFile(v.path); err == nil {
			var f fileData
			if json.Unmarshal(data, &f) == nil && f.Salt != "" && f.WrappedKey != "" {
				v.file = f
				v.enabled = true
			}
		}
	}
	return v
}

// Status: Enabled = master password on, Locked = on and not unlocked.
func (v *Vault) Status() (enabled, locked bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.enabled, v.enabled && v.dek == nil
}

func (v *Vault) KeyringAvailable() bool { return v.kr.IsAvailable() }

// ─── Site passwords ─────────────────────────────────────────────────────────

// Get returns the clear password of a site ("" when none).
// ErrLocked when it is encrypted with the master password and GlideFTP is locked.
func (v *Vault) Get(siteID string) (string, error) {
	raw, err := v.kr.Get(siteID)
	if err != nil || raw == "" {
		return "", err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.open(siteID, raw)
}

// Set encrypts and stores a site password (A when on, B otherwise).
func (v *Vault) Set(siteID, password string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.enabled && v.dek == nil {
		return ErrLocked
	}
	sealed, err := v.seal(siteID, password, v.enabled)
	if err != nil {
		return err
	}
	return v.kr.Set(siteID, sealed)
}

func (v *Vault) Delete(siteID string) error { return v.kr.Delete(siteID) }

// Normalize brings every stored password of these sites to the current mode:
// clear (older version) → B, B → A when unlocked, A → B when off (left over
// by an interrupted "disable"). Entries that can't be read are left as is.
func (v *Vault) Normalize(siteIDs []string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.enabled && v.dek == nil {
		return
	}
	want := tagB
	if v.enabled {
		want = tagA
	}
	for _, id := range siteIDs {
		raw, err := v.kr.Get(id)
		if err != nil || raw == "" || strings.HasPrefix(raw, want) {
			continue
		}
		plain, err := v.open(id, raw)
		if err != nil {
			continue
		}
		if sealed, err := v.seal(id, plain, v.enabled); err == nil {
			_ = v.kr.Set(id, sealed)
		}
	}
}

// ─── Master password ────────────────────────────────────────────────────────

// Unlock checks the master password and keeps the data key in memory.
func (v *Vault) Unlock(password string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.enabled {
		return ErrNotEnabled
	}
	dek, err := v.unwrap(password)
	if err != nil {
		return err
	}
	wipe(v.dek)
	v.dek = dek
	return nil
}

// Lock wipes the data key from memory (no-op when the master password is off).
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()
	wipe(v.dek)
	v.dek = nil
}

// Enable turns the master password on and re-encrypts the stored passwords
// with it (B → A). GlideFTP stays unlocked.
func (v *Vault) Enable(password string, siteIDs []string) error {
	if len([]rune(password)) < MinPasswordLen {
		return ErrTooShort
	}
	if !v.kr.IsAvailable() {
		return ErrNoKeyring
	}
	v.mu.Lock()
	if v.enabled {
		v.mu.Unlock()
		return ErrAlreadyOn
	}
	dek := make([]byte, keyLen)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		v.mu.Unlock()
		return err
	}
	f, err := wrap(password, dek)
	if err == nil {
		err = v.writeFile(f)
	}
	if err != nil {
		wipe(dek)
		v.mu.Unlock()
		return err
	}
	v.file, v.enabled, v.dek = f, true, dek
	v.mu.Unlock()
	// security.json first: an interrupted re-encryption leaves B entries,
	// still readable and converted by the next Normalize.
	v.Normalize(siteIDs)
	return nil
}

// Disable checks the master password, re-encrypts the stored passwords with
// the built-in key (A → B), then turns the master password off.
func (v *Vault) Disable(password string, siteIDs []string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.enabled {
		return ErrNotEnabled
	}
	dek, err := v.unwrap(password)
	if err != nil {
		return err
	}
	wipe(v.dek)
	v.dek = dek
	for _, id := range siteIDs {
		raw, err := v.kr.Get(id)
		if err != nil || raw == "" || strings.HasPrefix(raw, tagB) {
			continue
		}
		plain, err := v.open(id, raw)
		if err != nil {
			continue
		}
		sealed, err := v.seal(id, plain, false)
		if err != nil {
			return err
		}
		if err := v.kr.Set(id, sealed); err != nil {
			return fmt.Errorf("keyring: %w", err)
		}
	}
	if err := os.Remove(v.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	wipe(v.dek)
	v.dek, v.enabled, v.file = nil, false, fileData{}
	return nil
}

// Change replaces the master password (the data key is only rewrapped).
func (v *Vault) Change(oldPassword, newPassword string) error {
	if len([]rune(newPassword)) < MinPasswordLen {
		return ErrTooShort
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.enabled {
		return ErrNotEnabled
	}
	dek, err := v.unwrap(oldPassword)
	if err != nil {
		return err
	}
	f, err := wrap(newPassword, dek)
	if err == nil {
		err = v.writeFile(f)
	}
	if err != nil {
		wipe(dek)
		return err
	}
	wipe(v.dek)
	v.file, v.dek = f, dek
	return nil
}

// Reset is the lock screen's "forgotten master password": the stored
// passwords of these sites are deleted (sites kept) and the master password
// turned off. Nothing to check, nothing can be decrypted anyway.
func (v *Vault) Reset(siteIDs []string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, id := range siteIDs {
		_ = v.kr.Delete(id)
	}
	if v.path != "" {
		if err := os.Remove(v.path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	wipe(v.dek)
	v.dek, v.enabled, v.file = nil, false, fileData{}
	return nil
}

// ─── Internals (v.mu held) ──────────────────────────────────────────────────

func (v *Vault) open(siteID, raw string) (string, error) {
	var key []byte
	var body string
	switch {
	case strings.HasPrefix(raw, tagA):
		if v.dek == nil {
			return "", ErrLocked
		}
		key, body = v.dek, raw[len(tagA):]
	case strings.HasPrefix(raw, tagB):
		key, body = builtinKey(), raw[len(tagB):]
	default:
		return raw, nil // clear, from a version before 1.8.1
	}
	data, err := base64.StdEncoding.DecodeString(body)
	if err != nil {
		return "", err
	}
	plain, err := gcmOpen(key, data, []byte(siteID))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (v *Vault) seal(siteID, plain string, modeA bool) (string, error) {
	key, tag := builtinKey(), tagB
	if modeA {
		if v.dek == nil {
			return "", ErrLocked
		}
		key, tag = v.dek, tagA
	}
	data, err := gcmSeal(key, []byte(plain), []byte(siteID))
	if err != nil {
		return "", err
	}
	return tag + base64.StdEncoding.EncodeToString(data), nil
}

func (v *Vault) unwrap(password string) ([]byte, error) {
	salt, err1 := base64.StdEncoding.DecodeString(v.file.Salt)
	wrapped, err2 := base64.StdEncoding.DecodeString(v.file.WrappedKey)
	if err1 != nil || err2 != nil {
		return nil, errors.New("security.json damaged")
	}
	kek := gfeCrypto.DeriveKey(password, salt)
	defer wipe(kek)
	dek, err := gcmOpen(kek, wrapped, []byte("glideftp-dek"))
	if err != nil {
		return nil, ErrWrongPassword
	}
	return dek, nil
}

func wrap(password string, dek []byte) (fileData, error) {
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return fileData{}, err
	}
	kek := gfeCrypto.DeriveKey(password, salt)
	defer wipe(kek)
	wrapped, err := gcmSeal(kek, dek, []byte("glideftp-dek"))
	if err != nil {
		return fileData{}, err
	}
	return fileData{
		Version:    1,
		Salt:       base64.StdEncoding.EncodeToString(salt),
		WrappedKey: base64.StdEncoding.EncodeToString(wrapped),
	}, nil
}

// writeFile writes security.json atomically (temp file + rename).
func (v *Vault) writeFile(f fileData) error {
	if v.path == "" {
		return errors.New("no config directory")
	}
	if err := os.MkdirAll(filepath.Dir(v.path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := v.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, v.path)
}

func gcmSeal(key, plain, ad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plain, ad), nil
}

func gcmOpen(key, data, ad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(data) < gcm.NonceSize()+gcm.Overhead() {
		return nil, errors.New("value too short")
	}
	return gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], ad)
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// builtinKey is mode B's key. It is not a secret (it ships in every copy of
// GlideFTP): it only keeps the keyring free of clear passwords, so tools that
// dump every keyring entry get unreadable values. Built from scattered parts
// rather than one literal so it doesn't show up as a plain string.
func builtinKey() []byte {
	p1 := []byte{0x47, 0x9c, 0x13, 0xe8, 0x5a, 0x21, 0xb7, 0x6f}
	p2 := []byte{0xd4, 0x08, 0x7e, 0x91, 0x3b, 0xc6, 0x52, 0xaa}
	p3 := []byte{0x1f, 0xe3, 0x64, 0x0d, 0x98, 0x2c, 0x75, 0xb1}
	mix := make([]byte, 0, 40)
	for i := range p1 {
		mix = append(mix, p1[i]^p3[7-i], p2[i]+byte(i*31), p3[i]^0x5c)
	}
	mix = append(mix, "GlideFTP/vault/B"...)
	sum := sha256.Sum256(mix)
	return sum[:]
}
