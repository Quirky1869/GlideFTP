package connection

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"time"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	gsftp "github.com/pkg/sftp"
)

type SFTPClient struct {
	cfg    Config
	ssh    *gossh.Client
	client *gsftp.Client
	log    *sessionLog // command log (nil = none)
}

// setLog tags the client's command log (connection id + host).
func (c *SFTPClient) setLog(l *sessionLog) { c.log = l }

// SFTP has no text commands: the log shows each request with the name of
// its SFTP packet (READDIR, REMOVE, RENAME...) and its result.
func (c *SFTPClient) logged(lg *sessionLog, cmd string, f func() error) error {
	lg.cmd(cmd)
	err := f()
	if err != nil {
		lg.err(err)
	} else {
		lg.reply("OK")
	}
	return err
}

func authName(t AuthType) string {
	switch t {
	case AuthSSHKey:
		return "publickey"
	case AuthInteractive:
		return "keyboard-interactive"
	}
	return "password"
}

func NewSFTPClient(cfg Config) *SFTPClient {
	return &SFTPClient{cfg: cfg}
}

func (c *SFTPClient) Connect() error {
	timeout := time.Duration(c.cfg.TimeoutSec) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	authMethods, err := c.buildAuthMethods()
	if err != nil {
		return err
	}

	user := c.cfg.User
	if user == "" {
		user = "anonymous"
	}

	sshCfg := &gossh.ClientConfig{
		User: user,
		Auth: authMethods,
		// Still accepts any key (backlog point 1): only logs its fingerprint.
		HostKeyCallback: func(_ string, _ net.Addr, key gossh.PublicKey) error {
			c.log.info("hostKey", key.Type()+" "+gossh.FingerprintSHA256(key))
			return nil
		},
		Timeout: timeout,
	}

	addr := fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port)
	c.log.info("connecting", addr)
	c.log.info("sshAuth", user+" ("+authName(c.cfg.AuthType)+")")
	sshConn, err := gossh.Dial("tcp", addr, sshCfg)
	if err != nil {
		c.log.err(err)
		return fmt.Errorf("SSH connection failed: %w", err)
	}
	c.log.info("sshConnected", string(sshConn.ServerVersion()))

	sftpClient, err := gsftp.NewClient(sshConn)
	if err != nil {
		c.log.err(err)
		sshConn.Close()
		return fmt.Errorf("SFTP session failed: %w", err)
	}
	c.log.info("sftpReady", "")

	c.ssh = sshConn
	c.client = sftpClient
	return nil
}

func (c *SFTPClient) buildAuthMethods() ([]gossh.AuthMethod, error) {
	var methods []gossh.AuthMethod

	switch c.cfg.AuthType {
	case AuthSSHKey:
		if c.cfg.SSHKeyPath == "" {
			return nil, fmt.Errorf("SSH key path required for key authentication")
		}
		keyData, err := os.ReadFile(c.cfg.SSHKeyPath)
		if err != nil {
			return nil, fmt.Errorf("cannot read SSH key: %w", err)
		}
		var signer gossh.Signer
		if isPPKFile(keyData) {
			signer, err = parsePPKSigner(keyData, c.cfg.Password)
		} else if c.cfg.Password != "" {
			signer, err = gossh.ParsePrivateKeyWithPassphrase(keyData, []byte(c.cfg.Password))
		} else {
			signer, err = gossh.ParsePrivateKey(keyData)
		}
		if err != nil {
			return nil, fmt.Errorf("cannot parse SSH key: %w", err)
		}
		methods = append(methods, gossh.PublicKeys(signer))

		// Also try SSH agent if available
		if agentSock := os.Getenv("SSH_AUTH_SOCK"); agentSock != "" {
			conn, err := net.Dial("unix", agentSock)
			if err == nil {
				methods = append(methods, gossh.PublicKeysCallback(agent.NewClient(conn).Signers))
			}
		}

	case AuthInteractive:
		methods = append(methods, gossh.KeyboardInteractive(func(name, instruction string, questions []string, echos []bool) ([]string, error) {
			answers := make([]string, len(questions))
			for i := range questions {
				answers[i] = c.cfg.Password
			}
			return answers, nil
		}))

	default:
		methods = append(methods, gossh.Password(c.cfg.Password))
	}

	return methods, nil
}

