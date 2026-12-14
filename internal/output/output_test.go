// Tests for reading file content and for output helpers.

package output

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hxmbl/everything/internal/config"
)

func TestReadWholeFile(t *testing.T) {
	// Test normal read - head is provided externally, file is at position after head
	f, err := os.CreateTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	content := "hello world"
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}

	// Read the head first (simulating the peek)
	head := make([]byte, 3)
	n, err := f.Read(head)
	if err != nil {
		t.Fatal(err)
	}
	head = head[:n]

	// Now read the rest using readWholeFile (file position is after head)
	data, err := readWholeFile(head, f)
	if err != nil {
		t.Errorf("readWholeFile failed: %v", err)
	}
	if string(data) != content {
		t.Errorf("got %q, want %q", string(data), content)
	}

	// Test error case - unreadable file
	badFile, err := os.CreateTemp("", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(badFile.Name())
	badFile.Close()

	// Try to read from closed file
	_, err = readWholeFile([]byte("x"), badFile)
	if err == nil {
		t.Error("expected error for closed file")
	}
}


func TestProcessFileWriteError(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(src, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{OutputPath: filepath.Join(dir, "out.txt")}
	werr := errors.New("disk full")
	err = ProcessFile(src, info, &failWriter{err: werr}, cfg, false, func() error { return nil }, func() error { return nil })
	if err == nil {
		t.Fatal("expected write error, got nil")
	}
	if !errors.Is(err, werr) {
		t.Fatalf("expected wrapped write error %v, got %v", werr, err)
	}
	if got := err.Error(); !strings.Contains(got, cfg.OutputPath) {
		t.Fatalf("error should include output path, got: %s", got)
	}
}

func TestProcessFileWriteErrorJSON(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(src, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{OutputPath: filepath.Join(dir, "out.jsonl"), JSON: true, JSONL: true}
	werr := errors.New("disk full")
	err = ProcessFile(src, info, &failWriter{err: werr}, cfg, false, func() error { return nil }, func() error { return nil })
	if err == nil {
		t.Fatal("expected write error, got nil")
	}
	if !errors.Is(err, werr) {
		t.Fatalf("expected wrapped write error %v, got %v", werr, err)
	}
	if got := err.Error(); !strings.Contains(got, cfg.OutputPath) {
		t.Fatalf("error should include output path, got: %s", got)
	}
}

func TestProcessFileWriteErrorStdoutName(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(src, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{}
	werr := errors.New("broken pipe")
	err = ProcessFile(src, info, &failWriter{err: werr}, cfg, false, func() error { return nil }, func() error { return nil })
	if err == nil {
		t.Fatal("expected write error, got nil")
	}
	if got := err.Error(); !strings.Contains(got, "stdout") {
		t.Fatalf("error should include stdout name, got: %s", got)
	}
}
