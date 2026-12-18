package connection

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	goftp "github.com/jlaffaye/ftp"
)

type FTPClient struct {
	cfg  Config
	mu   sync.Mutex
	conn *goftp.ServerConn // for control operations (ListDir, MkDir, Delete, Rename)
	log  *sessionLog       // command log of the control connection (nil = none)
}

func NewFTPClient(cfg Config) *FTPClient {
	return &FTPClient{cfg: cfg}
}

// setLog tags the client's command log (connection id + host).
func (c *FTPClient) setLog(l *sessionLog) { c.log = l }

// isServerReply reports whether err is a server reply (already in the
// command log through the wire, no need to log it twice).
func isServerReply(err error) bool {
	var tpErr *textproto.Error
	return errors.As(err, &tpErr)
}

// dial opens a connection and logs in. lg receives its command log: c.log
// for the control connection, a quiet copy for a search worker or a
// transfer (see sessionLog), nil for none.
func (c *FTPClient) dial(lg *sessionLog) (*goftp.ServerConn, error) {
	timeout := time.Duration(c.cfg.TimeoutSec) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	// The first connection dialed is the control connection: it gets an
	// inactivity deadline (idleTimeoutConn) so a server or NAT that silently
	// stops answering can't block a command forever - before that, a stalled
	// DELE/LIST/NOOP held c.mu indefinitely and every later operation queued
	// behind it. Later dials are data connections, left as the library opens
	// them without a dial func (plain TCP: no TLS config is ever passed).
	dialer := &net.Dialer{Timeout: timeout}
	controlDialed := false
	opts := []goftp.DialOption{
		goftp.DialWithTimeout(timeout),
		goftp.DialWithDialFunc(func(network, address string) (net.Conn, error) {
			conn, err := dialer.Dial(network, address)
			if err != nil {
				return nil, err
			}
			if !controlDialed {
				controlDialed = true
				return &idleTimeoutConn{Conn: conn, timeout: timeout}, nil
			}
			return conn, nil
		}),
	}

	if c.cfg.Encryption == EncryptionTLS || c.cfg.Encryption == EncryptionFTPES {
		opts = append(opts, goftp.DialWithExplicitTLS(nil))
	}
	if lg != nil {
		opts = append(opts, goftp.DialWithDebugOutput(&ftpWire{log: lg}))
	}

	addr := fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port)
	lg.info("connecting", addr)
	conn, err := goftp.Dial(addr, opts...)
	if err != nil {
		if !isServerReply(err) {
			lg.err(err)
		}
		return nil, fmt.Errorf("connection failed: %w", err)
	}

	user := c.cfg.User
	pass := c.cfg.Password
	if c.cfg.AuthType == AuthAnonymous || user == "" {
		user = "anonymous"
		pass = "anonymous@"
	}

	if err := conn.Login(user, pass); err != nil {
		if !isServerReply(err) {
			lg.err(err)
		}
		conn.Quit()
		return nil, fmt.Errorf("login failed: %w", err)
	}

	return conn, nil
}

// idleTimeoutConn fails a Read or Write that makes no progress for `timeout`
// (the "Operation timeout" setting). The deadline is renewed on every call,
// so it bounds a single wait for the server, not a whole operation: a long
// recursive delete keeps going as long as each reply arrives in time, and an
// idle connection between commands never times out (nothing is reading).
type idleTimeoutConn struct {
	net.Conn
	timeout time.Duration
}

func (c *idleTimeoutConn) Read(b []byte) (int, error) {
	c.Conn.SetReadDeadline(time.Now().Add(c.timeout))
	return c.Conn.Read(b)
}

func (c *idleTimeoutConn) Write(b []byte) (int, error) {
	c.Conn.SetWriteDeadline(time.Now().Add(c.timeout))
	return c.Conn.Write(b)
}

// BoundedIO marks FTPClient as never blocking forever on the network (see
// idleTimeoutConn), so Manager.ListDir doesn't need its watchdog for it.
func (c *FTPClient) BoundedIO() bool { return true }

