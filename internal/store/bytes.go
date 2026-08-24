package store

import (
	"os"
	"path/filepath"
)

// WriteBytesAtomic persists raw bytes via a temp file and rename.
func WriteBytesAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".tmp-bytes")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// ReadBytes returns the raw content of a file.
func ReadBytes(path string) ([]byte, error) {
	return os.ReadFile(path)
}
