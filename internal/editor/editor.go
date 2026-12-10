// Package editor lets an editor's TypeScript find an app's packages and their
// types, with nothing installed in the app: Write links its node_modules to the
// unpacked packages in the cache, and writes its tsconfig.json. The app
// configures TypeScript in package.json ("udone": {"compilerOptions": {...}}),
// so tsconfig.json is never edited by hand and need not be committed.
package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/foalk-inc/udone/internal/files"
)

// header opens every tsconfig.json that Write writes. A file without it is
// someone else's.
const header = "// Written by udone from package.json: set compilerOptions in \"udone\" there.\n"

// Config is what Write needs to know.
type Config struct {
	PkgDir string // the unpacked packages of the lock, a directory named node_modules
	// JSXImportSource is the package whose JSX types the app uses, such as
	// "react", or empty for none.
	JSXImportSource string
	PreactCompat    bool // react and react-dom are preact/compat
	// CompilerOptions are the app's own, from package.json. Each replaces
	// the option of that name.
	CompilerOptions map[string]json.RawMessage
}

// Write links appDir/node_modules to c.PkgDir and writes appDir/tsconfig.json,
// replacing what it wrote before, so that they follow the lock and
// package.json. A node_modules or tsconfig.json of someone else's is left as it
// is, and named in the error.
func Write(appDir string, c Config) error {
	return errors.Join(
		linkModules(filepath.Join(appDir, "node_modules"), c.PkgDir),
		writeConfig(filepath.Join(appDir, "tsconfig.json"), c),
	)
}

// linkModules makes name a link to pkgDir.
func linkModules(name, pkgDir string) error {
	if _, err := os.Lstat(name); err == nil {
		old, err := os.Readlink(name)
		// A link of udone's leads to <cache>/trees/<lock>/node_modules.
		if err != nil || filepath.Base(old) != "node_modules" || filepath.Base(filepath.Dir(filepath.Dir(old))) != "trees" {
			return fmt.Errorf("%s was not made by udone; remove it to let udone link it", name)
		}
		if old == pkgDir {
			return nil
		}
		if err := os.Remove(name); err != nil { // the link, not what it leads to
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return link(pkgDir, name)
}

// writeConfig writes the tsconfig.json for c to name.
func writeConfig(name string, c Config) error {
	old, err := os.ReadFile(name)
	if err == nil && !bytes.HasPrefix(old, []byte(header)) {
		return fmt.Errorf("%s was not written by udone; remove it to let udone write it from package.json", name)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	options := map[string]any{
		"target":                     "esnext",
		"module":                     "esnext",
		"moduleResolution":           "bundler",
		"lib":                        []string{"esnext", "dom"},
		"types":                      []string{}, // only what the app imports
		"strict":                     true,
		"allowImportingTsExtensions": true, // udone serves "./Counter.tsx" as written
		"isolatedModules":            true, // files are compiled one at a time
		"noEmit":                     true,
		"skipLibCheck":               true,
	}
	if c.JSXImportSource != "" {
		options["jsx"] = "react-jsx"
		options["jsxImportSource"] = c.JSXImportSource
	}
	if c.JSXImportSource == "@solidjs/web" {
		options["jsx"] = "preserve" // Solid's own compiler turns JSX into code
	}
	if c.PreactCompat {
		options["paths"] = map[string][]string{
			"react":       {"./node_modules/preact/compat"},
			"react/*":     {"./node_modules/preact/compat/*"},
			"react-dom":   {"./node_modules/preact/compat"},
			"react-dom/*": {"./node_modules/preact/compat/*"},
		}
	}
	for key, value := range c.CompilerOptions {
		options[key] = value
	}
	content, err := json.MarshalIndent(map[string]any{
		"compilerOptions": options,
		"include":         []string{"src"},
	}, "", "  ")
	if err != nil {
		return err
	}
	_, err = files.Replace(name, append([]byte(header), append(content, '\n')...))
	return err
}