func (c *FTPClient) Connect() error {
	conn, err := c.dial(c.log)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()
	return nil
}

// isConnLost reports whether err means the control connection itself is
// gone (closed by the server, network cut) rather than a command error such
// as "550 permission denied". Windows socket errors don't map to syscall.EPIPE
// / ECONNRESET, hence the message checks.
func isConnLost(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, net.ErrClosed) || errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNABORTED) ||
		// idleTimeoutConn: the server stopped answering mid-command, the
		// textproto stream is out of sync - only a new connection is usable
		errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var tpErr *textproto.Error
	if errors.As(err, &tpErr) && tpErr.Code == 421 { // "Service not available, closing control connection"
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, s := range []string{"broken pipe", "connection reset", "use of closed network connection",
		"forcibly closed", "connection was aborted", "connection refused"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// reconnectLocked replaces a dead control connection with a fresh one (new
// dial + login). Paths are always absolute, so no state needs restoring.
// Caller must hold c.mu.
func (c *FTPClient) reconnectLocked() error {
	c.log.info("reconnecting", "")
	conn, err := c.dial(c.log)
	if err != nil {
		return err
	}
	if old := c.conn; old != nil {
		go old.Quit() // dead anyway; don't block on it
	}
	c.conn = conn
	return nil
}

// control runs a control-connection operation under c.mu. If it fails
// because the server closed the session (idle timeout, flood protection,
// network cut...), it reconnects and retries once, so the user doesn't have
// to disconnect/reconnect by hand. If reconnecting fails too, the original
// error is returned.
func (c *FTPClient) control(op func(conn *goftp.ServerConn) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	err := op(c.conn)
	if !isConnLost(err) {
		return err
	}
	if !isServerReply(err) {
		c.log.err(err)
	}
	if rerr := c.reconnectLocked(); rerr != nil {
		return err
	}
	return op(c.conn)
}

// Keepalive sends a NOOP command to keep the control connection alive. If
// the server has dropped the session, it reconnects; only a failed
// reconnection is reported (and makes the manager declare the connection lost).
// Uses TryLock so it never blocks if another control operation is already running.
func (c *FTPClient) Keepalive() error {
	if !c.mu.TryLock() {
		return nil // another operation is in progress; connection is alive
	}
	defer c.mu.Unlock()
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	err := c.conn.NoOp()
	if isConnLost(err) {
		if !isServerReply(err) {
			c.log.err(err)
		}
		return c.reconnectLocked()
	}
	return err
}

func (c *FTPClient) Disconnect() error {
	c.mu.Lock()
	conn := c.conn
	c.conn = nil
	c.mu.Unlock()
	if conn != nil {
		return conn.Quit()
	}
	return nil
}

func (c *FTPClient) ListDir(path string) ([]RemoteFileEntry, error) {
	var entries []*goftp.Entry
	err := c.control(func(conn *goftp.ServerConn) error {
		var lerr error
		entries, lerr = conn.List(path)
		return lerr
	})
	if err != nil {
		return nil, err
	}
	return ftpEntries(path, entries), nil
}

func ftpEntries(path string, entries []*goftp.Entry) []RemoteFileEntry {
	var result []RemoteFileEntry
	for _, e := range entries {
		if e.Name == "." || e.Name == ".." {
			continue
		}
		entryPath := path
		if !strings.HasSuffix(entryPath, "/") {
			entryPath += "/"
		}
		entryPath += e.Name

		result = append(result, RemoteFileEntry{
			Name:    e.Name,
			Path:    entryPath,
			IsDir:   e.Type == goftp.EntryTypeFolder,
			Size:    int64(e.Size),
			ModTime: e.Time,
		})
	}
	return result
}

// ftpLister is a search worker's own FTP connection (jlaffaye/ftp can't run
// commands concurrently on one connection - same reason transfers dial
// their own). Opened once per search and reused for every folder.
type ftpLister struct {
	c    *FTPClient
	conn *goftp.ServerConn
	log  *sessionLog // quiet: a folder's lines are shown only if it fails
}

func (c *FTPClient) OpenLister() (Lister, error) {
	lg := c.log.quietCopy()
	lg.begin()
	conn, err := c.dial(lg)
	lg.end(err, nil)
	if err != nil {
		return nil, err
	}
	return &ftpLister{c: c, conn: conn, log: lg}, nil
}

// ListDir reconnects and retries once if the server dropped this connection,
// like FTPClient.control does for the main one.
func (l *ftpLister) ListDir(path string) (_ []RemoteFileEntry, err error) {
	l.log.begin()
	defer func() { l.log.end(err, nil) }()
	entries, err := l.conn.List(path)
	if isConnLost(err) {
		if conn, derr := l.c.dial(l.log); derr == nil {
			go l.conn.Quit()
			l.conn = conn
			entries, err = l.conn.List(path)
		}
	}
	if err != nil {
		return nil, err
	}
	return ftpEntries(path, entries), nil
}

func (l *ftpLister) Close() error {
	return l.conn.Quit()
}

func (c *FTPClient) MkDir(path string) error {
	return c.control(func(conn *goftp.ServerConn) error {
		return conn.MakeDir(path)
	})
}

func (c *FTPClient) Delete(path string) error {
	return c.control(func(conn *goftp.ServerConn) error {
		err := conn.Delete(path)
		if err == nil {
			return nil
		}
		if isConnLost(err) {
			return err // let control() reconnect and retry
		}
		return conn.RemoveDirRecur(path) // not a file: remove it as a directory
	})
}

func (c *FTPClient) Rename(oldPath, newPath string) error {
	return c.control(func(conn *goftp.ServerConn) error {
		return conn.Rename(oldPath, newPath)
	})
}

func (c *FTPClient) CurrentDir() (string, error) {
	var dir string
	err := c.control(func(conn *goftp.ServerConn) error {
		var derr error
		dir, derr = conn.CurrentDir()
		return derr
	})
	return dir, err
}

// Upload opens a dedicated FTP connection for this transfer so multiple uploads
// can run concurrently (each on its own control+data connection pair).
func (c *FTPClient) Upload(ctx context.Context, localPath, remotePath string, progress func(sent, total int64)) error {
	return c.UploadFrom(ctx, localPath, remotePath, 0, progress)
}

// UploadFrom sends localPath from byte offset (0 = whole file). A resumed
// upload appends to the partial remote file (APPE, the most widely
// supported way to resume an upload).
func (c *FTPClient) UploadFrom(ctx context.Context, localPath, remotePath string, offset int64, progress func(sent, total int64)) (err error) {
	c.mu.Lock()
	connected := c.conn != nil
	c.mu.Unlock()
	if !connected {
		return fmt.Errorf("not connected")
	}

	lg := c.log.quietCopy()
	lg.begin()
	defer func() { endTransferLog(lg, ctx, err) }()

	conn, err := c.dial(lg)
	if err != nil {
		return err
	}
	defer conn.Quit()

	f, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return err
		}
	}

	pr := &progressReader{ctx: ctx, r: f, total: info.Size(), sent: offset, cb: progress}
	if offset > 0 {
		err = conn.Append(remotePath, pr)
	} else {
		err = conn.Stor(remotePath, pr)
	}
	return err
}

