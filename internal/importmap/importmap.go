// Package importmap makes and keeps js.importmap.json, the record of which
// package file each bare import of the app loads, and finds what the app
// imports.
package importmap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/cjs"
	"github.com/foalk-inc/udone/internal/files"
	"github.com/foalk-inc/udone/internal/npm"
)

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
}

// Record is js.importmap.json. Files are written as "name@version/path", which
// is the same below the local prefix and below the CDN.
type Record struct {
	Lock      string            `json:"lock"` // LockID of the js.lock it was made from
	Imports   map[string]string `json:"imports"`
	Integrity map[string]string `json:"integrity"`
	// CommonJS lists, sorted, the specifiers in Imports whose file is
	// CommonJS. A browser cannot load those files, so these specifiers load
	// the ES modules that cjs.Convert makes from them instead.
	CommonJS []string `json:"commonjs,omitempty"`
	// Process reports whether a package file the browser loads reads
	// process.env, which bundlers replace and browsers do not have.
	Process bool `json:"process,omitempty"`
}

// LockID names a js.lock content: the package tree in the cache and the
// record both refer to it.
func LockID(lock []byte) string {
	sum := sha256.Sum256(lock)
	return hex.EncodeToString(sum[:8])
}

// Read reads the record at name. A missing file gives an error matching
// fs.ErrNotExist.
func Read(name string) (Record, error) {
	var r Record
	content, err := os.ReadFile(name)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(content, &r); err != nil {
		return r, fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return r, nil
}

// Write writes r to name and reports whether the file changed.
func Write(name string, r *Record) (bool, error) {
	content, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return false, err
	}
	return files.Replace(name, append(content, '\n'))
}

// processShim gives packages written for bundlers the process.env.NODE_ENV
// a bundler would have put in its place, and nothing else of Node: NODE_ENV
// is the de facto flag for development checks, while Buffer, global and the
// rest belong to Node itself. A classic script runs before any module, so it
// is in place before the packages load. Both dev and build use development
// builds, hence one value.
const processShim = `<script>globalThis.process = { env: { NODE_ENV: "development" } };</script>`

// Head is what index.html gets in place of <!-- importmap -->: the import map
// with every package file below prefix and every converted CommonJS module
// below converted, and the process shim if a package needs it.
func (r *Record) Head(prefix, converted string) (string, error) {
	imports, integrity := map[string]string{}, map[string]string{}
	for specifier, file := range r.Imports {
		imports[specifier] = prefix + file
	}
	for _, specifier := range r.CommonJS {
		imports[specifier] = converted + cjs.File(specifier)
	}
	for file, hash := range r.Integrity {
		integrity[prefix+file] = hash
	}
	mapJSON, err := json.Marshal(map[string]any{"imports": imports, "integrity": integrity})
	if err != nil {
		return "", err
	}
	head := `<script type="importmap">` + string(mapJSON) + `</script>`
	if r.Process {
		head += processShim
	}
	return head, nil
}