// Keepalive sends an SSH keepalive request to keep the connection alive.
// If the TCP connection is dead, SendRequest returns an error.
func (c *SFTPClient) Keepalive() error {
	if c.ssh == nil {
		return fmt.Errorf("not connected")
	}
	_, _, err := c.ssh.SendRequest("keepalive@openssh.com", true, nil)
	return err
}

func (c *SFTPClient) Disconnect() error {
	if c.ssh != nil {
		c.log.info("disconnected", "")
	}
	if c.client != nil {
		c.client.Close()
		c.client = nil
	}
	if c.ssh != nil {
		err := c.ssh.Close()
		c.ssh = nil
		return err
	}
	return nil
}

func (c *SFTPClient) ListDir(path string) ([]RemoteFileEntry, error) {
	return c.listDir(path, c.log)
}

func (c *SFTPClient) listDir(path string, lg *sessionLog) ([]RemoteFileEntry, error) {
	if c.client == nil {
		return nil, fmt.Errorf("not connected")
	}
	lg.cmd("READDIR " + path)
	entries, err := c.client.ReadDir(path)
	if err != nil {
		lg.err(err)
		return nil, err
	}
	lg.info("listing", fmt.Sprint(len(entries)))
	var result []RemoteFileEntry
	for _, e := range entries {
		result = append(result, RemoteFileEntry{
			Name:    e.Name(),
			Path:    path + "/" + e.Name(),
			IsDir:   e.IsDir(),
			Size:    e.Size(),
			ModTime: e.ModTime(),
			Mode:    e.Mode().String(),
		})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].IsDir != result[j].IsDir {
			return result[i].IsDir
		}
		return result[i].Name < result[j].Name
	})
	return result, nil
}

// OpenLister: pkg/sftp's client is safe for concurrent use and pipelines
// requests over the one SSH session, so search workers simply share it.
func (c *SFTPClient) OpenLister() (Lister, error) {
	if c.client == nil {
		return nil, fmt.Errorf("not connected")
	}
	return sftpLister{c, c.log.quietCopy()}, nil
}

// sftpLister logs quietly: a folder's lines are shown only if it fails.
type sftpLister struct {
	c   *SFTPClient
	log *sessionLog
}

func (l sftpLister) ListDir(path string) ([]RemoteFileEntry, error) {
	l.log.begin()
	entries, err := l.c.listDir(path, l.log)
	l.log.end(err, nil)
	return entries, err
}
func (l sftpLister) Close() error { return nil }

func (c *SFTPClient) MkDir(path string) error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}
	return c.logged(c.log, "MKDIR "+path, func() error { return c.client.MkdirAll(path) })
}

func (c *SFTPClient) Delete(path string) error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}
	info, err := c.client.Stat(path)
	if err != nil {
		c.log.cmd("STAT " + path)
		c.log.err(err)
		return err
	}
	if info.IsDir() {
		return c.deleteDir(path)
	}
	return c.logged(c.log, "REMOVE "+path, func() error { return c.client.Remove(path) })
}

func (c *SFTPClient) deleteDir(path string) error {
	c.log.cmd("READDIR " + path)
	entries, err := c.client.ReadDir(path)
	if err != nil {
		c.log.err(err)
		return err
	}
	c.log.info("listing", fmt.Sprint(len(entries)))
	for _, e := range entries {
		full := path + "/" + e.Name()
		if e.IsDir() {
			if err := c.deleteDir(full); err != nil {
				return err
			}
		} else {
			if err := c.logged(c.log, "REMOVE "+full, func() error { return c.client.Remove(full) }); err != nil {
				return err
			}
		}
	}
	return c.logged(c.log, "RMDIR "+path, func() error { return c.client.RemoveDirectory(path) })
}