// Download opens a dedicated FTP connection for this transfer so multiple downloads
// can run concurrently (each on its own control+data connection pair).
func (c *FTPClient) Download(ctx context.Context, remotePath, localPath string, progress func(received, total int64)) error {
	return c.DownloadFrom(ctx, remotePath, localPath, 0, progress)
}

// DownloadFrom fetches remotePath from byte offset (0 = whole file) with
// REST + RETR, writing after the first offset bytes of the local file.
func (c *FTPClient) DownloadFrom(ctx context.Context, remotePath, localPath string, offset int64, progress func(received, total int64)) (err error) {
	c.mu.Lock()
	connected := c.conn != nil
	c.mu.Unlock()
	if !connected {
		return fmt.Errorf("not connected")
	}

	lg := c.log.quietCopy()
	lg.begin()
	defer func() { endTransferLog(lg, ctx, err) }()

	conn, err := c.dial(lg)
	if err != nil {
		return err
	}
	defer conn.Quit()

	// SIZE must be sent on the control connection BEFORE RETR opens the data transfer.
	size, _ := conn.FileSize(remotePath)

	var resp *goftp.Response
	if offset > 0 {
		resp, err = conn.RetrFrom(remotePath, uint64(offset))
	} else {
		resp, err = conn.Retr(remotePath)
	}
	if err != nil {
		return err
	}
	defer resp.Close() // reads the final reply (226), before the log is closed (defers run last-in first-out)

	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return err
	}
	f, err := openLocalAt(localPath, offset)
	if err != nil {
		return err
	}
	defer f.Close()

	pw := &progressWriter{ctx: ctx, w: f, total: size, received: offset, cb: progress}
	_, err = io.Copy(pw, resp)
	return err
}