// Make lets esbuild do the `exports` resolution: it walks the app from
// src/main.tsx once, writes nothing, and reports which files were reached.
// Every package file gets a hash, taken from the unpacked tree in pkgDir.
// The result's Lock is left for the caller to set.
//
// CommonJS files get no hash and their imports are not followed, since the
// browser never loads them: the specifiers that reach them are listed in
// CommonJS instead.
func Make(ctx context.Context, c compiler, appDir, pkgDir string, packages []npm.Package) (*Record, error) {
	result := api.Build(api.BuildOptions{
		EntryPoints:   []string{filepath.Join(appDir, "src", "main.tsx")},
		AbsWorkingDir: pkgDir,
		NodePaths:     []string{pkgDir},
		Bundle:        true, Write: false, Metafile: true, Outdir: "unused",
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		Conditions: []string{"development"},
		Plugins: []api.Plugin{{Name: "tsx", Setup: func(b api.PluginBuild) {
			b.OnLoad(api.OnLoadOptions{Filter: `\.tsx$`}, loader(ctx, c))
		}}},
	})
	if len(result.Errors) > 0 {
		return nil, errors.New(result.Errors[0].Text)
	}
	var meta struct {
		Inputs map[string]struct {
			Imports []struct {
				Path     string `json:"path"`
				Original string `json:"original"`
				External bool   `json:"external"`
			} `json:"imports"`
			Format string `json:"format"`
		} `json:"inputs"`
	}
	if err := json.Unmarshal([]byte(result.Metafile), &meta); err != nil {
		return nil, err
	}
	versioned := func(file string) (string, error) {
		for _, p := range packages {
			if rest, ok := strings.CutPrefix(file, p.Name+"/"); ok {
				return p.Name + "@" + p.Version + "/" + rest, nil
			}
		}
		return "", fmt.Errorf("%s is not part of a locked package", file)
	}
	made := &Record{Imports: map[string]string{}, Integrity: map[string]string{}}
	// Only package files count: esbuild may call an app module CommonJS too.
	isCommonJS := func(file string) bool {
		return filepath.IsLocal(file) && meta.Inputs[file].Format == "cjs"
	}
	commonJS := map[string]bool{}
	for file, input := range meta.Inputs {
		if isCommonJS(file) {
			continue
		}
		inPackage := filepath.IsLocal(file) // app files are outside pkgDir
		if inPackage {
			name, err := versioned(file)
			if err != nil {
				return nil, err
			}
			body, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(file)))
			if err != nil {
				return nil, err
			}
			sum := sha512.Sum384(body)
			made.Integrity[name] = "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
			made.Process = made.Process || bytes.Contains(body, []byte("process.env"))
		}
		for _, imp := range input.Imports {
			// esbuild leaves an import() that handles its own failure
			// unresolved. In a package that is an optional dependency, and
			// the browser fails the same way the package expects. The app's
			// own imports must all be covered, or the record never is.
			if imp.External {
				if inPackage {
					continue
				}
				name := file // relative to pkgDir, as esbuild writes it
				if rel, err := filepath.Rel(appDir, filepath.Join(pkgDir, filepath.FromSlash(file))); err == nil {
					name = filepath.ToSlash(rel)
				}
				return nil, fmt.Errorf("%s imports %q, which no locked package provides", name, imp.Path)
			}
			if imp.Original == "" {
				continue
			}
			if strings.HasPrefix(imp.Original, ".") {
				// A browser needs the exact file name inside packages.
				if inPackage && path.Join(path.Dir(file), imp.Original) != imp.Path {
					return nil, fmt.Errorf("%s imports %q, which a browser cannot load as written", file, imp.Original)
				}
				if isCommonJS(imp.Path) {
					return nil, fmt.Errorf("%s imports %q, which is CommonJS", file, imp.Original)
				}
				continue
			}
			if isCommonJS(imp.Path) {
				commonJS[imp.Original] = true
			}
			target, err := versioned(imp.Path)
			if err != nil {
				return nil, err
			}
			if old, ok := made.Imports[imp.Original]; ok && old != target {
				return nil, fmt.Errorf("%q resolves to both %s and %s", imp.Original, old, target)
			}
			made.Imports[imp.Original] = target
		}
	}
	for specifier := range commonJS {
		made.CommonJS = append(made.CommonJS, specifier)
	}
	slices.Sort(made.CommonJS)
	return made, nil
}

// AppImports lists the package specifiers the app's own modules import,
// starting from entries. It needs no package files.
func AppImports(ctx context.Context, c compiler, appDir string, entries []string) (map[string]bool, error) {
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
			b.OnLoad(api.OnLoadOptions{Filter: `\.tsx$`}, loader(ctx, c))
		}}},
	})
	if len(result.Errors) > 0 {
		return nil, errors.New(result.Errors[0].Text)
	}
	return found, nil
}

// loader lets esbuild read TSX as c compiles it.
func loader(ctx context.Context, c compiler) func(api.OnLoadArgs) (api.OnLoadResult, error) {
	return func(args api.OnLoadArgs) (api.OnLoadResult, error) {
		source, err := os.ReadFile(args.Path)
		if err != nil {
			return api.OnLoadResult{}, err
		}
		code, err := c.Compile(ctx, filepath.Base(args.Path), source)
		return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS, ResolveDir: filepath.Dir(args.Path)}, err
	}
}

// PackageName is "name" or "@scope/name" of a specifier.
func PackageName(specifier string) string {
	parts := strings.SplitN(specifier, "/", 3)
	if strings.HasPrefix(specifier, "@") && len(parts) > 1 {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}
