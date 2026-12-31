package connection

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Protocol string
type AuthType string
type EncryptionType string

const (
	ProtocolFTP  Protocol = "ftp"
	ProtocolSFTP Protocol = "sftp"

	AuthPassword    AuthType = "password"
	AuthSSHKey      AuthType = "key"
	AuthInteractive AuthType = "interactive"
	AuthAnonymous   AuthType = "anonymous"

	EncryptionNone  EncryptionType = "none"
	EncryptionTLS   EncryptionType = "tls"
	EncryptionFTPES EncryptionType = "ftpes"
)

type Config struct {
	Protocol   Protocol       `json:"protocol"`
	Host       string         `json:"host"`
	Port       int            `json:"port"`
	User       string         `json:"user"`
	Password   string         `json:"password"`
	Encryption EncryptionType `json:"encryption"`
	AuthType   AuthType       `json:"authType"`
	SSHKeyPath string         `json:"sshKeyPath"`
	TimeoutSec int            `json:"timeoutSec"`
}

// ConnInfo is the public representation of an active connection, returned to the frontend.
type ConnInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Protocol string `json:"protocol"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	SiteID   string `json:"siteId,omitempty"` // saved site it was opened from (backgrounds, v1.8.2 #188)
}

type RemoteFileEntry struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	IsDir   bool      `json:"isDir"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	Mode    string    `json:"mode"`
}

type Client interface {
	Connect() error
	Disconnect() error
	Keepalive() error
	ListDir(path string) ([]RemoteFileEntry, error)
	MkDir(path string) error
	Delete(path string) error
	Rename(oldPath, newPath string) error
	Upload(ctx context.Context, localPath, remotePath string, progress func(sent, total int64)) error
	Download(ctx context.Context, remotePath, localPath string, progress func(received, total int64)) error
	// UploadFrom / DownloadFrom resume a transfer at byte offset (0 = whole
	// file); RemoteSize gives the size of a partial remote file.
	UploadFrom(ctx context.Context, localPath, remotePath string, offset int64, progress func(sent, total int64)) error
	DownloadFrom(ctx context.Context, remotePath, localPath string, offset int64, progress func(received, total int64)) error
	RemoteSize(path string) (int64, error)
	CurrentDir() (string, error)
}

// AccountKey identifies a server account: protocol://user@host:port, the
// same key as the frontend's favKey (favourites, paused transfers).
func AccountKey(cfg Config) string {
	return fmt.Sprintf("%s://%s@%s:%d", cfg.Protocol, cfg.User, strings.ToLower(cfg.Host), cfg.Port)
}
