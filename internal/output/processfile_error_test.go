package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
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

type fakeInfo struct {
	name string
	size int64
	mode fs.FileMode
}

func (fi fakeInfo) Name() string       { return fi.name }
func (fi fakeInfo) Size() int64        { return fi.size }
func (fi fakeInfo) Mode() fs.FileMode  { return fi.mode }
func (fi fakeInfo) ModTime() time.Time { return time.Time{} }
func (fi fakeInfo) IsDir() bool        { return false }
func (fi fakeInfo) Sys() any           { return nil }

func TestProcessFileMidCopyReadErrorDoesNotStopLaterFiles(t *testing.T) {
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

	// 8192-byte peek + 100 bytes, then a source read error mid-copy.
	badData := bytes.Repeat([]byte("a"), 8292)
	bad := &errReader{data: badData, err: errors.New("disk read failed")}
	if err := processOpenedFile("bad.txt", fakeInfo{name: "bad.txt", size: int64(len(badData))}, bad, &out, cfg, false, func() error { return nil }, func() error { return nil }); err != nil {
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
}

func TestProcessFileMidCopyReadErrorJSONLContinues(t *testing.T) {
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
	cfg := &config.Config{OutputPath: filepath.Join(dir, "out.jsonl"), JSON: true, JSONL: true, OmittedDisclaimer: true}

	badData := bytes.Repeat([]byte("b"), 8292)
	bad := &errReader{data: badData, err: errors.New("disk read failed")}
	if err := processOpenedFile("bad.txt", fakeInfo{name: "bad.txt", size: int64(len(badData))}, bad, &out, cfg, false, func() error { return nil }, func() error { return nil }); err != nil {
		t.Fatalf("mid-copy source read error should be skipped in JSONL, got: %v", err)
	}
	if cfg.SkippedTotal == 0 {
		t.Fatalf("expected a recorded skip for the source read error")
	}
	if err := ProcessFile(goodPath, goodInfo, &out, cfg, false, func() error { return nil }, func() error { return nil }); err != nil {
		t.Fatalf("later file should still be processed, got: %v", err)
	}

	// The output must remain well-formed JSONL and contain the later file.
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var sawGood bool
	for i, line := range lines {
		var rec map[string]string
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("line %d is not valid JSON: %v\nline: %s", i, err, line)
		}
		if rec["path"] == goodPath {
			sawGood = true
			if rec["content"] != "after\n" {
				t.Fatalf("good file content = %q, want %q", rec["content"], "after\n")
			}
		}
	}
	if !sawGood {
		t.Fatalf("later good file record not found in output: %s", out.String())
	}
}
