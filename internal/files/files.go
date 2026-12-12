// Package files writes the files that udone keeps in an app.
package files

import (
	"bytes"
	"os"
	"path/filepath"
)

// Replace writes content to name atomically and reports whether it changed
// anything: a file that already holds content is left alone.
func Replace(name string, content []byte) (bool, error) {
	if old, err := os.ReadFile(name); err == nil && bytes.Equal(old, content) {
		return false, nil
	}
	f, err := os.CreateTemp(filepath.Dir(name), ".udone-*")
	if err != nil {
		return false, err
	}
	tmp := f.Name()
	_, werr := f.Write(content)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Chmod(tmp, 0o644)
	}
	if werr == nil {
		werr = os.Rename(tmp, name)
	}
	if werr != nil {
		_ = os.Remove(tmp)
		return false, werr
	}
	return true, nil
}
