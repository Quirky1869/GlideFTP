package sites

import "testing"

// Same shape as a real FileZilla 3.72 export (user's sample, fake values),
// plus a folder tree, SFTP, a key file, a master-password-protected entry
// and an unsupported protocol.
const fzSample = `<?xml version="1.0" encoding="UTF-8"?>
<FileZilla3 version="3.72.1" platform="*nix">
	<Servers>
		<Server>
			<Host>1.10.99.87</Host><Port>65000</Port><Protocol>0</Protocol><Type>1</Type>
			<Logontype>0</Logontype><Name>Anonyme</Name><Comments>note</Comments>
		</Server>
		<Server>
			<Host>1.10.99.86</Host><Port>65001</Port><Protocol>4</Protocol>
			<User>mon-user</User><Pass encoding="base64">bW9uLXN1cGVyLW1kcA==</Pass>
			<Logontype>1</Logontype><Name>Explicite</Name>
		</Server>
		<Folder expanded="1">Travail
			<Server>
				<Host>h3</Host><Port>990</Port><Protocol>3</Protocol><User>u</User>
				<Logontype>3</Logontype><Name>Implicite interactif</Name>
			</Server>
			<Folder>Clients
				<Server>
					<Host>h4</Host><Port>0</Port><Protocol>1</Protocol><User>u</User>
					<Logontype>5</Logontype><Keyfile>/home/u/.ssh/id_ed25519</Keyfile><Name>Cle</Name>
					<RemoteDir>1 0 4 home 7 my site</RemoteDir>
				</Server>
				<Server>
					<Host>h5</Host><Port>22</Port><Protocol>1</Protocol><User>u</User>
					<Pass encoding="crypt">AAAA</Pass><Logontype>1</Logontype><Name>Crypt</Name>
				</Server>
			</Folder>
		</Folder>
		<Server>
			<Host>h6</Host><Port>443</Port><Protocol>5</Protocol><Logontype>1</Logontype><Name>S3</Name>
		</Server>
	</Servers>
</FileZilla3>`

func TestParseFileZilla(t *testing.T) {
	if !IsFileZillaXML([]byte(fzSample)) || IsFileZillaXML([]byte(`[{"name":"a"}]`)) {
		t.Fatal("IsFileZillaXML")
	}
	got, err := ParseFileZilla([]byte(fzSample))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 6 {
		t.Fatalf("%d sites", len(got))
	}
	by := map[string]FileZillaSite{}
	for _, s := range got {
		by[s.Site.Name] = s
	}
	a := by["Anonyme"].Site
	if a.AuthType != AuthAnonymous || a.Encryption != EncryptionNone || a.Port != 65000 || a.Note != "note" || a.Folder != "" {
		t.Errorf("Anonyme = %+v", a)
	}
	e := by["Explicite"].Site
	if e.Encryption != EncryptionFTPES || e.Password != "mon-super-mdp" || e.AuthType != AuthNormal {
		t.Errorf("Explicite = %+v", e)
	}
	i := by["Implicite interactif"].Site
	if i.Encryption != EncryptionTLS || i.AuthType != AuthAskPass || i.Folder != "Travail" {
		t.Errorf("Implicite = %+v", i)
	}
	k := by["Cle"].Site
	if k.Protocol != ProtocolSFTP || k.AuthType != "key" || k.SSHKeyPath != "/home/u/.ssh/id_ed25519" ||
		k.Port != 22 || k.Folder != "Travail/Clients" || k.RemoteDir != "/home/my site" {
		t.Errorf("Cle = %+v", k)
	}
	if c := by["Crypt"].Site; c.Password != "" || c.AuthType != AuthNormal {
		t.Errorf("Crypt = %+v", c)
	}
	if by["S3"].Unsupported != "protocol" {
		t.Errorf("S3 unsupported = %q", by["S3"].Unsupported)
	}
	if by["Cle"].Unsupported != "" {
		t.Errorf("Cle unsupported = %q", by["Cle"].Unsupported)
	}
}

func TestFzRemoteDir(t *testing.T) {
	for in, want := range map[string]string{
		"":                  "",
		"1 0 4 home 4 user": "/home/user",
		"1 0":               "/",
		"1 0 3 a b":         "/a b",
		"garbage":           "",
	} {
		if got := fzRemoteDir(in); got != want {
			t.Errorf("fzRemoteDir(%q) = %q, want %q", in, got, want)
		}
	}
}
