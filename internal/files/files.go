// Package files writes the files that udone keeps in an app.
package files

import (
	"bytes"
	"os"
)

// Replace writes content to name atomically and reports whether it changed
// anything: a file that already holds content is left alone.
func Replace(name string, content []byte) (bool, error) {
	if old, err := os.ReadFile(name); err == nil && bytes.Equal(old, content) {
		return false, nil
	}
	if err := os.WriteFile(name+".tmp", content, 0o644); err != nil {
		return false, err
	}
	return true, os.Rename(name+".tmp", name)
}
