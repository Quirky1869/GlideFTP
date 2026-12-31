package main

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"sync"

	gfeCrypto "GlideFTP/internal/crypto"
	"GlideFTP/internal/sites"
)

// Site import summary (v1.8.2 #184, FileZilla XML #185): the file is read first (PreviewImport),
// the frontend shows what it holds (sites already saved, sites without a
// password) as a checkable list, then ConfirmImport creates the chosen ones.
// The parsed sites, passwords included, stay here between the two calls:
// passwords never go to the frontend. Error keys: import_need_passphrase,
// import_bad_passphrase, import_bad_format, import_nothing.

// ImportEntry describes one site of the file for the summary window.
type ImportEntry struct {
	Index       int    `json:"index"`
	Name        string `json:"name"`
	Protocol    string `json:"protocol"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	User        string `json:"user"`
	Folder      string `json:"folder"`
	AuthType    string `json:"authType"`
	Duplicate   bool   `json:"duplicate"`   // same name, protocol, host, port and user already saved
	SameAs      string `json:"sameAs"`      // a saved site with the same connection but another name (its name)
	NoPassword  bool   `json:"noPassword"`  // needs a password the file doesn't carry
	Unsupported string `json:"unsupported"` // FileZilla: "protocol" | "logon" | "key_ftp", "" = fine
}

// ImportPreview is the content of an import file.
type ImportPreview struct {
	Format  string        `json:"format"` // "glideftp" | "glideftp-encrypted" | "filezilla"
	Entries []ImportEntry `json:"entries"`
}

type pendingImport struct {
	mu          sync.Mutex
	sites       []sites.Site
	unsupported []string
}

func siteKey(s sites.Site) string {
	return strings.ToLower(strings.TrimSpace(string(s.Protocol))) + "|" +
		strings.ToLower(strings.TrimSpace(s.Host)) + "|" +
		strings.TrimSpace(s.User) + "|" + strconv.Itoa(s.Port)
}

// needsPassword: the auth types that can't connect without a stored
// password (a key file may have no passphrase, the others ask or need none).
func needsPassword(authType string) bool {
	return authType == "" || authType == "normal" || authType == "account"
}

// parseImportFile reads a GlideFTP export (plain JSON or .gfe) or a
// FileZilla one (XML, v1.8.2 #185). unsupported[i] = why site i can't be
// imported ("" = it can), only for FileZilla.
func parseImportFile(path, passphrase string) (string, []sites.Site, []string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil, nil, err
	}
	if sites.IsFileZillaXML(data) {
		fz, err := sites.ParseFileZilla(data)
		if err != nil {
			return "filezilla", nil, nil, errKey("import_bad_format")
		}
		list := make([]sites.Site, len(fz))
		unsupported := make([]string, len(fz))
		for i, f := range fz {
			list[i], unsupported[i] = f.Site, f.Unsupported
		}
		return "filezilla", list, unsupported, nil
	}
	format := "glideftp"
	if gfeCrypto.IsEncrypted(data) {
		format = "glideftp-encrypted"
		if passphrase == "" {
			return format, nil, nil, errKey("import_need_passphrase")
		}
		if data, err = gfeCrypto.Decrypt(data, passphrase); err != nil {
			return format, nil, nil, errKey("import_bad_passphrase")
		}
	}
	var list []sites.Site
	if err := json.Unmarshal(data, &list); err != nil {
		return format, nil, nil, errKey("import_bad_format")
	}
	return format, list, make([]string, len(list)), nil
}

type errKey string

func (e errKey) Error() string { return string(e) }

// buildImportPreview flags each site against the saved ones.
func buildImportPreview(format string, list []sites.Site, unsupported []string, saved []sites.Site) ImportPreview {
	// connection key -> names of the saved sites using it
	existing := map[string][]string{}
	for _, s := range saved {
		existing[siteKey(s)] = append(existing[siteKey(s)], s.Name)
	}
	sameName := func(a, b string) bool { return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) }
	p := ImportPreview{Format: format, Entries: make([]ImportEntry, 0, len(list))}
	for i, s := range list {
		p.Entries = append(p.Entries, ImportEntry{
			Index:    i,
			Name:     s.Name,
			Protocol: string(s.Protocol),
			Host:     s.Host,
			Port:     s.Port,
			User:     s.User,
			Folder:   sites.NormalizeFolder(s.Folder),
			AuthType: string(s.AuthType),

			NoPassword: needsPassword(string(s.AuthType)) && s.Password == "",
		})
		// Same connection: a duplicate under the same name, else only the
		// name differs (importable, with a warning)
		if names := existing[siteKey(s)]; len(names) > 0 {
			e := &p.Entries[i]
			for _, n := range names {
				if sameName(n, s.Name) {
					e.Duplicate = true
				}
			}
			if !e.Duplicate {
				e.SameAs = names[0]
			}
		}
		if i < len(unsupported) {
			p.Entries[i].Unsupported = unsupported[i]
		}
	}
	return p
}

// PreviewImport reads an import file and returns its sites for the summary
// window. Pass an empty passphrase for a plain JSON file.
func (a *App) PreviewImport(path, passphrase string) (ImportPreview, error) {
	format, list, unsupported, err := parseImportFile(path, passphrase)
	if err != nil {
		return ImportPreview{}, err
	}
	if len(list) == 0 {
		return ImportPreview{}, errKey("import_nothing")
	}
	a.pending.mu.Lock()
	a.pending.sites = list
	a.pending.unsupported = unsupported
	a.pending.mu.Unlock()
	return buildImportPreview(format, list, unsupported, a.siteMgr.GetAll()), nil
}

// ConfirmImport creates the chosen sites (indexes of PreviewImport's entries),
// with their folder and password. Returns how many were created.
func (a *App) ConfirmImport(indexes []int) (int, error) {
	a.pending.mu.Lock()
	list, unsupported := a.pending.sites, a.pending.unsupported
	a.pending.sites, a.pending.unsupported = nil, nil
	a.pending.mu.Unlock()
	count := 0
	for _, i := range indexes {
		if i < 0 || i >= len(list) || (i < len(unsupported) && unsupported[i] != "") {
			continue
		}
		s := list[i]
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

// CancelImport forgets the file read by PreviewImport.
func (a *App) CancelImport() {
	a.pending.mu.Lock()
	a.pending.sites, a.pending.unsupported = nil, nil
	a.pending.mu.Unlock()
}