func (c *SFTPClient) Rename(oldPath, newPath string) error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}
	return c.logged(c.log, "RENAME "+oldPath+" "+newPath, func() error { return c.client.Rename(oldPath, newPath) })
}

func (c *SFTPClient) CurrentDir() (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("not connected")
	}
	return c.client.Getwd()
}

func (c *SFTPClient) Upload(ctx context.Context, localPath, remotePath string, progress func(sent, total int64)) error {
	return c.UploadFrom(ctx, localPath, remotePath, 0, progress)
}

// UploadFrom sends localPath from byte offset (0 = whole file): a resumed
// upload keeps the first offset bytes of the remote file and writes after them.
func (c *SFTPClient) UploadFrom(ctx context.Context, localPath, remotePath string, offset int64, progress func(sent, total int64)) (err error) {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}
	c.log.cmd(transferCmd("WRITE", remotePath, offset))
	defer func() { c.logTransferEnd(ctx, err) }()
	f, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}

	if err := c.client.MkdirAll(filepath.Dir(remotePath)); err != nil {
		return err
	}

	var dst *gsftp.File
	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return err
		}
		dst, err = c.client.OpenFile(remotePath, os.O_WRONLY)
		if err == nil {
			if err = dst.Truncate(offset); err == nil {
				_, err = dst.Seek(offset, io.SeekStart)
			}
			if err != nil {
				dst.Close()
			}
		}
	} else {
		dst, err = c.client.Create(remotePath)
	}
	if err != nil {
		return err
	}
	defer dst.Close()

	pr := &progressReader{ctx: ctx, r: f, total: info.Size(), sent: offset, cb: progress}
	_, err = io.Copy(dst, pr)
	return err
}

func (c *SFTPClient) Download(ctx context.Context, remotePath, localPath string, progress func(received, total int64)) error {
	return c.DownloadFrom(ctx, remotePath, localPath, 0, progress)
}

// DownloadFrom fetches remotePath from byte offset (0 = whole file).
func (c *SFTPClient) DownloadFrom(ctx context.Context, remotePath, localPath string, offset int64, progress func(received, total int64)) (err error) {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}
	c.log.cmd(transferCmd("READ", remotePath, offset))
	defer func() { c.logTransferEnd(ctx, err) }()
	src, err := c.client.Open(remotePath)
	if err != nil {
		return err
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return err
	}
	if offset > 0 {
		if _, err := src.Seek(offset, io.SeekStart); err != nil {
			return err
		}
	}

	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return err
	}
	dst, err := openLocalAt(localPath, offset)
	if err != nil {
		return err
	}
	defer dst.Close()

	pw := &progressWriter{ctx: ctx, w: dst, total: info.Size(), received: offset, cb: progress}
	_, err = io.Copy(pw, src)
	return err
}

// RemoteSize returns the size of a remote file.
func (c *SFTPClient) RemoteSize(path string) (int64, error) {
	if c.client == nil {
		return 0, fmt.Errorf("not connected")
	}
	var size int64
	err := c.logged(c.log, "STAT "+path, func() error {
		info, err := c.client.Stat(path)
		if err == nil {
			size = info.Size()
		}
		return err
	})
	return size, err
}

// transferCmd is the log line of an SFTP transfer ("READ /a/b.mkv", with
// the offset when it resumes).
func transferCmd(op, path string, offset int64) string {
	if offset > 0 {
		return fmt.Sprintf("%s %s (offset %d)", op, path, offset)
	}
	return op + " " + path
}

func (c *SFTPClient) logTransferEnd(ctx context.Context, err error) {
	switch {
	case err == nil:
		c.log.reply("OK")
	case transferFailure(ctx, err) == nil:
		c.log.info("stopped", "")
	default:
		c.log.err(err)
	}
}
