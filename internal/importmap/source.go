package importmap

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// compiledExts are the extensions of app files that are compiled, in the
// order esbuild tries them for an import without one. A plain .js is served
// and built as it is, so an import of it needs its extension.
var compiledExts = []string{".tsx", ".ts", ".jsx"}

// compiledFilter matches the files that are compiled, as an esbuild filter.
var compiledFilter = `\.(` + strings.ReplaceAll(strings.Join(compiledExts, "|"), ".", "") + `)$`

// Compiled reports whether a file with this extension is compiled, and so is
// built as a .js file.
func Compiled(ext string) bool { return slices.Contains(compiledExts, ext) }

// Entry finds the app's entry module: the one src/main with a script
// extension.
func Entry(appDir string) (string, error) {
	var found []string
	for _, ext := range append(slices.Clone(compiledExts), ".js") {
		name := filepath.Join(appDir, "src", "main"+ext)
		if _, err := os.Stat(name); err == nil {
			found = append(found, filepath.Base(name))
		}
	}
	switch len(found) {
	case 0:
		return "", errors.New("src/main.tsx, main.ts, main.jsx or main.js is missing")
	case 1:
		return filepath.Join(appDir, "src", found[0]), nil
	}
	return "", fmt.Errorf("src has more than one entry: %s", strings.Join(found, ", "))
}

// Extensionless names the compiled file an import without an extension means,
// as the browser asks for it. The file must be unique.
func Extensionless(app fs.FS, name string) (string, error) {
	var found []string
	for _, ext := range compiledExts {
		if info, err := fs.Stat(app, name+ext); err == nil && !info.IsDir() {
			found = append(found, name+ext)
		}
	}
	switch len(found) {
	case 0:
		return "", fs.ErrNotExist
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("%s is ambiguous: %s", name, strings.Join(found, ", "))
}
