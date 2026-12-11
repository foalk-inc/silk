// Package editor lets an editor's TypeScript find an app's packages and their
// types, with no node_modules: Write writes the app's tsconfig.json, which maps
// each import to the declaration file in udone's cache. The app configures
// TypeScript in package.json ("udone": {"compilerOptions": {...}}), so
// tsconfig.json is never edited by hand and need not be committed.
package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/foalk-inc/udone/internal/files"
)

// header opens every tsconfig.json that Write writes. A file without it is
// someone else's, and never overwritten.
const header = "// Written by udone from package.json: set compilerOptions in \"udone\" there.\n"

// jsxOptions say how TypeScript compiles JSX. udone takes that from the
// framework the app declares, so an app setting them would have the editor
// check its JSX against one framework while dev and build compile it for
// another.
var jsxOptions = []string{"jsx", "jsxImportSource", "jsxFactory", "jsxFragmentFactory"}

// Config is what Write needs to know.
type Config struct {
	PkgDir       string   // the unpacked packages of the lock, and of their types
	Dependencies []string // the packages package.json declares
	// JSXImportSource is the package whose JSX types the app uses, such as
	// "react", or empty for none.
	JSXImportSource string
	Plugins         []string // the app's, which may load one package in place of another
	// CompilerOptions are the app's own, from package.json. Each replaces
	// the option of that name, except paths, whose entries are added.
	CompilerOptions map[string]json.RawMessage
}

// written reports whether appDir has a tsconfig.json that Write wrote.
func written(appDir string) bool {
	content, err := os.ReadFile(filepath.Join(appDir, "tsconfig.json"))
	return err == nil && bytes.HasPrefix(content, []byte(header))
}

// Write writes appDir/tsconfig.json and reports whether that changed it. A
// tsconfig.json of someone else's is an error, and left as it is.
func Write(appDir string, c Config) (changed bool, err error) {
	name := filepath.Join(appDir, "tsconfig.json")
	if _, err := os.Stat(name); err == nil && !written(appDir) {
		return false, fmt.Errorf("%s was not written by udone, which reads only package.json: move its compilerOptions to \"udone\": {\"compilerOptions\": ...} there, and remove it", name)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	paths, err := typePaths(appDir, c)
	if err != nil {
		return false, err
	}
	options := map[string]any{
		"target":                     "esnext",
		"module":                     "esnext",
		"moduleResolution":           "bundler",
		"lib":                        []string{"esnext", "dom"},
		"types":                      []string{}, // only what the app imports
		"typeRoots":                  []string{filepath.ToSlash(filepath.Join(c.PkgDir, "@types"))},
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
	for key, value := range c.CompilerOptions {
		if slices.Contains(jsxOptions, key) {
			return false, fmt.Errorf("package.json: udone.compilerOptions.%s: udone compiles JSX for the framework package.json declares, and tells the editor the same; remove it", key)
		}
		if key != "paths" {
			options[key] = value
			continue
		}
		var added map[string][]string
		if err := json.Unmarshal(value, &added); err != nil {
			return false, fmt.Errorf("package.json: udone.compilerOptions.paths: %w", err)
		}
		maps.Copy(paths, added)
	}
	options["paths"] = paths
	content, err := json.MarshalIndent(map[string]any{
		"compilerOptions": options,
		"include":         []string{"src"},
	}, "", "  ")
	if err != nil {
		return false, err
	}
	return files.Replace(name, append([]byte(header), append(content, '\n')...))
}
