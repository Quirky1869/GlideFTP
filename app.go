package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"GlideFTP/internal/connection"
	gfeCrypto "GlideFTP/internal/crypto"
	"GlideFTP/internal/favorites"
	localfs "GlideFTP/internal/fs"
	"GlideFTP/internal/keyring"
	"GlideFTP/internal/openfile"
	"GlideFTP/internal/searchindex"
	"GlideFTP/internal/settings"
	"GlideFTP/internal/sites"
	"GlideFTP/internal/transfer"
	"GlideFTP/internal/vault"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx         context.Context
	connMgr     *connection.Manager
	queue       *transfer.Queue
	siteMgr     *sites.Manager
	pending     pendingImport // sites read by PreviewImport (app_import.go)
	appSettings *settings.Settings
	keyringMgr  *keyring.Manager
	// Site passwords, encrypted in the keyring; master password (app_security.go).
	vault *vault.Vault

	// Set once the user chose what to do with running transfers on quit
	// (QuitWithTransfers): beforeClose then lets the window close.
	quitConfirmed atomic.Bool

	// Files opened with the default application (app_openfile.go).
	openWatcher *openfile.Watcher
	openMu      sync.Mutex
	openCancel  context.CancelFunc // cancels the download in progress in OpenRemoteFile
	openSeq     uint64

	// Quick preview (Space) of a remote file being downloaded (app_preview.go).
	previewMu     sync.Mutex
	previewCancel context.CancelFunc
	previewSeq    uint64

	// Remembered remote folders, to speed up searches (app_search.go).
	searchIdx *searchindex.Manager

	// Remote search: only one walk at a time (see RemoteSearch).
	searchMu     sync.Mutex
	searchCancel context.CancelFunc
	searchSeq    uint64

	// Folder size walks in progress, by id (app_dirsize.go).
	dirSizeMu      sync.Mutex
	dirSizeCancels map[string]context.CancelFunc

	// Favourite folders and files of both panels (app_favorites.go).
	favMgr *favorites.Manager
}

func NewApp() *App {
	s, _ := settings.Load()
	kr := keyring.NewManager()
	app := &App{
		connMgr:     connection.NewManager(),
		siteMgr:     sites.NewManager(),
		appSettings: s,
		keyringMgr:  kr,
		vault:       vault.New(kr),
		favMgr:      favorites.NewManager(),
	}
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.cleanupBackgrounds() // pictures no longer used (v1.8.2 #188)
	emitter := func(name string, data interface{}) {
		runtime.EventsEmit(ctx, name, data)
	}
	a.queue = transfer.NewQueue(a.appSettings.MaxConcurrentTransfers, emitter)
	a.queue.SetSpeedLimit(a.appSettings.MaxTransferSpeedKBps)
	// Each job runs on the connection it was queued on, never the active one.
	a.queue.SetResolver(func(connID string) transfer.Executor {
		if client, _, ok := a.connMgr.ClientByID(connID); ok {
			return client
		}
		return nil
	})
	// Unfinished transfers survive a restart or a crash (point 8).
	if dir, err := os.UserConfigDir(); err == nil {
		a.queue.EnableStore(filepath.Join(dir, "GlideFTP", "queue.json"))
	}
	a.connMgr.SetOnConnectionLost(func(id, host string) {
		// A lost connection keeps its transfers aside, resumed on reconnect.
		a.queue.ConnectionClosed(id, true)
		runtime.EventsEmit(ctx, "connection:lost", map[string]string{"id": id, "host": host})
	})
	// Command log (Journal tab of the transfer queue, v1.8.2 #167).
	connection.SetLogSink(func(lines []connection.LogLine) {
		runtime.EventsEmit(ctx, "cmdlog:lines", lines)
	})
	a.migratePasswords()
	a.initOpenFiles()
	a.searchIdx = searchindex.NewManager()
	s := a.appSettings
	if s.StartMaximized {
		runtime.WindowMaximise(ctx)
	} else if s.WindowWidth > 0 && s.WindowHeight > 0 {
		runtime.WindowSetSize(ctx, s.WindowWidth, s.WindowHeight)
	}
}

