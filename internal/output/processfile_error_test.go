package output

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hxmbl/everything/internal/config"
)

type errReader struct {
	data []byte
	err  error
}

func (r *errReader) Read(p []byte) (int, error) {
	if len(r.data) > 0 {
		n := copy(p, r.data)
		r.data = r.data[n:]
		return n, nil
	}
	return 0, r.err
}

func TestCopyRestDistinguishesReadAndWriteErrors(t *testing.T) {
	readErr := errors.New("disk read failed")
	err := copyRest(&bytes.Buffer{}, &errReader{data: []byte("hi"), err: readErr})
	if !errors.Is(err, readErr) {
		t.Fatalf("expected read error, got %v", err)
	}
	if isOutputWriteError(err) {
		t.Fatalf("read error should not be classified as output write error: %v", err)
	}

	writeErr := errors.New("disk full")
	err = copyRest(&failWriter{err: writeErr}, strings.NewReader("hello"))
	if !errors.Is(err, writeErr) {
		t.Fatalf("expected write error, got %v", err)
	}
	if !isOutputWriteError(err) {
		t.Fatalf("write error should be classified as output write error: %v", err)
	}
}

func TestProcessFileMidCopyReadErrorDoesNotStopLaterFiles(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		buf := make([]byte, 8292) // 8192-byte peek + 100 bytes, then reset
		for i := range buf {
			buf[i] = 'a'
		}
		_, _ = conn.Write(buf)
		time.Sleep(200 * time.Millisecond)
		if tc, ok := conn.(*net.TCPConn); ok {
			_ = tc.SetLinger(0)
		}
		_ = conn.Close()
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// Wait for the server to send and for the data to arrive before duping.
	time.Sleep(200 * time.Millisecond)
	f, err := conn.(*net.TCPConn).File()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	socketPath := fmt.Sprintf("/dev/fd/%d", f.Fd())
	if _, err := os.Stat(socketPath); err != nil {
		t.Skipf("/dev/fd not available: %v", err)
	}

	dir := t.TempDir()
	goodPath := filepath.Join(dir, "good.txt")
	if err := os.WriteFile(goodPath, []byte("after\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	goodInfo, err := os.Stat(goodPath)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	cfg := &config.Config{OutputPath: filepath.Join(dir, "out.txt"), OmittedDisclaimer: true}

	// The bad "file" is the socket fd path. ProcessFile reads the 8192-byte
	// peek, writes the header + peek, then copyRest gets 100 bytes followed by
	// a connection-reset read error.
	badInfo, err := os.Stat(socketPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ProcessFile(socketPath, badInfo, &out, cfg, false, func() error { return nil }, func() error { return nil }); err != nil {
		t.Fatalf("mid-copy source read error should be skipped, got: %v", err)
	}
	if cfg.SkippedTotal == 0 {
		t.Fatalf("expected a recorded skip for the source read error")
	}

	// A later file must still be processed.
	if err := ProcessFile(goodPath, goodInfo, &out, cfg, false, func() error { return nil }, func() error { return nil }); err != nil {
		t.Fatalf("later file should still be processed, got: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "==== FILE: "+goodPath+" ====") {
		t.Fatalf("output missing later file header: %q", got)
	}
	if !strings.Contains(got, "after\n") {
		t.Fatalf("output missing later file content: %q", got)
	}
	<-done
}
