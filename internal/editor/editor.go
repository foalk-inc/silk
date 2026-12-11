// Package editor lets an editor's TypeScript find an app's packages and their
// types, with no node_modules: Write writes .udone/tsconfig.json, which the
// app's own tsconfig.json extends. It points TypeScript at the packages in
// udone's cache, paths of this machine, so it is not committed; the app's
// tsconfig.json, its aliases and options, is.
package editor

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/files"
	"github.com/foalk-inc/udone/internal/tsconfig"
)

// header opens the file Write writes.
const header = "// Written by udone for the editor; the app's tsconfig.json extends it. Not to be edited or committed.\n"

// Config is what Write needs to know.
type Config struct {
	PkgDir       string   // the unpacked packages of the lock, and of their types
	Dependencies []string // the packages package.json declares
	// JSXImportSource is the package whose JSX types the app uses, such as
	// "react", or empty for none.
	JSXImportSource string
	Plugins         []string // the app's, which may load one package in place of another
}

// Write writes .udone/tsconfig.json in appDir, and the declarations it needs,
// and reports whether that changed it.
//
// TypeScript looks for a package it does not find in a node_modules in each
// of typeRoots, so the file need not list the packages in paths, where the
// app's aliases would replace them. There it reads a package's types and
// main, but not its exports, so each import udone resolves, a subpath such as
// @solidjs/web/jsx-runtime among them, is declared in .udone/types, the first
// root, as the declaration file it means. That is also how react is
// preact/compat with the preact-compat plugin. The cache's packages are the
// roots after it, for an import made since.
func Write(appDir string, c Config) (changed bool, err error) {
	found, err := typePaths(appDir, c)
	if err != nil {
		return false, err
	}
	generated := filepath.Join(appDir, filepath.FromSlash(tsconfig.Generated))
	types := filepath.Join(filepath.Dir(generated), "types")
	if err := os.RemoveAll(types); err != nil {
		return false, err
	}
	for _, specifier := range slices.Sorted(maps.Keys(found)) {
		name := filepath.Join(types, filepath.FromSlash(specifier)+".d.ts")
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return false, err
		}
		if err := os.WriteFile(name, []byte(declaredAs(found[specifier][0])), 0o644); err != nil {
			return false, err
		}
	}
	roots := []string{"./types", filepath.ToSlash(c.PkgDir), filepath.ToSlash(filepath.Join(c.PkgDir, "@types"))}
	options := map[string]any{
		"target":                     "esnext",
		"module":                     "esnext",
		"moduleResolution":           "bundler",
		"lib":                        []string{"esnext", "dom"},
		"types":                      []string{}, // only what the app imports
		"typeRoots":                  roots,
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
	content, err := json.MarshalIndent(map[string]any{
		"compilerOptions": options,
		"include":         []string{"../src"},
	}, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(generated), 0o755); err != nil {
		return false, err
	}
	return files.Replace(generated, append([]byte(header), append(content, '\n')...))
}

// declaredAs declares a module as the declaration file named file: as its
// one export, if that is how file exports, or else as its exports.
func declaredAs(file string) string {
	target := filepath.ToSlash(file)
	for _, ext := range [][2]string{{".d.ts", ""}, {".d.mts", ".mjs"}, {".d.cts", ".cjs"}} {
		if stem, ok := strings.CutSuffix(target, ext[0]); ok {
			target = stem + ext[1]
			break
		}
	}
	quoted, _ := json.Marshal(target) // not actionable: a string always marshals
	source, _ := os.ReadFile(file)    // none: declared as an ES module
	if exportEquals.Match(source) {
		return "import target = require(" + string(quoted) + ");\nexport = target;\n"
	}
	declared := "export * from " + string(quoted) + ";\n"
	if defaultExport.Match(source) {
		declared += "export { default } from " + string(quoted) + ";\n"
	}
	return declared
}

// How a declaration file exports: one value, or a default among others.
var (
	exportEquals  = regexp.MustCompile(`(?m)^\s*export\s*=`)
	defaultExport = regexp.MustCompile(`\bexport\s+default\b|\bas\s+default\b`)
)
