package store

import (
	"encoding/json"
	"errors"
	"os"
)

// ErrNotFound is returned when a requested record file does not exist.
var ErrNotFound = errors.New("record not found")

// ReadJSON loads a JSON document into v.
func ReadJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return json.Unmarshal(data, v)
}

// Exists reports whether the given path exists.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