// onSecondInstanceLaunch: GlideFTP was launched again while already running
// (options.SingleInstanceLock) - show the existing window instead.
func (a *App) onSecondInstanceLaunch(_ options.SecondInstanceData) {
	if a.ctx == nil {
		return
	}
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

func (a *App) shutdown(ctx context.Context) {
	// Before disconnecting: running jobs are saved as paused, not failed.
	a.queue.Save()
	a.connMgr.Disconnect()
	a.cleanupOpenFiles()
	if a.searchIdx != nil {
		a.searchIdx.Close()
	}
}

// migratePasswords moves any plaintext passwords still in sites.json into the keyring.
// This handles the one-time migration from the pre-keyring format.
func (a *App) migratePasswords() {
	if !a.keyringMgr.IsAvailable() {
		return
	}
	allSites := a.siteMgr.GetAll()
	migrated := false
	for _, site := range allSites {
		if site.Password != "" && needsKeyring(string(site.AuthType)) {
			// Raw keyring write: the clear value is encrypted just below.
			if err := a.keyringMgr.Set(site.ID, site.Password); err == nil {
				migrated = true
			}
		}
	}
	if migrated {
		// Re-save sites.json with passwords stripped (save() always strips them).
		_ = a.siteMgr.Persist()
	}
	// v1.8.1: clear passwords left in the keyring by older versions are
	// encrypted (mode B; when the master password is on, at unlock).
	a.vault.Normalize(a.siteIDs())
}

// siteIDs lists the IDs of every saved site (keyring entries are keyed by them).
func (a *App) siteIDs() []string {
	all := a.siteMgr.GetAll()
	ids := make([]string, len(all))
	for i, s := range all {
		ids[i] = s.ID
	}
	return ids
}

// needsKeyring reports whether a given authType should store a password in the keyring.
func needsKeyring(authType string) bool {
	switch authType {
	case "anonymous", "ask_password", "interactive":
		return false
	default:
		return true
	}
}

// ─── Settings ────────────────────────────────────────────────────────────────

func (a *App) GetSettings() *settings.Settings {
	return a.appSettings
}

func (a *App) SaveSettings(s settings.Settings) error {
	a.appSettings = &s
	a.queue.SetWorkers(s.MaxConcurrentTransfers)
	a.queue.SetSpeedLimit(s.MaxTransferSpeedKBps)
	return s.Save()
}

// ExportSettings exports all current app settings (the whole Settings page) as plain JSON.
func (a *App) ExportSettings() error {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export settings",
		DefaultFilename: "glideftp-settings.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
		},
	})
	if err != nil || path == "" {
		return err
	}
	// The home screen picture travels inside the file (v1.8.2 #188)
	exported := *a.appSettings
	exported.Background.Embed()
	data, err := json.MarshalIndent(&exported, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// ImportSettings opens a file picker, loads settings from a previously exported JSON file,
// applies them immediately (transfer workers/speed limit included) and persists them to disk.
// Fields missing from the file (e.g. an older export) fall back to defaults rather than being zeroed.
func (a *App) ImportSettings() (*settings.Settings, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Import settings",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
			{DisplayName: "All Files", Pattern: "*"},
		},
	})
	if err != nil || path == "" {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := settings.Default()
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("fichier de paramètres invalide : %w", err)
	}
	// An imported file never brings the first steps window back (#182)
	s.OnboardingDone = true
	s.Background.Unembed() // its home screen picture, if it carries one (#188)
	s.BackgroundConnected.ImageData = ""
	if err := s.Save(); err != nil {
		return nil, err
	}
	a.appSettings = s
	a.queue.SetWorkers(s.MaxConcurrentTransfers)
	a.queue.SetSpeedLimit(s.MaxTransferSpeedKBps)
	return s, nil
}

// ─── Keyring ─────────────────────────────────────────────────────────────────

// GetKeyringStatus returns "" when the system keyring is available, or an error key otherwise.
func (a *App) GetKeyringStatus() string {
	if a.keyringMgr.IsAvailable() {
		return ""
	}
	return "keyring_unavailable"
}

