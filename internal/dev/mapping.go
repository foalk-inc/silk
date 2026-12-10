package dev

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/tailwind"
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
	tailwind   *tailwind.Pin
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
	if made.Lock == m.lockID && slices.Equal(made.Plugins, m.declared.Udone.Plugins) && made.Production.Imports != nil {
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

// head is what the page gets in place of <!-- importmap -->. It also warns in
// the browser console of what slows the page, since that is where one is
// looking when it is slow.
func (m *mapping) head(prefix, udone string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	head, err := m.made.Head(prefix, func(path string) string { return udone + path }, "development")
	if err != nil {
		return "", err
	}
	for _, slow := range m.made.Slow {
		message, err := json.Marshal("udone: slow import: " + slow.String()) // escapes <, so it stays inside the script
		if err != nil {
			return "", err
		}
		head += "<script>console.warn(" + string(message) + ")</script>"
	}
	return head, nil
}

func (m *mapping) loader(prefix string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.Loader(prefix, "development")
}

func (m *mapping) wrapper(specifier string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.Wrapper(specifier, importmap.LoaderPath)
}

func (m *mapping) barrel(specifier string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.BarrelModule(specifier)
}

// refresh remakes the record when the app imports something it does not cover,
// such as a name a barrel's wrapper does not export, and reports whether it did. Without a cache the packages are unpacked into a
// temporary directory that is removed again.
func (m *mapping) refresh(ctx context.Context) (updated bool, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entries, err := importmap.Entries(m.appDir)
	if err != nil {
		return false, err
	}
	app, err := importmap.WalkApp(ctx, m.c, m.appDir, entries)
	if err != nil {
		return false, err
	}
	var missing []string
	for specifier := range app.Imports {
		if _, ok := m.made.Imports[specifier]; !ok {
			if name := importmap.PackageName(specifier); !m.declared.Declares(name) && !importmap.Provided(m.declared.Udone.Plugins, specifier) {
				return false, fmt.Errorf("%q: %s is not in package.json; run tidy and restart dev", specifier, name)
			}
			missing = append(missing, specifier)
		}
	}
	missing = append(missing, m.made.Stale(app)...)
	missing = append(missing, m.made.Mended(app)...)
	if len(missing) == 0 {
		return false, nil
	}

	start := time.Now()
	cacheDir, pkgDir := m.cacheDir, m.pkgDir
	if cacheDir == "" {
		temp, err := os.MkdirTemp("", "udone-*")
		if err != nil {
			return false, err
		}
		defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
		cacheDir, pkgDir = temp, filepath.Join(temp, "tree")
	}
	if err := m.fetcher.Fetch(ctx, cacheDir, pkgDir, m.packages); err != nil {
		return false, err
	}
	made, err := importmap.Make(ctx, m.c, m.production, m.appDir, pkgDir, m.packages, m.declared.Udone.Plugins)
	if err != nil {
		return false, err
	}
	made.Lock, made.Tailwind = m.lockID, m.tailwind
	if _, err := importmap.Write(m.path(), made); err != nil {
		return false, err
	}
	m.made = *made
	m.log.Info("import map updated", "for", strings.Join(missing, ", "), "took", time.Since(start).Round(time.Millisecond))
	m.warn()
	return true, nil
}

// warn logs what in the record makes the page slow. The caller holds mu, or
// is the only user of m.
func (m *mapping) warn() {
	for _, slow := range m.made.Slow {
		m.log.Warn("slow import: " + slow.String())
	}
}
