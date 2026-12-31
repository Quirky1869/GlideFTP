package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	gfeCrypto "GlideFTP/internal/crypto"
	"GlideFTP/internal/sites"
)

func TestImportPreviewFlags(t *testing.T) {
	saved := []sites.Site{{Name: "Dup", Protocol: "ftp", Host: "Example.com", Port: 21, User: "bob"}}
	list := []sites.Site{
		{Name: "dup ", Protocol: "ftp", Host: "example.com ", Port: 21, User: "bob", AuthType: "normal", Password: "x"},
		{Name: "nopass", Protocol: "ftp", Host: "b.com", Port: 21, AuthType: "normal"},
		{Name: "key", Protocol: "sftp", Host: "c.com", Port: 22, AuthType: "key", Folder: " Work / A "},
		{Name: "anon", Protocol: "ftp", Host: "d.com", Port: 21, AuthType: "anonymous"},
	}
	p := buildImportPreview("glideftp", list, nil, saved)
	if len(p.Entries) != 4 {
		t.Fatalf("%d entries", len(p.Entries))
	}
	want := []struct{ dup, nopass bool }{{true, false}, {false, true}, {false, false}, {false, false}}
	for i, w := range want {
		e := p.Entries[i]
		if e.Duplicate != w.dup || e.NoPassword != w.nopass {
			t.Errorf("%s: duplicate=%v noPassword=%v", e.Name, e.Duplicate, e.NoPassword)
		}
	}
	if p.Entries[0].SameAs != "" {
		t.Errorf("exact duplicate has sameAs %q", p.Entries[0].SameAs)
	}
	// Same connection under another name: importable, sameAs = the saved name
	q := buildImportPreview("glideftp", []sites.Site{{Name: "Dup (copie)", Protocol: "ftp", Host: "example.com", Port: 21, User: "bob"}}, nil, saved)
	if q.Entries[0].Duplicate || q.Entries[0].SameAs != "Dup" {
		t.Errorf("renamed copy: duplicate=%v sameAs=%q", q.Entries[0].Duplicate, q.Entries[0].SameAs)
	}
	if p.Entries[2].Folder != "Work/A" {
		t.Errorf("folder = %q", p.Entries[2].Folder)
	}
}

func TestParseImportFile(t *testing.T) {
	dir := t.TempDir()
	data, _ := json.Marshal([]sites.Site{{Name: "a", Host: "a.com"}})
	plain := filepath.Join(dir, "s.json")
	os.WriteFile(plain, data, 0600)
	if f, l, _, err := parseImportFile(plain, ""); err != nil || f != "glideftp" || len(l) != 1 {
		t.Fatalf("plain: %v %v %v", f, l, err)
	}
	enc, err := gfeCrypto.Encrypt(data, "secret")
	if err != nil {
		t.Fatal(err)
	}
	gfe := filepath.Join(dir, "s.gfe")
	os.WriteFile(gfe, enc, 0600)
	if _, _, _, err := parseImportFile(gfe, ""); err == nil || err.Error() != "import_need_passphrase" {
		t.Fatalf("no passphrase: %v", err)
	}
	if _, _, _, err := parseImportFile(gfe, "wrong"); err == nil || err.Error() != "import_bad_passphrase" {
		t.Fatalf("wrong passphrase: %v", err)
	}
	if f, l, _, err := parseImportFile(gfe, "secret"); err != nil || f != "glideftp-encrypted" || len(l) != 1 {
		t.Fatalf("gfe: %v %v %v", f, l, err)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("not json"), 0600)
	if _, _, _, err := parseImportFile(bad, ""); err == nil || err.Error() != "import_bad_format" {
		t.Fatalf("bad format: %v", err)
	}
}

func TestParseImportFileFileZilla(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fz.xml")
	os.WriteFile(path, []byte(`<?xml version="1.0"?><FileZilla3><Servers>
<Server><Host>a</Host><Port>21</Port><Protocol>0</Protocol><Logontype>1</Logontype><User>u</User><Pass encoding="base64">dGVzdA==</Pass><Name>A</Name></Server>
<Server><Host>b</Host><Port>443</Port><Protocol>5</Protocol><Logontype>1</Logontype><Name>B</Name></Server>
</Servers></FileZilla3>`), 0600)
	f, l, unsup, err := parseImportFile(path, "")
	if err != nil || f != "filezilla" || len(l) != 2 {
		t.Fatalf("%v %v %v", f, l, err)
	}
	if l[0].Password != "test" || unsup[0] != "" || unsup[1] != "protocol" {
		t.Fatalf("password %q unsupported %v", l[0].Password, unsup)
	}
	p := buildImportPreview(f, l, unsup, nil)
	if p.Entries[1].Unsupported != "protocol" || p.Entries[0].NoPassword {
		t.Fatalf("preview = %+v", p.Entries)
	}
}

// An exported site keeps its folder (even when only part of the folder is
// exported), and exporting never changes the site manager's own list.
func TestExportKeepsFolderAndCopies(t *testing.T) {
	all := []sites.Site{{ID: "a", Name: "A", Folder: "Punio"}, {ID: "b", Name: "B", Folder: "Punio"}}
	sel := filterSitesByIDs(all, []string{"a"})
	data, _ := json.Marshal(sel)
	var back []sites.Site
	json.Unmarshal(data, &back)
	if len(back) != 1 || back[0].Folder != "Punio" {
		t.Fatalf("exported = %s", data)
	}
	every := filterSitesByIDs(all, nil)
	every[0].Password = "secret"
	if all[0].Password != "" {
		t.Fatal("export changed the original list")
	}
}