// ─── Sites ───────────────────────────────────────────────────────────────────

// GetSites returns all saved sites, with passwords populated from the keyring.
func (a *App) GetSites() []sites.Site {
	siteList := a.siteMgr.GetAll()
	for i := range siteList {
		// Locked (master password): no password is sent, the lock screen covers the app.
		if pwd, err := a.vault.Get(siteList[i].ID); err == nil && pwd != "" {
			siteList[i].Password = pwd
		}
	}
	return siteList
}

func (a *App) CreateSite(s sites.Site) (sites.Site, error) {
	password := s.Password
	s.Password = ""
	created, err := a.siteMgr.Create(s)
	if err != nil {
		return sites.Site{}, err
	}
	if password != "" && needsKeyring(string(s.AuthType)) {
		// No keyring = no stored password (warning banner in the Site Manager),
		// as before; only "locked" is reported.
		if err := a.vault.Set(created.ID, password); err == vault.ErrLocked {
			return created, err
		}
	}
	created.Password = password
	return created, nil
}

func (a *App) UpdateSite(s sites.Site) error {
	password := s.Password
	s.Password = ""
	if _, locked := a.vault.Status(); locked {
		return vault.ErrLocked
	}
	if err := a.siteMgr.Update(s); err != nil {
		return err
	}
	if !needsKeyring(string(s.AuthType)) || password == "" {
		_ = a.vault.Delete(s.ID)
	} else if err := a.vault.Set(s.ID, password); err == vault.ErrLocked {
		return err
	}
	return nil
}

func (a *App) DeleteSite(id string) error {
	_ = a.vault.Delete(id)
	return a.siteMgr.Delete(id)
}

// ReorderSites persists a new site ordering (drag-and-drop reorder in Site Manager).
func (a *App) ReorderSites(orderedIDs []string) error {
	return a.siteMgr.Reorder(orderedIDs)
}

// ─── Export / Import ─────────────────────────────────────────────────────────

// ExportSitesPlain exports all sites as plain JSON without passwords.
func (a *App) ExportSitesPlain() error {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export sites",
		DefaultFilename: "glideftp-sites.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
		},
	})
	if err != nil || path == "" {
		return err
	}
	allSites := a.siteMgr.GetAll()
	for i := range allSites {
		allSites[i].Password = ""
	}
	embedSiteBackgrounds(allSites)
	data, err := json.MarshalIndent(allSites, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// ExportSitesEncrypted exports all sites with passwords, encrypted with Argon2id+AES-256-GCM.
func (a *App) ExportSitesEncrypted(passphrase string) error {
	if passphrase == "" {
		return fmt.Errorf("la passphrase ne peut pas être vide")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export sites (chiffré)",
		DefaultFilename: "glideftp-sites.gfe",
		Filters: []runtime.FileFilter{
			{DisplayName: "GlideFTP Export", Pattern: "*.gfe"},
		},
	})
	if err != nil || path == "" {
		return err
	}
	allSites := a.siteMgr.GetAll()
	for i := range allSites {
		pwd, err := a.vault.Get(allSites[i].ID)
		if err == vault.ErrLocked {
			return err
		}
		if err == nil && pwd != "" {
			allSites[i].Password = pwd
		}
	}
	embedSiteBackgrounds(allSites)
	plaintext, err := json.MarshalIndent(allSites, "", "  ")
	if err != nil {
		return err
	}
	encrypted, err := gfeCrypto.Encrypt(plaintext, passphrase)
	if err != nil {
		return fmt.Errorf("chiffrement échoué : %w", err)
	}
	return os.WriteFile(path, encrypted, 0600)
}

