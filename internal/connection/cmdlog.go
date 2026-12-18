package connection

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Command log (v1.8.2 #167): what GlideFTP sends to the servers and what they
// answer, shown in the "Journal" tab of the transfer queue. Lines are batched
// and handed to the sink set by the app (a Wails event); nothing is kept on
// disk. Passwords never reach a line (PASS is masked on the wire).

// LogLine is one line of the command log.
type LogLine struct {
	Seq    int64  `json:"seq"`
	Time   int64  `json:"time"` // Unix milliseconds
	ConnID string `json:"connId"`
	Host   string `json:"host"`
	// Kind: "cmd" (sent), "reply" (server answer), "error" (failure without
	// a server answer: network, TLS, SSH...), "info" (GlideFTP event, Key +
	// Arg translated by the frontend).
	Kind string `json:"kind"`
	Text string `json:"text,omitempty"`
	Key  string `json:"key,omitempty"`
	Arg  string `json:"arg,omitempty"`
}

var (
	logSeq     atomic.Int64
	logMu      sync.Mutex
	logPending []LogLine
	logSink    func([]LogLine)
	logTimer   *time.Timer
)

// logFlushDelay groups the lines of a burst (a recursive delete, a login)
// into one event instead of one event per line.
const logFlushDelay = 200 * time.Millisecond

// SetLogSink registers the function receiving batches of log lines.
func SetLogSink(fn func([]LogLine)) {
	logMu.Lock()
	logSink = fn
	logMu.Unlock()
}

func pushLog(lines ...LogLine) {
	if len(lines) == 0 {
		return
	}
	logMu.Lock()
	defer logMu.Unlock()
	if logSink == nil {
		return
	}
	logPending = append(logPending, lines...)
	if logTimer == nil {
		logTimer = time.AfterFunc(logFlushDelay, flushLog)
	}
}

func flushLog() {
	logMu.Lock()
	lines := logPending
	logPending = nil
	logTimer = nil
	sink := logSink
	logMu.Unlock()
	if sink != nil && len(lines) > 0 {
		sink(lines)
	}
}

// sessionLog writes the lines of one connection (control connection, search
// worker, transfer...). A quiet log keeps the lines of the current operation
// aside and only publishes them if it fails, so 4 search workers listing
// thousands of folders or a batch of transfers don't drown the log. All
// methods accept a nil receiver (client created without a log).
type sessionLog struct {
	connID string
	host   string
	quiet  bool
	mu     sync.Mutex
	buf    []LogLine
}

func newSessionLog(connID, host string) *sessionLog {
	return &sessionLog{connID: connID, host: host}
}

// quietCopy returns a quiet log with the same connection tag.
func (l *sessionLog) quietCopy() *sessionLog {
	if l == nil {
		return nil
	}
	return &sessionLog{connID: l.connID, host: l.host, quiet: true}
}

func (l *sessionLog) line(kind, text string) LogLine {
	return LogLine{
		Seq:    logSeq.Add(1),
		Time:   time.Now().UnixMilli(),
		ConnID: l.connID,
		Host:   l.host,
		Kind:   kind,
		Text:   text,
	}
}

func (l *sessionLog) add(ln LogLine) {
	if l.quiet {
		l.mu.Lock()
		l.buf = append(l.buf, ln)
		l.mu.Unlock()
		return
	}
	pushLog(ln)
}

func (l *sessionLog) cmd(text string) {
	if l != nil {
		l.add(l.line("cmd", text))
	}
}

func (l *sessionLog) reply(text string) {
	if l != nil {
		l.add(l.line("reply", text))
	}
}

func (l *sessionLog) err(e error) {
	if l != nil && e != nil {
		l.add(l.line("error", e.Error()))
	}
}

func (l *sessionLog) info(key, arg string) {
	if l != nil {
		ln := l.line("info", "")
		ln.Key, ln.Arg = key, arg
		l.add(ln)
	}
}

// begin starts a new operation on a quiet log (drops what the last one kept).
func (l *sessionLog) begin() {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.buf = nil
	l.mu.Unlock()
}

// end closes the operation of a quiet log: on failure every line of it is
// published (with the error), on success only the lines `keep` selects
// (nil = none).
func (l *sessionLog) end(failure error, keep func([]LogLine) []LogLine) {
	if l == nil {
		return
	}
	l.mu.Lock()
	buf := l.buf
	l.buf = nil
	l.mu.Unlock()
	if failure != nil {
		pushLog(buf...)
		if !isServerReply(failure) { // a server reply is already in buf
			pushLog(l.line("error", failure.Error()))
		}
		return
	}
	if keep != nil {
		pushLog(keep(buf)...)
	}
}

// AttachLog gives a client its command log, tagged with the connection id
// ("" for a connection test) and the host shown in front of each line.
func AttachLog(c Client, connID, host string) {
	if t, ok := c.(interface{ setLog(*sessionLog) }); ok {
		t.setLog(newSessionLog(connID, host))
	}
}

// ── FTP wire ─────────────────────────────────────────────────────────────────

// ftpWire receives the control-connection traffic of jlaffaye/ftp
// (DialWithDebugOutput: commands, replies and directory listings all go to
// the same writer, in order) and turns it into log lines. The direction is
// worked out from the FTP grammar: a reply starts with 3 digits, a
// multi-line reply runs from "NNN-" to "NNN ", and after a 1xx reply the
// lines up to the final reply are listing data (counted, not shown). The
// library never pipelines commands, so this is unambiguous in practice.
type ftpWire struct {
	log     *sessionLog
	partial []byte
	multi   string // code of the multi-line reply being read
	inData  bool   // between a 1xx reply and the final one
	dataN   int
}

var ftpReplyRe = regexp.MustCompile(`^(\d{3})([ -]|$)`)

func (w *ftpWire) Write(p []byte) (int, error) {
	w.partial = append(w.partial, p...)
	for {
		i := bytes.IndexByte(w.partial, '\n')
		if i < 0 {
			break
		}
		ln := strings.TrimRight(string(w.partial[:i]), "\r")
		w.partial = w.partial[i+1:]
		w.handle(ln)
	}
	return len(p), nil
}

func (w *ftpWire) handle(ln string) {
	if w.multi != "" {
		w.log.reply(ln)
		if strings.HasPrefix(ln, w.multi+" ") || ln == w.multi {
			w.finishReply(w.multi)
		}
		return
	}
	if m := ftpReplyRe.FindStringSubmatch(ln); m != nil {
		w.log.reply(ln)
		if m[2] == "-" {
			w.multi = m[1]
			return
		}
		w.finishReply(m[1])
		return
	}
	if w.inData {
		w.dataN++
		return
	}
	w.log.cmd(maskFTPCommand(ln))
}

func (w *ftpWire) finishReply(code string) {
	w.multi = ""
	if code[0] == '1' {
		w.inData = true
		w.dataN = 0
		return
	}
	if w.inData {
		w.inData = false
		if w.dataN > 0 {
			w.log.info("listing", strconv.Itoa(w.dataN))
		}
	}
}

// maskFTPCommand hides the password of PASS (and ACCT, same kind of secret).
func maskFTPCommand(ln string) string {
	up := strings.ToUpper(ln)
	for _, c := range []string{"PASS", "ACCT"} {
		if up == c || strings.HasPrefix(up, c+" ") {
			return c + " ********"
		}
	}
	return ln
}

// keepTransferLines keeps, from a successful transfer's lines, the transfer
// command itself (RETR / STOR / APPE, with REST) and the replies that follow
// it; the login, TYPE and PASV of the dedicated connection are left out.
func keepTransferLines(buf []LogLine) []LogLine {
	var out []LogLine
	keeping := false
	for _, ln := range buf {
		if ln.Kind == "cmd" {
			up := strings.ToUpper(ln.Text)
			keeping = false
			for _, c := range []string{"RETR ", "STOR ", "APPE ", "REST "} {
				if strings.HasPrefix(up, c) {
					keeping = true
				}
			}
		}
		if keeping {
			out = append(out, ln)
		}
	}
	return out
}
