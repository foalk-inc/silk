// Command sync refreshes udone's copy of TypeScript's compiler from
// typescript-go. It copies the packages of the module version in ../VERSION
// below internal/, without tests, rewrites their imports to this directory,
// and keeps only those that udone's packages need on every system udone is
// released for.
//
//	go run ./internal/tsgo/sync            refresh at ../VERSION
//	go run ./internal/tsgo/sync -version V refresh at V, and record it
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	module   = "github.com/microsoft/typescript-go"
	here     = "github.com/foalk-inc/udone/internal/tsgo"
	dir      = "internal/tsgo" // from the root of udone's module
	versionF = dir + "/VERSION"
)

// users are udone's packages that use the copy: what they need is kept.
var users = []string{"github.com/foalk-inc/udone/cmd/udonels"}

// systems are those udone is released for, whose build tags may need
// different packages.
var systems = []string{"linux", "darwin", "windows"}

// ours are the files in dir that are udone's, which a refresh keeps.
var ours = []string{"README.md", "VERSION", "patches", "sync"}

// skipped are directories of typescript-go's internal/ that only its tests
// use.
var skipped = []string{"testdata", "testutil", "testrunner", "fourslash"}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sync:", err)
		os.Exit(1)
	}
}

func run() error {
	version := flag.String("version", "", "module version of "+module+" to copy (default: the one in VERSION)")
	flag.Parse()
	if *version == "" {
		recorded, err := os.ReadFile(versionF)
		if err != nil {
			return fmt.Errorf("run from the root of udone's module: %w", err)
		}
		*version = strings.TrimSpace(string(recorded))
	}
	src, err := download(*version)
	if err != nil {
		return err
	}
	if err := clear(); err != nil {
		return err
	}
	if err := copyTree(filepath.Join(src, "internal")); err != nil {
		return err
	}
	for _, name := range []string{"LICENSE", "NOTICE.txt"} {
		if err := copyFile(filepath.Join(src, name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	if err := patch(); err != nil {
		return err
	}
	if err := prune(); err != nil {
		return err
	}
	return os.WriteFile(versionF, []byte(*version+"\n"), 0o644)
}

// download fetches the module at version into Go's module cache and returns
// its directory there.
func download(version string) (string, error) {
	out, err := exec.Command("go", "mod", "download", "-json", module+"@"+version).Output()
	if err != nil {
		return "", fmt.Errorf("go mod download %s@%s: %w", module, version, err)
	}
	var m struct{ Dir, Error string }
	if err := json.Unmarshal(out, &m); err != nil {
		return "", err
	}
	if m.Error != "" {
		return "", errors.New(m.Error)
	}
	return m.Dir, nil
}

// patch applies udone's changes to the copy, dir/patches/*.patch in order, as
// git diff writes them from the root of udone's module. A patch that no
// longer applies stops the refresh: the copy is not left half changed.
func patch() error {
	patches, err := filepath.Glob(filepath.Join(dir, "patches", "*.patch"))
	if err != nil {
		return err
	}
	slices.Sort(patches)
	for _, p := range patches {
		out, err := exec.Command("git", "apply", "--whitespace=nowarn", p).CombinedOutput()
		if err != nil {
			return fmt.Errorf("git apply %s: %w\n%s", p, err, out)
		}
	}
	return nil
}

// clear removes the copy, leaving udone's own files.
func clear() error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if slices.Contains(ours, e.Name()) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// copyTree copies the packages below src into dir, without tests.
func copyTree(src string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Go ignores a directory named with a leading underscore.
			if slices.Contains(skipped, d.Name()) || strings.HasPrefix(d.Name(), "_") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, rel)
		if !strings.HasSuffix(path, ".go") {
			return copyFile(path, dst)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content = bytes.ReplaceAll(content, []byte(`"`+module+`/internal/`), []byte(`"`+here+`/`))
		// The new import paths sort differently.
		if content, err = format.Source(content); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		return writeFile(dst, content)
	})
}

// prune removes the packages that no user needs on any system, and then the
// directories left empty. A directory without Go files, such as embedded
// data, stays with its package.
func prune() error {
	needed, err := neededPackages()
	if err != nil {
		return err
	}
	var unneeded []string
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "sync" {
			return filepath.SkipDir
		}
		goFiles, err := filepath.Glob(filepath.Join(path, "*.go"))
		if err != nil {
			return err
		}
		if rel != "." && len(goFiles) > 0 && !needed[rel] {
			unneeded = append(unneeded, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, path := range unneeded {
		files, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, f := range files {
			if !f.IsDir() {
				if err := os.Remove(filepath.Join(path, f.Name())); err != nil {
					return err
				}
			}
		}
	}
	return removeEmpty(dir)
}

// neededPackages are the packages of the copy, relative to dir, that the
// users import on any of the systems.
func neededPackages() (map[string]bool, error) {
	needed := map[string]bool{}
	for _, goos := range systems {
		cmd := exec.Command("go", append([]string{"list", "-deps"}, users...)...)
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("go list for %s: %w", goos, err)
		}
		for _, pkg := range strings.Fields(string(out)) {
			if rel, ok := strings.CutPrefix(pkg, here+"/"); ok {
				needed[rel] = true
			}
		}
	}
	if len(needed) == 0 {
		return nil, errors.New("go list reports none of the copy as needed; nothing pruned")
	}
	return needed, nil
}

// removeEmpty removes the directories below root that hold no files.
func removeEmpty(root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(root, e.Name())
		if err := removeEmpty(path); err != nil {
			return err
		}
		left, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		if len(left) == 0 {
			if err := os.Remove(path); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	content, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFile(dst, content)
}

// writeFile writes content to dst. Go's module cache keeps the sources
// read-only, so modes are not copied.
func writeFile(dst string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, content, 0o644)
}