// ExportSitesPlainSelected exports the given sites (by ID) as plain JSON without passwords.
// If ids is empty all sites are exported.
func (a *App) ExportSitesPlainSelected(ids []string) error {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export sites",
		DefaultFilename: "glideftp-sites.json",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON Files", Pattern: "*.json"},
		},
	})
	if err != nil || path == "" {
		return err
	}
	selected := filterSitesByIDs(a.siteMgr.GetAll(), ids)
	for i := range selected {
		selected[i].Password = ""
	}
	embedSiteBackgrounds(selected)
	data, err := json.MarshalIndent(selected, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// ExportSitesEncryptedSelected exports the given sites (by ID) with passwords, encrypted.
// If ids is empty all sites are exported.
func (a *App) ExportSitesEncryptedSelected(passphrase string, ids []string) error {
	if passphrase == "" {
		return fmt.Errorf("la passphrase ne peut pas être vide")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export sites (chiffré)",
		DefaultFilename: "glideftp-sites.gfe",
		Filters: []runtime.FileFilter{
			{DisplayName: "GlideFTP Export", Pattern: "*.gfe"},
		},
	})
	if err != nil || path == "" {
		return err
	}
	selected := filterSitesByIDs(a.siteMgr.GetAll(), ids)
	for i := range selected {
		pwd, kerr := a.vault.Get(selected[i].ID)
		if kerr == vault.ErrLocked {
			return kerr
		}
		if kerr == nil && pwd != "" {
			selected[i].Password = pwd
		}
	}
	embedSiteBackgrounds(selected)
	plaintext, err := json.MarshalIndent(selected, "", "  ")
	if err != nil {
		return err
	}
	encrypted, err := gfeCrypto.Encrypt(plaintext, passphrase)
	if err != nil {
		return fmt.Errorf("chiffrement échoué : %w", err)
	}
	return os.WriteFile(path, encrypted, 0600)
}

// filterSitesByIDs returns only those sites whose ID appears in ids.
// If ids is empty all sites are returned.
func filterSitesByIDs(all []sites.Site, ids []string) []sites.Site {
	if len(ids) == 0 {
		// A copy: the exports change the passwords of what they get, never
		// the site manager's own list.
		return append([]sites.Site(nil), all...)
	}
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	out := make([]sites.Site, 0, len(ids))
	for _, s := range all {
		if set[s.ID] {
			out = append(out, s)
		}
	}
	return out
}

// ImportFileInfo is returned by OpenImportDialog to tell the frontend what kind of file was selected.
type ImportFileInfo struct {
	Path            string `json:"path"`
	NeedsPassphrase bool   `json:"needsPassphrase"`
}

// OpenImportDialog opens a file picker and reports whether the selected file is encrypted.
func (a *App) OpenImportDialog() (ImportFileInfo, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Import sites",
		Filters: []runtime.FileFilter{
			{DisplayName: "*.json, *.gfe, *.xml", Pattern: "*.gfe;*.json;*.xml"},
			{DisplayName: "Sites GlideFTP (*.json, *.gfe)", Pattern: "*.gfe;*.json"},
			{DisplayName: "Sites FileZilla (*.xml)", Pattern: "*.xml"},
			{DisplayName: "All Files", Pattern: "*"},
		},
	})
	if err != nil || path == "" {
		return ImportFileInfo{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ImportFileInfo{}, err
	}
	return ImportFileInfo{
		Path:            path,
		NeedsPassphrase: gfeCrypto.IsEncrypted(data),
	}, nil
}

// DoImportSites imports sites from a file (plain JSON or .gfe encrypted).
// Pass an empty passphrase for plain JSON files.
func (a *App) DoImportSites(path, passphrase string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var jsonData []byte
	if gfeCrypto.IsEncrypted(data) {
		if passphrase == "" {
			return 0, fmt.Errorf("passphrase requise pour ce fichier")
		}
		jsonData, err = gfeCrypto.Decrypt(data, passphrase)
		if err != nil {
			return 0, err
		}
	} else {
		jsonData = data
	}
	var imported []sites.Site
	if err := json.Unmarshal(jsonData, &imported); err != nil {
		return 0, fmt.Errorf("format de fichier invalide : %w", err)
	}
	count := 0
	for _, s := range imported {
		password := s.Password
		s.ID = ""
		s.Password = ""
		unembedSiteBackground(&s)
		created, err := a.siteMgr.Create(s)
		if err != nil {
			continue
		}
		if password != "" && needsKeyring(string(s.AuthType)) {
			_ = a.vault.Set(created.ID, password)
		}
		count++
	}
	return count, nil
}