// endTransferLog closes the quiet log of a dedicated transfer connection.
func endTransferLog(lg *sessionLog, ctx context.Context, err error) {
	failure := transferFailure(ctx, err)
	if err != nil && failure == nil {
		lg.info("stopped", "")
	}
	lg.end(failure, keepTransferLines)
}

// transferFailure is the error to show for a transfer's log: a transfer
// stopped by the user (cancel, pause) isn't a failure, its full exchange
// isn't needed.
func transferFailure(ctx context.Context, err error) error {
	if err != nil && ctx != nil && ctx.Err() != nil {
		return nil
	}
	return err
}

// openLocalAt opens a download target: truncated when offset is 0, else cut
// to offset bytes and positioned there, ready to receive the rest.
func openLocalAt(localPath string, offset int64) (*os.File, error) {
	if offset <= 0 {
		return os.Create(localPath)
	}
	f, err := os.OpenFile(localPath, os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	if err := f.Truncate(offset); err != nil {
		f.Close()
		return nil, err
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// RemoteSize returns the size of a remote file (SIZE on the control connection).
func (c *FTPClient) RemoteSize(path string) (int64, error) {
	var size int64
	err := c.control(func(conn *goftp.ServerConn) error {
		var serr error
		size, serr = conn.FileSize(path)
		return serr
	})
	return size, err
}

type progressReader struct {
	ctx   context.Context
	r     io.Reader
	total int64
	sent  int64
	cb    func(sent, total int64)
	// started: the first Read happens once the destination is open (STOR
	// accepted, SFTP file created); it is reported even if cancelled, so
	// the queue knows the destination was touched.
	started bool
}

func (p *progressReader) Read(buf []byte) (int, error) {
	if !p.started {
		p.started = true
		if p.cb != nil {
			p.cb(p.sent, p.total)
		}
	}
	if p.ctx != nil {
		if err := p.ctx.Err(); err != nil {
			return 0, err
		}
	}
	n, err := p.r.Read(buf)
	p.sent += int64(n)
	if p.cb != nil {
		p.cb(p.sent, p.total)
	}
	return n, err
}

type progressWriter struct {
	ctx      context.Context
	w        io.Writer
	total    int64
	received int64
	cb       func(received, total int64)
	started  bool // see progressReader
}

func (p *progressWriter) Write(buf []byte) (int, error) {
	if !p.started {
		p.started = true
		if p.cb != nil {
			p.cb(p.received, p.total)
		}
	}
	if p.ctx != nil {
		if err := p.ctx.Err(); err != nil {
			return 0, err
		}
	}
	n, err := p.w.Write(buf)
	p.received += int64(n)
	if p.cb != nil {
		p.cb(p.received, p.total)
	}
	return n, err
}
