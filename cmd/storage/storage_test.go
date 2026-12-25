//go:build !js

package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFailedWriteKeepsTheOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "save")
	if err := Write(path, []byte("old")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(path), 0500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(filepath.Dir(path), 0700)
	if err := Write(path, []byte("new")); err == nil && os.Geteuid() != 0 {
		t.Fatal("a read-only folder reported success")
	}
	if got, err := Read(path); err != nil || os.Geteuid() != 0 && string(got) != "old" {
		t.Fatalf("read %q, %v", got, err)
	}
}
