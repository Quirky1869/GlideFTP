package main

import (
	"sync"
	"time"

	"GlideFTP/internal/vault"
)

// Master password (v1.8.1) - see internal/vault for the storage.
//
// When it is on, GlideFTP starts locked and the frontend shows LockScreen
// before anything else; it also locks after the inactivity delay chosen in
// Settings (autoLockValue / autoLockUnit, tracked by the frontend). Locking
// wipes the data key from memory: transfers and open connections keep running
// (they hold their own credentials), but nothing can read a stored password
// until the master password is typed again.

// SecurityStatus is returned by GetSecurityStatus.
type SecurityStatus struct {
	Enabled          bool `json:"enabled"`
	Locked           bool `json:"locked"`
	KeyringAvailable bool `json:"keyringAvailable"`
	MinLength        int  `json:"minLength"`
}

// One master password check at a time (Argon2id uses 64 MB each).
var unlockMu sync.Mutex

func (a *App) GetSecurityStatus() SecurityStatus {
	enabled, locked := a.vault.Status()
	return SecurityStatus{
		Enabled:          enabled,
		Locked:           locked,
		KeyringAvailable: a.vault.KeyringAvailable(),
		MinLength:        vault.MinPasswordLen,
	}
}

// Unlock checks the master password. A wrong one waits 1 s more (on top of
// Argon2id) to slow down guessing.
func (a *App) Unlock(password string) error {
	unlockMu.Lock()
	defer unlockMu.Unlock()
	if err := a.vault.Unlock(password); err != nil {
		if err == vault.ErrWrongPassword {
			time.Sleep(time.Second)
		}
		return err
	}
	// Entries written while the master password was off (or by an older
	// version) are re-encrypted with it.
	a.vault.Normalize(a.siteIDs())
	return nil
}

// Lock wipes the key from memory (inactivity delay, "Lock now").
func (a *App) Lock() {
	a.vault.Lock()
}

func (a *App) EnableMasterPassword(password string) error {
	unlockMu.Lock()
	defer unlockMu.Unlock()
	return a.vault.Enable(password, a.siteIDs())
}

func (a *App) DisableMasterPassword(current string) error {
	unlockMu.Lock()
	defer unlockMu.Unlock()
	err := a.vault.Disable(current, a.siteIDs())
	if err == vault.ErrWrongPassword {
		time.Sleep(time.Second)
	}
	return err
}

func (a *App) ChangeMasterPassword(current, next string) error {
	unlockMu.Lock()
	defer unlockMu.Unlock()
	err := a.vault.Change(current, next)
	if err == vault.ErrWrongPassword {
		time.Sleep(time.Second)
	}
	return err
}

// ResetMasterPassword (lock screen, forgotten master password): deletes every
// stored site password, sites kept, and turns the master password off.
func (a *App) ResetMasterPassword() error {
	unlockMu.Lock()
	defer unlockMu.Unlock()
	return a.vault.Reset(a.siteIDs())
}
