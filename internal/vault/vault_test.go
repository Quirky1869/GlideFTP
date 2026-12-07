package vault

import (
	"strings"
	"testing"

	"GlideFTP/internal/keyring"

	goKeyring "github.com/zalando/go-keyring"
)

// In-memory keyring + temporary config dir (security.json).
func newTestVault(t *testing.T) (*Vault, *keyring.Manager) {
	t.Helper()
	goKeyring.MockInit()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	kr := keyring.NewManager()
	return New(kr), kr
}

func TestModeBNeverClear(t *testing.T) {
	v, kr := newTestVault(t)
	if err := v.Set("s1", "hunter2"); err != nil {
		t.Fatal(err)
	}
	raw, _ := kr.Get("s1")
	if !strings.HasPrefix(raw, tagB) || strings.Contains(raw, "hunter2") {
		t.Fatalf("stored value not encrypted: %q", raw)
	}
	if got, _ := v.Get("s1"); got != "hunter2" {
		t.Fatalf("got %q", got)
	}
	// A value copied to another site does not decrypt (site ID = additional data).
	_ = kr.Set("s2", raw)
	if _, err := v.Get("s2"); err == nil {
		t.Fatal("value of s1 decrypted as s2")
	}
}

func TestLegacyClearMigrated(t *testing.T) {
	v, kr := newTestVault(t)
	_ = kr.Set("s1", "old-clear")
	if got, _ := v.Get("s1"); got != "old-clear" {
		t.Fatalf("legacy read: %q", got)
	}
	v.Normalize([]string{"s1"})
	raw, _ := kr.Get("s1")
	if !strings.HasPrefix(raw, tagB) {
		t.Fatalf("not migrated: %q", raw)
	}
	if got, _ := v.Get("s1"); got != "old-clear" {
		t.Fatalf("after migration: %q", got)
	}
}

func TestMasterPasswordLifecycle(t *testing.T) {
	v, kr := newTestVault(t)
	ids := []string{"s1", "s2", "empty"}
	_ = v.Set("s1", "pw-one")
	_ = kr.Set("s2", "legacy-two") // clear from an older version

	if err := v.Enable("short", ids); err != ErrTooShort {
		t.Fatalf("short password accepted: %v", err)
	}
	if err := v.Enable("correct horse", ids); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"s1", "s2"} {
		raw, _ := kr.Get(id)
		if !strings.HasPrefix(raw, tagA) {
			t.Fatalf("%s not in mode A: %q", id, raw)
		}
	}
	if raw, _ := kr.Get("empty"); raw != "" {
		t.Fatalf("empty entry created: %q", raw)
	}

	// Lock: nothing readable, nothing writable.
	v.Lock()
	if _, err := v.Get("s1"); err != ErrLocked {
		t.Fatalf("read while locked: %v", err)
	}
	if err := v.Set("s1", "x"); err != ErrLocked {
		t.Fatalf("write while locked: %v", err)
	}
	if v.dek != nil {
		t.Fatal("key still in memory")
	}

	// Restart: a fresh Vault reads security.json and starts locked.
	v2 := New(kr)
	if en, locked := v2.Status(); !en || !locked {
		t.Fatalf("restart status enabled=%v locked=%v", en, locked)
	}
	if err := v2.Unlock("wrong password"); err != ErrWrongPassword {
		t.Fatalf("wrong password: %v", err)
	}
	if err := v2.Unlock("correct horse"); err != nil {
		t.Fatal(err)
	}
	if got, _ := v2.Get("s2"); got != "legacy-two" {
		t.Fatalf("s2 = %q", got)
	}

	// Change: old one refused, entries untouched, new one works.
	if err := v2.Change("nope nope", "battery staple"); err != ErrWrongPassword {
		t.Fatalf("change with wrong old: %v", err)
	}
	if err := v2.Change("correct horse", "battery staple"); err != nil {
		t.Fatal(err)
	}
	v3 := New(kr)
	if err := v3.Unlock("correct horse"); err != ErrWrongPassword {
		t.Fatal("old master password still works")
	}
	if err := v3.Unlock("battery staple"); err != nil {
		t.Fatal(err)
	}
	if got, _ := v3.Get("s1"); got != "pw-one" {
		t.Fatalf("s1 after change = %q", got)
	}

	// Disable: back to mode B, still readable, no security.json.
	if err := v3.Disable("bad bad bad", ids); err != ErrWrongPassword {
		t.Fatalf("disable with wrong password: %v", err)
	}
	if err := v3.Disable("battery staple", ids); err != nil {
		t.Fatal(err)
	}
	v4 := New(kr)
	if en, _ := v4.Status(); en {
		t.Fatal("still enabled after disable")
	}
	for id, want := range map[string]string{"s1": "pw-one", "s2": "legacy-two"} {
		raw, _ := kr.Get(id)
		if !strings.HasPrefix(raw, tagB) {
			t.Fatalf("%s not back to B: %q", id, raw)
		}
		if got, _ := v4.Get(id); got != want {
			t.Fatalf("%s = %q", id, got)
		}
	}
}

func TestReset(t *testing.T) {
	v, kr := newTestVault(t)
	_ = v.Set("s1", "pw")
	_ = v.Enable("correct horse", []string{"s1"})
	v.Lock()
	if err := v.Reset([]string{"s1"}); err != nil {
		t.Fatal(err)
	}
	if raw, _ := kr.Get("s1"); raw != "" {
		t.Fatalf("password kept: %q", raw)
	}
	if en, locked := New(kr).Status(); en || locked {
		t.Fatal("still enabled after reset")
	}
}
