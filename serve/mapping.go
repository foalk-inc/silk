package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/evanw/esbuild/pkg/api"
)

// mapping keeps js.importmap.json covering what the app imports while dev runs.
// It never changes js.lock: only locked versions can appear in it.
type mapping struct {
	h        *helper
	appDir   string
	cacheDir string // empty: no cache
	pkgDir   string // empty: no cache
	lockID   string
	packages []pkg
	declared manifest

	mu   sync.Mutex
	made record
}

func (m *mapping) path() string { return filepath.Join(m.appDir, "js.importmap.json") }

// load reads the record. A missing or outdated one is left empty, so that the
// next refresh makes it again.
func (m *mapping) load() error {
	content, err := os.ReadFile(m.path())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	var made record
	if err := json.Unmarshal(content, &made); err != nil {
		return fmt.Errorf("js.importmap.json: %w", err)
	}
	if made.Lock == m.lockID {
		m.made = made
	}
	return nil
}

func (m *mapping) browserMap(prefix string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.made.browserMap(prefix)
}

// refresh remakes the record when the app imports something it does not cover,
// and reports whether it did. Without a cache the packages are unpacked into a
// temporary directory that is removed again.
func (m *mapping) refresh() (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	wanted, err := appImports(m.h, m.appDir, []string{filepath.Join(m.appDir, "src", "main.tsx")})
	if err != nil {
		return false, err
	}
	var missing []string
	for specifier := range wanted {
		if _, ok := m.made.Imports[specifier]; !ok {
			if name := packageName(specifier); !m.declared.declares(name) {
				return false, fmt.Errorf("%q: %s is not in package.json; run tidy and restart dev", specifier, name)
			}
			missing = append(missing, specifier)
		}
	}
	if len(missing) == 0 {
		return false, nil
	}

	start := time.Now()
	cacheDir, pkgDir := m.cacheDir, m.pkgDir
	if cacheDir == "" {
		temp, err := os.MkdirTemp("", "silk-*")
		if err != nil {
			return false, err
		}
		defer os.RemoveAll(temp)
		cacheDir, pkgDir = temp, filepath.Join(temp, "tree")
	}
	if err := fetch(cacheDir, pkgDir, m.packages); err != nil {
		return false, err
	}
	made, err := importMap(m.h, m.appDir, pkgDir, m.packages)
	if err != nil {
		return false, err
	}
	made.Lock = m.lockID
	if err := writeRecord(m.path(), made); err != nil {
		return false, err
	}
	m.made = *made
	log.Printf("import map updated for %s in %v", strings.Join(missing, ", "), time.Since(start).Round(time.Millisecond))
	return true, nil
}

func writeRecord(name string, made *record) error {
	content, err := json.MarshalIndent(made, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(name, append(content, '\n'))
}

// appImports lists the package specifiers the app's own modules import,
// starting from entries. It needs no package files.
func appImports(h *helper, appDir string, entries []string) (map[string]bool, error) {
	var mu sync.Mutex
	found := map[string]bool{}
	result := api.Build(api.BuildOptions{
		EntryPoints:   entries,
		AbsWorkingDir: appDir,
		Bundle:        true, Write: false, Outdir: "unused",
		EntryNames: "[dir]/[name]-[hash]", // a.ts and a.tsx must not collide
		Platform:   api.PlatformBrowser, Format: api.FormatESModule,
		LogLevel: api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "imports", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `^[^./]`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				switch args.Kind {
				case api.ResolveEntryPoint:
					return api.OnResolveResult{}, nil
				case api.ResolveCSSImportRule, api.ResolveCSSURLToken, api.ResolveCSSComposesFrom:
					// In CSS "a.png" is relative, and import maps do not apply.
					return api.OnResolveResult{Path: args.Path, External: true}, nil
				}
				if strings.Contains(args.Path, "://") {
					return api.OnResolveResult{}, nil
				}
				mu.Lock()
				defer mu.Unlock()
				found[args.Path] = true
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `\.tsx$`}, solidLoader(h))
		}}},
	})
	if len(result.Errors) > 0 {
		return nil, errors.New(result.Errors[0].Text)
	}
	return found, nil
}

// solidLoader lets esbuild read TSX as the Solid compiler emits it.
func solidLoader(h *helper) func(api.OnLoadArgs) (api.OnLoadResult, error) {
	return func(args api.OnLoadArgs) (api.OnLoadResult, error) {
		source, err := os.ReadFile(args.Path)
		if err != nil {
			return api.OnLoadResult{}, err
		}
		code, err := h.compile(filepath.Base(args.Path), source)
		return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS, ResolveDir: filepath.Dir(args.Path)}, err
	}
}

// packageName is "name" or "@scope/name" of a specifier.
func packageName(specifier string) string {
	parts := strings.SplitN(specifier, "/", 3)
	if strings.HasPrefix(specifier, "@") && len(parts) > 1 {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}
