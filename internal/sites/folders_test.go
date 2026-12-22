package sites

import (
	"reflect"
	"testing"
)

// newTestManager uses a temporary config dir (sites.json / site-folders.json).
func newTestManager(t *testing.T) *Manager {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	return NewManager()
}

func TestNormalizeFolder(t *testing.T) {
	for in, want := range map[string]string{
		"":                  "",
		" Work / /Clients ": "Work/Clients",
		"/A/":               "A",
	} {
		if got := NormalizeFolder(in); got != want {
			t.Errorf("NormalizeFolder(%q) = %q, want %q", in, got, want)
		}
	}
	if ParentFolder("A/B/C") != "A/B" || ParentFolder("A") != "" {
		t.Error("ParentFolder")
	}
}

func TestFoldersIncludeSiteFoldersAndParents(t *testing.T) {
	m := newTestManager(t)
	if _, err := m.CreateFolder("", "Empty"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Create(Site{Name: "a", Folder: "Work/Clients"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"Empty", "Work", "Work/Clients"}
	if got := m.Folders(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Folders = %v, want %v", got, want)
	}
	if _, err := m.CreateFolder("Work", "Clients"); err != ErrFolderExists {
		t.Fatalf("duplicate folder: %v", err)
	}
	if _, err := m.CreateFolder("", "a/b"); err != ErrFolderName {
		t.Fatalf("slash in name: %v", err)
	}
	// Reloaded from disk: the empty folder is still there
	if got := NewManager().Folders(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after reload = %v", got)
	}
}

func TestMoveFolderMovesSitesAndSubFolders(t *testing.T) {
	m := newTestManager(t)
	s, _ := m.Create(Site{Name: "a", Folder: "Work/Clients"})
	if err := m.MoveFolder("Work", "Job"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.GetByID(s.ID); got.Folder != "Job/Clients" {
		t.Fatalf("site folder = %q", got.Folder)
	}
	if err := m.MoveFolder("Job", "Job/Clients/X"); err != ErrFolderMove {
		t.Fatalf("move into itself: %v", err)
	}
	m.CreateFolder("", "Other")
	if err := m.MoveFolder("Job", "Other"); err != ErrFolderExists {
		t.Fatalf("move onto existing: %v", err)
	}
	if err := m.MoveFolder("Job/Clients", "Other/Clients"); err != nil {
		t.Fatal(err)
	}
	want := []string{"Job", "Other", "Other/Clients"}
	if got := m.Folders(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Folders = %v, want %v", got, want)
	}
}

func TestDeleteFolder(t *testing.T) {
	m := newTestManager(t)
	a, _ := m.Create(Site{Name: "a", Folder: "W"})
	b, _ := m.Create(Site{Name: "b", Folder: "W/Sub"})
	removed, err := m.DeleteFolder("W", true)
	if err != nil || len(removed) != 0 {
		t.Fatalf("keep: %v %v", removed, err)
	}
	if got, _ := m.GetByID(a.ID); got.Folder != "" {
		t.Fatalf("a moved up to %q", got.Folder)
	}
	if got, _ := m.GetByID(b.ID); got.Folder != "Sub" {
		t.Fatalf("b moved up to %q", got.Folder)
	}
	removed, err = m.DeleteFolder("Sub", false)
	if err != nil || len(removed) != 1 || removed[0] != b.ID {
		t.Fatalf("delete with sites: %v %v", removed, err)
	}
	if len(m.GetAll()) != 1 || len(m.Folders()) != 0 {
		t.Fatalf("left %d sites, folders %v", len(m.GetAll()), m.Folders())
	}
}

func TestMoveSiteAndEmptyFolderKept(t *testing.T) {
	m := newTestManager(t)
	a, _ := m.Create(Site{Name: "a"})
	b, _ := m.Create(Site{Name: "b", Folder: "F"})
	if err := m.MoveSite(b.ID, "", a.ID); err != nil {
		t.Fatal(err)
	}
	all := m.GetAll()
	if all[0].ID != b.ID || all[0].Folder != "" {
		t.Fatalf("b not first at the top level: %+v", all[0])
	}
	// F is now empty but stays
	if got := m.Folders(); !reflect.DeepEqual(got, []string{"F"}) {
		t.Fatalf("Folders = %v", got)
	}
}
