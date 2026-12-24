package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotatingWriterRotatesAndKeepsBackups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	w := newRotatingWriter(path, 10, 2)
	for _, part := range []string{"1234567890", "abcdefghij", "ABCDEFGHIJ"} {
		if _, err := w.Write([]byte(part)); err != nil {
			t.Fatalf("write %q: %v", part, err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "ABCDEFGHIJ" {
		t.Fatalf("current log = %q err=%v", string(got), err)
	}
	got, err = os.ReadFile(path + ".1")
	if err != nil || string(got) != "abcdefghij" {
		t.Fatalf("backup .1 = %q err=%v", string(got), err)
	}
	got, err = os.ReadFile(path + ".2")
	if err != nil || string(got) != "1234567890" {
		t.Fatalf("backup .2 = %q err=%v", string(got), err)
	}
	if _, err := os.Stat(path + ".3"); !os.IsNotExist(err) {
		t.Fatalf("unexpected backup .3")
	}
}

func TestSetupCreatesLogFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	path, err := Setup(dir)
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if !strings.HasSuffix(path, "app.log") {
		t.Fatalf("unexpected log path %q", path)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("log dir missing: %v", err)
	}
}