// ─── Connection ───────────────────────────────────────────────────────────────

func (a *App) buildSiteConfig(site sites.Site, password string) (connection.Config, error) {
	if password == "" {
		if site.Password != "" {
			// Password already populated (e.g. during migration before keyring save)
			password = site.Password
		} else {
			var err error
			if password, err = a.vault.Get(site.ID); err == vault.ErrLocked {
				return connection.Config{}, err
			}
		}
	}
	return connection.Config{
		Protocol:   connection.Protocol(site.Protocol),
		Host:       site.Host,
		Port:       site.Port,
		User:       site.User,
		Password:   password,
		Encryption: connection.EncryptionType(site.Encryption),
		AuthType:   connection.AuthType(site.AuthType),
		SSHKeyPath: site.SSHKeyPath,
		TimeoutSec: a.appSettings.ConnectionTimeoutSec,
	}, nil
}

func (a *App) connInfoFrom(cfg connection.Config, id, name string) connection.ConnInfo {
	return connection.ConnInfo{
		ID:       id,
		Name:     name,
		Host:     cfg.Host,
		Protocol: string(cfg.Protocol),
		Port:     cfg.Port,
		User:     cfg.User,
	}
}

// Connect is called by the ConnectionBar (direct connect, not via a saved site).
func (a *App) Connect(cfg connection.Config) (connection.ConnInfo, error) {
	if cfg.TimeoutSec == 0 {
		cfg.TimeoutSec = a.appSettings.ConnectionTimeoutSec
	}
	name := cfg.Host
	a.forgetOpenedFiles(a.connMgr.ActiveID())
	id, err := a.connectReplacing(cfg, name)
	if err != nil {
		return connection.ConnInfo{}, err
	}
	return a.connInfoFrom(cfg, id, name), nil
}

// testConnectionTimeoutSec caps how long the "Test connection" button in SiteManager can take,
// independently of the user's configured operation timeout (which can go up to 60s+) - a quick
// yes/no button shouldn't ever make the user wait that long.
const testConnectionTimeoutSec = 10

// TestConnection tries to connect using the given config, then immediately disconnects.
// It never touches the connection manager or any active session - used by the "Test connection"
// button in SiteManager while creating/editing a site, so it can be tried before saving.
// Bounded to testConnectionTimeoutSec via a watchdog, since the underlying dial timeout alone
// doesn't cover a server that accepts the TCP connection but then hangs during login.
func (a *App) TestConnection(cfg connection.Config) error {
	cfg.TimeoutSec = testConnectionTimeoutSec

	var client connection.Client
	if cfg.Protocol == connection.ProtocolSFTP {
		client = connection.NewSFTPClient(cfg)
	} else {
		client = connection.NewFTPClient(cfg)
	}
	connection.AttachLog(client, "", cfg.Host) // shown under "All connections"

	ch := make(chan error, 1)
	go func() {
		err := client.Connect()
		if err == nil {
			client.Disconnect()
		}
		ch <- err
	}()

	select {
	case err := <-ch:
		return err
	case <-time.After(testConnectionTimeoutSec * time.Second):
		go func() {
			if err := <-ch; err == nil {
				client.Disconnect()
			}
		}()
		return fmt.Errorf("connection test timed out after %ds", testConnectionTimeoutSec)
	}
}

// ConnectToSite connects to a saved site, replacing the currently active connection.
func (a *App) ConnectToSite(siteID string) (connection.ConnInfo, error) {
	site, ok := a.siteMgr.GetByID(siteID)
	if !ok {
		return connection.ConnInfo{}, fmt.Errorf("site not found")
	}
	name := site.Name
	if name == "" {
		name = site.Host
	}
	cfg, err := a.buildSiteConfig(site, "")
	if err != nil {
		return connection.ConnInfo{}, err
	}
	a.forgetOpenedFiles(a.connMgr.ActiveID())
	id, err := a.connectReplacing(cfg, name)
	if err != nil {
		return connection.ConnInfo{}, err
	}
	info := a.connInfoFrom(cfg, id, name)
	info.SiteID = siteID
	return info, nil
}

