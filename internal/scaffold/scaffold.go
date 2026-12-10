// Package scaffold writes a new app from a template.
package scaffold

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The templates declare no dependencies: tidy adds what they import, at the
// newest versions, so they never go stale. Only packages of types, which no
// import names, are declared, as devDependencies.
//
//go:embed all:templates
var templates embed.FS

// Templates lists the names Write accepts, sorted.
func Templates() []string {
	entries, err := templates.ReadDir("templates")
	if err != nil {
		panic(err) // embedded at build time
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// Write writes the template named name into dir, which must be missing or
// empty, so that nothing of the user's is ever overwritten.
func Write(dir, name string) error {
	if !slices.Contains(Templates(), name) {
		return fmt.Errorf("unknown template %q; the templates are: %s", name, strings.Join(Templates(), ", "))
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("%s is not empty", dir)
	}
	root, err := fs.Sub(templates, "templates/"+name)
	if err != nil {
		return err
	}
	return fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
}
