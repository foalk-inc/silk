// Package editor lets an editor's TypeScript find the app's packages and their
// types, with no node_modules: Write keeps a directory in the app that links
// to the unpacked packages in the cache, and writes the app's tsconfig.json,
// which maps bare imports onto it. The app configures TypeScript in
// package.json instead ("udone": {"compilerOptions": {...}}), so tsconfig.json
// is never edited by hand and need not be committed.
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
	"strings"

	"github.com/foalk-inc/udone/internal/files"
)

// Dir is the directory, inside the app, that Write keeps. It ignores itself in
// git, so a clone never holds it and running udone makes it again.
const Dir = ".udone"

// header opens every tsconfig.json that Write writes. A file without it is
// someone else's, and Write leaves it alone.
const header = "// Written by udone from package.json: set compilerOptions in \"udone\" there.\n"

// ErrNotWritten is returned when the app's tsconfig.json was not written by
// udone, and so was left as it is.
var ErrNotWritten = errors.New("tsconfig.json was not written by udone; left as it is")

// Config is what Write needs to know.
type Config struct {
	Packages string // the unpacked packages of the lock
	Types    string // the unpacked packages of types, below @types
	// Framework is the package whose JSX the app writes: "solid-js", "react",
	// "preact", or empty for none.
	Framework string
	// CompilerOptions are the app's own, from package.json. Each replaces
	// the option of that name, except paths, whose entries are added.
	CompilerOptions map[string]json.RawMessage
}

// Write makes Dir in appDir, with the links "packages" and "types" to the
// directories of c, and writes appDir/tsconfig.json. Links and a tsconfig.json
// of udone's already there are replaced, so that they follow the lock and
// package.json. A tsconfig.json of someone else's is left alone, and
// ErrNotWritten returned once the links are made.
func Write(appDir string, c Config) error {
	dir := filepath.Join(appDir, Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if _, err := files.Replace(filepath.Join(dir, ".gitignore"), []byte("*\n")); err != nil {
		return err
	}
	for name, target := range map[string]string{"packages": c.Packages, "types": c.Types} {
		if err := link(filepath.Join(dir, name), target); err != nil {
			return err
		}
	}

	name := filepath.Join(appDir, "tsconfig.json")
	old, err := os.ReadFile(name)
	if err == nil && !bytes.HasPrefix(old, []byte(header)) {
		return ErrNotWritten
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	scoped, err := scopedTypes(c.Types)
	if err != nil {
		return err
	}
	content, err := tsconfig(c.Framework, scoped, c.CompilerOptions)
	if err != nil {
		return err
	}
	_, err = files.Replace(name, content)
	return err
}

// link makes name a symbolic link to target, replacing what name was.
func link(name, target string) error {
	if old, err := os.Readlink(name); err == nil && old == target {
		return nil
	}
	if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Symlink(target, name)
}

// scopedTypes lists the scoped packages that typesDir holds types for:
// DefinitelyTyped names the types of "@scope/name" "@types/scope__name",
// which a single path pattern cannot express.
func scopedTypes(typesDir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(typesDir, "@types"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var scoped []string
	for _, entry := range entries {
		if scope, name, ok := strings.Cut(entry.Name(), "__"); ok {
			scoped = append(scoped, "@"+scope+"/"+name)
		}
	}
	return scoped, nil
}

// tsconfig is the content of tsconfig.json for framework, with the app's own
// options over udone's. A bare import is looked up among the packages, and
// then among the types, where TypeScript finds what a package of JavaScript
// only lacks.
func tsconfig(framework string, scoped []string, own map[string]json.RawMessage) ([]byte, error) {
	paths := map[string][]string{"*": {"./" + Dir + "/packages/*", "./" + Dir + "/types/@types/*"}}
	for _, name := range scoped {
		mangled := strings.Replace(strings.TrimPrefix(name, "@"), "/", "__", 1)
		paths[name] = []string{"./" + Dir + "/packages/" + name, "./" + Dir + "/types/@types/" + mangled}
	}
	options := map[string]any{
		"target":                     "esnext",
		"module":                     "esnext",
		"moduleResolution":           "bundler",
		"lib":                        []string{"esnext", "dom"},
		"types":                      []string{}, // no node_modules/@types to take in
		"strict":                     true,
		"allowImportingTsExtensions": true, // udone serves "./Counter.tsx" as written
		"isolatedModules":            true, // files are compiled one at a time
		"noEmit":                     true,
		"skipLibCheck":               true,
	}
	switch framework {
	case "solid-js":
		options["jsx"] = "preserve"
		options["jsxImportSource"] = framework
	case "react", "preact":
		options["jsx"] = "react-jsx"
		options["jsxImportSource"] = framework
	}
	for key, value := range own {
		if key != "paths" {
			options[key] = value
			continue
		}
		var added map[string][]string
		if err := json.Unmarshal(value, &added); err != nil {
			return nil, fmt.Errorf("package.json: udone.compilerOptions.paths: %w", err)
		}
		maps.Copy(paths, added)
	}
	options["paths"] = paths
	content, err := json.MarshalIndent(map[string]any{
		"compilerOptions": options,
		"include":         []string{"src"},
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(header), append(content, '\n')...), nil
}