// ConnectWithPassword connects to an ask_password site with a runtime password.
func (a *App) ConnectWithPassword(siteID, password string) (connection.ConnInfo, error) {
	site, ok := a.siteMgr.GetByID(siteID)
	if !ok {
		return connection.ConnInfo{}, fmt.Errorf("site not found")
	}
	name := site.Name
	if name == "" {
		name = site.Host
	}
	cfg, err := a.buildSiteConfig(site, password)
	if err != nil {
		return connection.ConnInfo{}, err
	}
	cfg.AuthType = connection.AuthPassword
	a.forgetOpenedFiles(a.connMgr.ActiveID())
	id, err := a.connectReplacing(cfg, name)
	if err != nil {
		return connection.ConnInfo{}, err
	}
	info := a.connInfoFrom(cfg, id, name)
	info.SiteID = siteID
	return info, nil
}

// ConnectAdditional adds a new connection alongside existing ones using a direct config (no saved site).
func (a *App) ConnectAdditional(cfg connection.Config) (connection.ConnInfo, error) {
	if cfg.TimeoutSec == 0 {
		cfg.TimeoutSec = a.appSettings.ConnectionTimeoutSec
	}
	name := cfg.Host
	id, err := a.connMgr.ConnectNew(cfg, name)
	if err != nil {
		return connection.ConnInfo{}, err
	}
	return a.connInfoFrom(cfg, id, name), nil
}

// ConnectToSiteAdditional adds a new connection while keeping existing ones active.
// overridePassword is used for ask_password sites; pass "" otherwise.
func (a *App) ConnectToSiteAdditional(siteID, overridePassword string) (connection.ConnInfo, error) {
	site, ok := a.siteMgr.GetByID(siteID)
	if !ok {
		return connection.ConnInfo{}, fmt.Errorf("site not found")
	}
	name := site.Name
	if name == "" {
		name = site.Host
	}
	cfg, err := a.buildSiteConfig(site, overridePassword)
	if err != nil {
		return connection.ConnInfo{}, err
	}
	if overridePassword != "" {
		cfg.AuthType = connection.AuthPassword
	}
	id, err := a.connMgr.ConnectNew(cfg, name)
	if err != nil {
		return connection.ConnInfo{}, err
	}
	info := a.connInfoFrom(cfg, id, name)
	info.SiteID = siteID
	return info, nil
}

// GetConnections returns info about all currently open connections.
func (a *App) GetConnections() []connection.ConnInfo {
	return a.connMgr.GetConnections()
}

// SwitchConnection makes a different connection the active one.
func (a *App) SwitchConnection(id string) error {
	return a.connMgr.SwitchTo(id)
}

// CloseConnection disconnects and removes a specific connection.
func (a *App) CloseConnection(id string) error {
	// Before CloseOne: a connection lost on keepalive is already gone from the
	// manager (CloseOne errors) but its opened files must still be released.
	a.forgetOpenedFiles(id)
	// Its transfers end too: they never move to another connection.
	a.queue.ConnectionClosed(id, false)
	return a.connMgr.CloseOne(id)
}

// GetActiveConnectionID returns the ID of the currently active connection.
func (a *App) GetActiveConnectionID() string {
	return a.connMgr.ActiveID()
}

func (a *App) Disconnect() error {
	for _, c := range a.connMgr.GetConnections() {
		a.forgetOpenedFiles(c.ID)
		a.queue.ConnectionClosed(c.ID, false)
	}
	return a.connMgr.Disconnect()
}

// connectReplacing is connMgr.Connect, which closes the active connection
// first: that connection's transfers end (see Queue.ConnectionClosed).
func (a *App) connectReplacing(cfg connection.Config, name string) (string, error) {
	if old := a.connMgr.ActiveID(); old != "" {
		a.queue.ConnectionClosed(old, false)
	}
	return a.connMgr.Connect(cfg, name)
}

