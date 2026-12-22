package sites

// FileZilla site import (v1.8.2 #185): the XML of FileZilla's site manager
// ("File > Export" or sitemanager.xml). Sites can sit in nested <Folder>
// elements, whose name is the element's own text. Mapping:
//   Protocol  0 FTP (explicit TLS if available) -> ftp, no encryption
//             (GlideFTP has no "if available": plain FTP always connects)
//             6 plain FTP -> ftp, none; 4 explicit TLS -> ftpes;
//             3 implicit TLS -> tls; 1 SFTP -> sftp; others unsupported
//   Logontype 0 anonymous, 1 normal, 2 ask password, 3 interactive (SFTP;
//             on FTP it only means "ask the password" -> ask_password),
//             4 account -> normal (the account field is dropped),
//             5 key file (SFTP only), others unsupported
//   Pass      encoding="base64" -> the password; encoding="crypt" (FileZilla
//             master password) -> imported without password
//   RemoteDir FileZilla's "1 0 4 home 4 user" -> "/home/user"

import (
	"encoding/base64"
	"encoding/xml"
	"strconv"
	"strings"
)

// FileZillaSite is one imported site; Unsupported = why it can't be used
// in GlideFTP ("protocol", "logon", "key_ftp"), "" = fine.
type FileZillaSite struct {
	Site        Site
	Unsupported string
}

type fzPass struct {
	Encoding string `xml:"encoding,attr"`
	Value    string `xml:",chardata"`
}

type fzServer struct {
	Host      string `xml:"Host"`
	Port      int    `xml:"Port"`
	Protocol  int    `xml:"Protocol"`
	User      string `xml:"User"`
	Pass      fzPass `xml:"Pass"`
	Logontype int    `xml:"Logontype"`
	Keyfile   string `xml:"Keyfile"`
	Name      string `xml:"Name"`
	Comments  string `xml:"Comments"`
	RemoteDir string `xml:"RemoteDir"`
}

type fzFolder struct {
	Text    string     `xml:",chardata"`
	Folders []fzFolder `xml:"Folder"`
	Servers []fzServer `xml:"Server"`
}

type fzRoot struct {
	XMLName xml.Name `xml:"FileZilla3"`
	Servers fzFolder `xml:"Servers"`
}

// IsFileZillaXML tells a FileZilla export from the other import files.
func IsFileZillaXML(data []byte) bool {
	head := string(data)
	if len(head) > 4096 {
		head = head[:4096]
	}
	return strings.Contains(head, "<FileZilla3")
}

// ParseFileZilla reads the sites of a FileZilla export, folders included.
func ParseFileZilla(data []byte) ([]FileZillaSite, error) {
	var root fzRoot
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	var out []FileZillaSite
	var walk func(f fzFolder, path string)
	walk = func(f fzFolder, path string) {
		for _, s := range f.Servers {
			out = append(out, convertFZ(s, path))
		}
		for _, sub := range f.Folders {
			name := strings.ReplaceAll(strings.TrimSpace(sub.Text), "/", "-")
			if name == "" {
				name = "?"
			}
			walk(sub, NormalizeFolder(path+"/"+name))
		}
	}
	walk(root.Servers, "")
	return out, nil
}

func convertFZ(s fzServer, folder string) FileZillaSite {
	site := Site{
		Name:      strings.TrimSpace(s.Name),
		Host:      strings.TrimSpace(s.Host),
		Port:      s.Port,
		User:      s.User,
		Note:      s.Comments,
		Folder:    folder,
		RemoteDir: fzRemoteDir(s.RemoteDir),
	}
	if site.Name == "" {
		site.Name = site.Host
	}
	if site.RemoteDir == "" {
		site.RemoteDir = "/"
	}
	unsupported := ""
	switch s.Protocol {
	case 0, 6:
		site.Protocol, site.Encryption = ProtocolFTP, EncryptionNone
	case 4:
		site.Protocol, site.Encryption = ProtocolFTP, EncryptionFTPES
	case 3:
		site.Protocol, site.Encryption = ProtocolFTP, EncryptionTLS
	case 1:
		site.Protocol, site.Encryption = ProtocolSFTP, EncryptionNone
	default:
		site.Protocol, site.Encryption = ProtocolFTP, EncryptionNone
		unsupported = "protocol"
	}
	sftp := site.Protocol == ProtocolSFTP
	switch s.Logontype {
	case 0:
		site.AuthType = AuthAnonymous
		site.User = ""
	case 1, 4:
		site.AuthType = AuthNormal
	case 2:
		site.AuthType = AuthAskPass
	case 3:
		if sftp {
			site.AuthType = AuthInteract
		} else {
			site.AuthType = AuthAskPass
		}
	case 5:
		site.AuthType = "key"
		site.SSHKeyPath = s.Keyfile
		if !sftp && unsupported == "" {
			unsupported = "key_ftp"
		}
	default:
		site.AuthType = AuthNormal
		if unsupported == "" {
			unsupported = "logon"
		}
	}
	// Only the auth types that keep a password get one
	if site.AuthType == AuthNormal && strings.EqualFold(s.Pass.Encoding, "base64") {
		if b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s.Pass.Value)); err == nil {
			site.Password = string(b)
		}
	}
	if site.Port <= 0 || site.Port > 65535 {
		if sftp {
			site.Port = 22
		} else {
			site.Port = 21
		}
	}
	return FileZillaSite{Site: site, Unsupported: unsupported}
}

// fzRemoteDir decodes FileZilla's server path: "<type> <prefix length>
// [prefix] <length> <segment> <length> <segment>...", each segment being
// exactly <length> characters (it may contain spaces). "" when unreadable.
func fzRemoteDir(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	pos := 0
	readInt := func() (int, bool) {
		for pos < len(v) && v[pos] == ' ' {
			pos++
		}
		start := pos
		for pos < len(v) && v[pos] >= '0' && v[pos] <= '9' {
			pos++
		}
		n, err := strconv.Atoi(v[start:pos])
		return n, err == nil
	}
	readText := func(n int) (string, bool) {
		if pos < len(v) && v[pos] == ' ' {
			pos++
		}
		if n < 0 || pos+n > len(v) {
			return "", false
		}
		s := v[pos : pos+n]
		pos += n
		return s, true
	}
	if _, ok := readInt(); !ok { // server type
		return ""
	}
	prefixLen, ok := readInt()
	if !ok {
		return ""
	}
	if prefixLen > 0 {
		if _, ok := readText(prefixLen); !ok {
			return ""
		}
	}
	var segs []string
	for pos < len(v) {
		n, ok := readInt()
		if !ok {
			return ""
		}
		seg, ok := readText(n)
		if !ok {
			return ""
		}
		segs = append(segs, seg)
	}
	return "/" + strings.Join(segs, "/")
}
