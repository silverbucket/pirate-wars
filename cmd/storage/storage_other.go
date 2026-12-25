//go:build !js

package storage

import (
	"os"
	"path/filepath"
)

const SaveFailed = "Save failed. Check folder permissions and free space."

func ConfigDir() (string, error) { return os.UserConfigDir() }

// Write replaces a file whole, or fails and leaves the old one.
func Write(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func Read(path string) ([]byte, error) { return os.ReadFile(path) }

// Warning is empty: a desktop save that fails says so when it happens.
func Warning() string { return "" }