func (a *App) GetConnectionStatus() string {
	return string(a.connMgr.GetStatus())
}

// ─── Remote Filesystem ────────────────────────────────────────────────────────

func (a *App) RemoteListDir(path string) ([]connection.RemoteFileEntry, error) {
	entries, err := a.connMgr.ListDir(path)
	if err != nil {
		return nil, err
	}
	a.connMgr.SetCwd(path)
	// Normal navigation feeds the search index too (when enabled).
	if idx := a.indexForActive(); idx != nil {
		idx.Put(path, toIndexEntries(entries))
	}
	return entries, nil
}

func (a *App) RemoteMkDir(path string) error {
	return a.connMgr.MkDir(path)
}

func (a *App) RemoteCreateFile(path string) error {
	return a.connMgr.CreateEmptyFile(path)
}

func (a *App) RemoteDelete(path string) error {
	return a.connMgr.Delete(path)
}

func (a *App) RemoteRename(oldPath, newPath string) error {
	return a.connMgr.Rename(oldPath, newPath)
}

func (a *App) GetRemoteCwd() string {
	return a.connMgr.GetCwd()
}

// ─── Local Filesystem ─────────────────────────────────────────────────────────

func (a *App) LocalListDir(path string) ([]localfs.FileEntry, error) {
	return localfs.ListDir(path, a.appSettings.ShowHiddenFiles)
}

// LocalPathsInfo describes files dropped from the system file manager
// (v1.8.2 #172): name, folder or file, size, date.
func (a *App) LocalPathsInfo(paths []string) []localfs.FileEntry {
	return localfs.StatPaths(paths)
}

func (a *App) LocalSearch(path, query string, recursive bool) ([]localfs.FileEntry, error) {
	return localfs.Search(path, query, recursive, a.appSettings.ShowHiddenFiles)
}

func (a *App) LocalMkDir(path string) error {
	return localfs.MkDir(path)
}

func (a *App) LocalCreateFile(path string) error {
	return localfs.CreateFile(path)
}

func (a *App) LocalCopy(srcPath, destPath string) error {
	return localfs.Copy(srcPath, destPath)
}

func (a *App) RemoteCopy(srcPath, destPath string) error {
	return a.connMgr.CopyRemote(srcPath, destPath)
}

func (a *App) RemoteCopyDir(srcPath, destPath string) error {
	return a.connMgr.CopyRemoteDir(srcPath, destPath)
}

func (a *App) LocalDelete(path string) error {
	return localfs.Trash(path)
}

func (a *App) LocalRename(oldPath, newPath string) error {
	return localfs.Rename(oldPath, newPath)
}

func (a *App) GetLocalHome() string {
	return localfs.HomeDir()
}

func (a *App) GetLocalParent(path string) string {
	return localfs.ParentDir(path)
}

func (a *App) GetLocalRoots() []localfs.FileEntry {
	return localfs.Roots()
}

// ExpandLocalPath resolves a leading ~ and environment variable references
// (Windows %VAR% and Unix $VAR / ${VAR}) in a user-typed local path - e.g. the
// "Default local directory" setting or the editable local path bar.
func (a *App) ExpandLocalPath(path string) string {
	return localfs.ExpandPath(path)
}

func (a *App) BrowseLocalDir() (string, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select folder",
	})
	return dir, err
}

func (a *App) BrowseSSHKey() (string, error) {
	file, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select SSH key",
		Filters: []runtime.FileFilter{
			{DisplayName: "SSH Keys", Pattern: "*.pem;*.key;*.ppk;id_rsa;id_ed25519;id_ecdsa"},
			{DisplayName: "All Files", Pattern: "*"},
		},
	})
	return file, err
}

// ─── Transfers ────────────────────────────────────────────────────────────────

// Every transfer is bound to the connection active when it is queued (the
// tab the user is looking at) and always runs on it, even if another tab is
// active by the time it starts.
func (a *App) QueueUpload(localPath, remotePath string) {
	a.queue.Add(transfer.Upload, localPath, remotePath, a.activeTarget(), false)
}

