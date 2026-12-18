package connection

import (
	"errors"
	"strings"
	"testing"
)

func quietLines(l *sessionLog) []LogLine {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]LogLine(nil), l.buf...)
}

func describe(lines []LogLine) string {
	var b []string
	for _, ln := range lines {
		s := ln.Kind + ":" + ln.Text
		if ln.Key != "" {
			s = ln.Kind + ":" + ln.Key + "=" + ln.Arg
		}
		b = append(b, s)
	}
	return strings.Join(b, "|")
}

func TestFTPWire(t *testing.T) {
	lg := &sessionLog{connID: "c", host: "h", quiet: true}
	w := &ftpWire{log: lg}
	// Chunks cut anywhere, like the real reads.
	for _, chunk := range []string{
		"220 Welcome\r\nUSER bob\r\n331 Password\r", "\nPASS secret\r\n230 OK\r\n",
		"FEAT\r\n211-Features:\r\n MDTM\r\n SIZE\r\n211 End\r\n",
		"EPSV\r\n229 Entering (|||5000|)\r\nLIST /data\r\n150 Here\r\n",
		"drwxr-xr-x 2 a b 0 Jan 1 a\r\n-rw-r--r-- 1 a b 3 Jan 1 f.txt\r\n",
		"226 Done\r\nDELE /x\r\n550 Permission denied\r\n",
	} {
		w.Write([]byte(chunk))
	}
	got := describe(quietLines(lg))
	want := strings.Join([]string{
		"reply:220 Welcome", "cmd:USER bob", "reply:331 Password", "cmd:PASS ********", "reply:230 OK",
		"cmd:FEAT", "reply:211-Features:", "reply: MDTM", "reply: SIZE", "reply:211 End",
		"cmd:EPSV", "reply:229 Entering (|||5000|)", "cmd:LIST /data", "reply:150 Here",
		"reply:226 Done", "info:listing=2", "cmd:DELE /x", "reply:550 Permission denied",
	}, "|")
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	if strings.Contains(got, "secret") {
		t.Fatal("password leaked")
	}
}

func TestMaskFTPCommand(t *testing.T) {
	for in, want := range map[string]string{
		"PASS hunter2": "PASS ********", "pass x": "PASS ********", "PASS": "PASS ********",
		"ACCT acc": "ACCT ********", "PASV": "PASV", "USER pass": "USER pass",
	} {
		if got := maskFTPCommand(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestQuietLog(t *testing.T) {
	var got []LogLine
	SetLogSink(func(l []LogLine) { got = append(got, l...) })
	defer SetLogSink(nil)

	lg := (&sessionLog{connID: "c", host: "h"}).quietCopy()
	lg.begin()
	lg.cmd("USER bob")
	lg.reply("230 OK")
	lg.cmd("TYPE I")
	lg.reply("200 OK")
	lg.cmd("RETR /a.mkv")
	lg.reply("150 Opening")
	lg.reply("226 Done")
	lg.end(nil, keepTransferLines)
	lg.begin()
	lg.cmd("LIST /b")
	lg.end(errors.New("boom"), nil)
	lg.begin()
	lg.cmd("LIST /c")
	lg.end(nil, nil)
	flushLog()

	want := "cmd:RETR /a.mkv|reply:150 Opening|reply:226 Done|cmd:LIST /b|error:boom"
	if d := describe(got); d != want {
		t.Fatalf("got  %s\nwant %s", d, want)
	}
}
