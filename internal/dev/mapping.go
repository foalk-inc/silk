package dev

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/foalk-inc/udone/internal/cjs"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
)

// mapping keeps js.importmap.json covering what the app imports while dev runs.
// It never changes js.lock: only locked versions can appear in it.
type mapping struct {
	c          compiler
	production compiler // only for making the record
	fetcher    fetcher
	appDir     string
	cacheDir   string // empty: no cache
	pkgDir     string // empty: no cache
	lockID     string
	packages   []npm.Package
	declared   npm.Manifest
	esmRoot    string // holds the CommonJS packages converted to ES modules
	log        *slog.Logger

	mu   sync.Mutex
	made importmap.Record
}

func (m *mapping) path() string { return filepath.Join(m.appDir, "js.importmap.json") }

// load reads the record. A missing or outdated one, or one made before the
// production map existed, is left empty, so that the next refresh makes it
// again.
func (m *mapping) load() error {
	made, err := importmap.Read(m.path())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if made.Lock == m.lockID && made.Production.Imports != nil {
		m.made = made
	}
	return nil
}

// size counts the specifiers and the hashed files of the record.
func (m *mapping) size() (imports, hashed int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.made.Imports), len(m.made.Integrity)
}

func (m *mapping) browserMap(prefix, converted string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.BrowserMap(prefix, converted)
}

// converted is the directory of the ES modules made from the CommonJS
// packages of the record: one per lock and set of specifiers.
func (m *mapping) converted() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.convertedLocked()
}

func (m *mapping) convertedLocked() string {
	sum := sha256.Sum256([]byte(strings.Join(m.made.CommonJS, "\n")))
	return filepath.Join(m.esmRoot, m.lockID+"-"+hex.EncodeToString(sum[:8]))
}

// refresh remakes the record when the app imports something it does not cover,
// and reports whether it did. Without a cache the packages are unpacked into a
// temporary directory that is removed again. The CommonJS packages the record
// lists are converted whenever their modules are missing.
func (m *mapping) refresh(ctx context.Context) (updated bool, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, err := importmap.Entry(m.appDir)
	if err != nil {
		return false, err
	}
	wanted, err := importmap.AppImports(ctx, m.c, m.appDir, []string{entry})
	if err != nil {
		return false, err
	}
	var missing []string
	for specifier := range wanted {
		if _, ok := m.made.Imports[specifier]; !ok {
			if name := importmap.PackageName(specifier); !m.declared.Declares(name) {
				return false, fmt.Errorf("%q: %s is not in package.json; run tidy and restart dev", specifier, name)
			}
			missing = append(missing, specifier)
		}
	}
	if len(missing) == 0 {
		if !m.convertible() {
			return false, nil
		}
		return false, m.withPackages(ctx, m.convert)
	}

	start := time.Now()
	err = m.withPackages(ctx, func(pkgDir string) error {
		made, err := importmap.Make(ctx, m.c, m.production, m.appDir, pkgDir, m.packages)
		if err != nil {
			return err
		}
		made.Lock = m.lockID
		if _, err := importmap.Write(m.path(), made); err != nil {
			return err
		}
		m.made = *made
		if !m.convertible() {
			return nil
		}
		return m.convert(pkgDir)
	})
	if err != nil {
		return false, err
	}
	m.log.Info("import map updated", "for", strings.Join(missing, ", "), "took", time.Since(start).Round(time.Millisecond))
	return true, nil
}

// withPackages calls f with a directory holding the locked packages. Without a
// cache they are unpacked into a temporary directory that is removed again.
func (m *mapping) withPackages(ctx context.Context, f func(pkgDir string) error) (err error) {
	cacheDir, pkgDir := m.cacheDir, m.pkgDir
	if cacheDir == "" {
		temp, err := os.MkdirTemp("", "udone-*")
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
		cacheDir, pkgDir = temp, filepath.Join(temp, "tree")
	}
	if err := m.fetcher.Fetch(ctx, cacheDir, pkgDir, m.packages); err != nil {
		return err
	}
	return f(pkgDir)
}

// convertible reports whether the record lists CommonJS packages whose
// modules have not been made yet.
func (m *mapping) convertible() bool {
	if len(m.made.CommonJS) == 0 {
		return false
	}
	_, err := os.Stat(m.convertedLocked())
	return err != nil
}

// convert makes the modules of the record's CommonJS packages, found in
// pkgDir. They appear in their directory all at once.
func (m *mapping) convert(pkgDir string) error {
	start := time.Now()
	dir := m.convertedLocked()
	temp := dir + ".tmp"
	if err := os.RemoveAll(temp); err != nil {
		return err
	}
	if err := cjs.Convert(pkgDir, temp, m.made.CommonJS, false); err != nil {
		return err
	}
	if err := os.Rename(temp, dir); err != nil {
		return err
	}
	m.log.Info("converted CommonJS", "packages", strings.Join(m.made.CommonJS, ", "), "took", time.Since(start).Round(time.Millisecond))
	return nil
}