func (a *App) QueueDownload(remotePath, localPath string) {
	a.queue.Add(transfer.Download, localPath, remotePath, a.activeTarget(), false)
}

// QueueUploadResume / QueueDownloadResume: the conflict dialog's "Resume",
// for a destination file smaller than the source (an earlier transfer cut).
func (a *App) QueueUploadResume(localPath, remotePath string) {
	a.queue.Add(transfer.Upload, localPath, remotePath, a.activeTarget(), true)
}

func (a *App) QueueDownloadResume(remotePath, localPath string) {
	a.queue.Add(transfer.Download, localPath, remotePath, a.activeTarget(), true)
}

// QueueUploadDir recursively enumerates localPath and queues one upload job per file.
// Remote subdirectories are created before their contents are queued.
// The walk stops as soon as CancelAllTransfers is called (queue generation changes).
func (a *App) QueueUploadDir(localPath, remotePath string) {
	gen := a.queue.Generation()
	go a.enqueueUploadDir(gen, a.activeTarget(), localPath, remotePath)
}

// enqueueUploadDir returns false once the walk was cancelled (or its
// connection closed), so recursion unwinds.
func (a *App) enqueueUploadDir(gen uint64, conn transfer.Target, localPath, remotePath string) bool {
	if a.queue.Generation() != gen {
		return false
	}
	if _, _, ok := a.connMgr.ClientByID(conn.ConnID); !ok {
		return false
	}
	if err := a.connMgr.MkDirOn(conn.ConnID, remotePath); err != nil {
		return true
	}
	entries, err := os.ReadDir(localPath)
	if err != nil {
		return true
	}
	for _, e := range entries {
		src := filepath.Join(localPath, e.Name())
		dst := remotePath + "/" + e.Name()
		if e.IsDir() {
			if !a.enqueueUploadDir(gen, conn, src, dst) {
				return false
			}
		} else if a.queue.AddForGeneration(gen, transfer.Upload, src, dst, conn) == nil {
			return false
		}
	}
	return true
}

// QueueDownloadDir recursively enumerates remotePath and queues one download job per file.
// Local subdirectories are created before their contents are queued.
// The walk stops as soon as CancelAllTransfers is called (queue generation changes).
func (a *App) QueueDownloadDir(remotePath, localPath string) {
	gen := a.queue.Generation()
	go a.enqueueDownloadDir(gen, a.activeTarget(), remotePath, localPath)
}

// enqueueDownloadDir returns false once the walk was cancelled (or its
// connection closed), so recursion unwinds.
func (a *App) enqueueDownloadDir(gen uint64, conn transfer.Target, remotePath, localPath string) bool {
	if a.queue.Generation() != gen {
		return false
	}
	if _, _, ok := a.connMgr.ClientByID(conn.ConnID); !ok {
		return false
	}
	if err := os.MkdirAll(localPath, 0755); err != nil {
		return true
	}
	entries, err := a.connMgr.ListDirOn(conn.ConnID, remotePath)
	if err != nil {
		return true
	}
	for _, e := range entries {
		dst := filepath.Join(localPath, e.Name)
		if e.IsDir {
			if !a.enqueueDownloadDir(gen, conn, e.Path, dst) {
				return false
			}
		} else if a.queue.AddForGeneration(gen, transfer.Download, dst, e.Path, conn) == nil {
			return false
		}
	}
	return true
}

func (a *App) GetTransfers() []*transfer.Job {
	return a.queue.GetAll()
}

func (a *App) CancelTransfer(id string) error {
	return a.queue.Cancel(id)
}

// CancelAllTransfers cancels every pending/running transfer and stops any
// folder upload/download still enumerating files.
func (a *App) CancelAllTransfers() {
	a.queue.CancelAll()
}

func (a *App) ClearTransfers(status string) {
	a.queue.Clear(transfer.JobStatus(status))
}

func (a *App) RemoveTransfer(id string) error {
	return a.queue.RemoveJob(id)
}
