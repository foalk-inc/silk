// Command serve is a spike dev server: resolve and fetch npm packages without
// Node or node_modules, then serve every module unbundled with an import map.
//
//	serve [flags] dev       use js.lock exactly; never write it
//	serve [flags] install   lock what is missing, keep locked versions
//	serve [flags] update    resolve everything again
//
// Spike limits: one version per package name, polling file watcher, default
// registry only; a newly added bare import needs a restart.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/evanw/esbuild/pkg/api"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// ---- the Rust helper, as WASM ----

type helper struct {
	runtime wazero.Runtime
	module  wazero.CompiledModule

	mu     sync.Mutex // guards the long-lived compile instance
	stdin  io.Writer
	stdout *bufio.Reader
}

func newHelper(ctx context.Context, wasmPath, cacheDir string) (*helper, error) {
	binary, err := os.ReadFile(wasmPath)
	if err != nil {
		return nil, err
	}
	cache, err := wazero.NewCompilationCacheWithDir(cacheDir)
	if err != nil {
		return nil, err
	}
	runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCompilationCache(cache))
	wasi_snapshot_preview1.MustInstantiate(ctx, runtime)
	start := time.Now()
	module, err := runtime.CompileModule(ctx, binary)
	if err != nil {
		return nil, err
	}
	log.Printf("wasm loaded in %v", time.Since(start).Round(time.Millisecond))

	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	go func() {
		_, err := runtime.InstantiateModule(ctx, module, wazero.NewModuleConfig().WithName("").
			WithArgs("silk-solid", "serve").WithStdin(stdinR).WithStdout(stdoutW).WithStderr(os.Stderr))
		stdoutW.CloseWithError(fmt.Errorf("compiler exited: %v", err))
		stdinR.CloseWithError(fmt.Errorf("compiler exited: %v", err))
	}()
	return &helper{runtime: runtime, module: module, stdin: stdinW, stdout: bufio.NewReader(stdoutR)}, nil
}

func (h *helper) resolve(ctx context.Context, request []byte) ([]byte, error) {
	var out, errOut bytes.Buffer
	_, err := h.runtime.InstantiateModule(ctx, h.module, wazero.NewModuleConfig().WithName("").
		WithArgs("silk-solid", "resolve").WithStdin(bytes.NewReader(request)).
		WithStdout(&out).WithStderr(&errOut))
	if err != nil {
		return nil, fmt.Errorf("resolve: %w: %s", err, errOut.String())
	}
	return out.Bytes(), nil
}

// compile turns Solid TSX into browser JavaScript.
func (h *helper) compile(name string, source []byte) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, err := fmt.Fprintf(h.stdin, "%s\t%d\n%s", name, len(source), source); err != nil {
		return "", err
	}
	header, err := h.stdout.ReadString('\n')
	if err != nil {
		return "", err
	}
	status, size, _ := strings.Cut(strings.TrimSuffix(header, "\n"), "\t")
	n, err := strconv.Atoi(size)
	if err != nil {
		return "", err
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(h.stdout, body); err != nil {
		return "", err
	}
	if status != "ok" {
		return "", errors.New(string(body))
	}
	result := api.Transform(string(body), api.TransformOptions{
		Loader: api.LoaderTS, Format: api.FormatDefault, Sourcefile: name,
	})
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	return string(result.Code), nil
}

// ---- packages ----

type pkg struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Dist    struct {
		Tarball   string `json:"tarball"`
		Integrity string `json:"integrity"`
	} `json:"dist"`
}

var client = &http.Client{Timeout: 2 * time.Minute}

func get(url, accept string) ([]byte, error) {
	var last error
	for attempt := range 5 {
		time.Sleep(time.Duration(attempt) * time.Second)
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", accept)
		res, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err == nil && res.StatusCode == http.StatusOK {
			return body, nil
		}
		last = fmt.Errorf("GET %s: %s %v", url, res.Status, err)
	}
	return nil, last
}

// resolveAll returns the packages to install and the js.lock content for them.
// The registry is only contacted when lock does not already satisfy reqs.
func resolveAll(ctx context.Context, h *helper, reqs []string, lock []byte, frozen bool, minAge time.Duration) ([]pkg, []byte, error) {
	input := map[string]any{"reqs": reqs, "frozen": frozen}
	if lock != nil {
		input["lock"] = string(lock)
	}
	accept := "application/vnd.npm.install-v1+json"
	if minAge > 0 {
		input["publishedBefore"] = time.Now().Add(-minAge).UTC().Format(time.RFC3339)
		accept = "application/json" // only the full document has publish times
	}
	packuments := map[string]json.RawMessage{}
	for round := 1; ; round++ {
		input["packuments"] = packuments
		request, err := json.Marshal(input)
		if err != nil {
			return nil, nil, err
		}
		response, err := h.resolve(ctx, request)
		if err != nil {
			return nil, nil, err
		}
		var result struct {
			Missing  []string `json:"missing"`
			Packages []pkg    `json:"packages"`
			Lock     string   `json:"lock"`
		}
		if err := json.Unmarshal(response, &result); err != nil {
			return nil, nil, err
		}
		if len(result.Missing) == 0 {
			log.Printf("resolved %d packages in %d rounds (%d registry documents)", len(result.Packages), round, len(packuments))
			return result.Packages, []byte(result.Lock), nil
		}
		for _, name := range result.Missing {
			if _, ok := packuments[name]; ok {
				return nil, nil, fmt.Errorf("resolver asked for %s twice", name)
			}
			body, err := get("https://registry.npmjs.org/"+strings.Replace(name, "/", "%2f", 1), accept)
			if err != nil {
				return nil, nil, err
			}
			packuments[name] = body
		}
	}
}

// tarball returns p's verified archive, from the cache when possible.
func tarball(cacheDir string, p pkg) ([]byte, error) {
	encoded, ok := strings.CutPrefix(p.Dist.Integrity, "sha512-")
	want, err := base64.StdEncoding.DecodeString(encoded)
	if !ok || err != nil || len(want) != sha512.Size {
		return nil, fmt.Errorf("%s: unsupported integrity %q", p.ID, p.Dist.Integrity)
	}
	file := filepath.Join(cacheDir, hex.EncodeToString(want)+".tgz")
	if body, err := os.ReadFile(file); err == nil && sha512.Sum512(body) == [sha512.Size]byte(want) {
		return body, nil
	}
	body, err := get(p.Dist.Tarball, "application/octet-stream")
	if err != nil {
		return nil, err
	}
	if sum := sha512.Sum512(body); sum != [sha512.Size]byte(want) {
		return nil, fmt.Errorf("%s: integrity mismatch: got sha512-%s, want %q",
			p.ID, base64.StdEncoding.EncodeToString(sum[:]), p.Dist.Integrity)
	}
	return body, os.WriteFile(file, body, 0o644)
}

// unpack writes p's files into dir/<name>.
func unpack(dir string, p pkg, body []byte) error {
	if !filepath.IsLocal(p.Name) {
		return fmt.Errorf("unsafe package name %q", p.Name)
	}
	target := filepath.Join(dir, filepath.FromSlash(p.Name))
	zr, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg {
			continue // links and directories are never materialised from the archive
		}
		_, name, _ := strings.Cut(header.Name, "/") // drop the "package/" prefix
		if !filepath.IsLocal(name) {
			return fmt.Errorf("%s: unsafe path %q", p.ID, header.Name)
		}
		file := filepath.Join(target, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// ---- import map ----

// importMap lets esbuild do the `exports` resolution: it walks the app once,
// writes nothing, and reports which file each bare specifier resolved to.
func importMap(h *helper, appDir, pkgDir string) (map[string]string, error) {
	result := api.Build(api.BuildOptions{
		EntryPoints:   []string{filepath.Join(appDir, "src", "main.tsx")},
		AbsWorkingDir: pkgDir,
		NodePaths:     []string{pkgDir},
		Bundle:        true, Write: false, Metafile: true, Outdir: "unused",
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		Conditions: []string{"development"},
		Plugins: []api.Plugin{{Name: "solid", Setup: func(b api.PluginBuild) {
			b.OnLoad(api.OnLoadOptions{Filter: `\.tsx$`}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				source, err := os.ReadFile(args.Path)
				if err != nil {
					return api.OnLoadResult{}, err
				}
				code, err := h.compile(filepath.Base(args.Path), source)
				return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS, ResolveDir: filepath.Dir(args.Path)}, err
			})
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
			} `json:"imports"`
		} `json:"inputs"`
	}
	if err := json.Unmarshal([]byte(result.Metafile), &meta); err != nil {
		return nil, err
	}
	imports := map[string]string{}
	for file, input := range meta.Inputs {
		for _, imp := range input.Imports {
			if imp.Original == "" {
				continue
			}
			if strings.HasPrefix(imp.Original, ".") {
				// A browser needs the exact file name inside packages.
				if !strings.HasPrefix(file, "..") && path.Join(path.Dir(file), imp.Original) != imp.Path {
					return nil, fmt.Errorf("%s imports %q, which a browser cannot load as written", file, imp.Original)
				}
				continue
			}
			url := "/@pkg/" + imp.Path
			if old, ok := imports[imp.Original]; ok && old != url {
				return nil, fmt.Errorf("%q resolves to both %s and %s", imp.Original, old, url)
			}
			imports[imp.Original] = url
		}
	}
	return imports, nil
}

// ---- server ----

// quote renders s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // a string always marshals
	return string(b)
}

func main() {
	wasm := flag.String("wasm", "", "path to silk-solid.wasm")
	app := flag.String("app", "testdata/app", "application directory")
	cache := flag.String("cache", "", "cache directory (global, outside the app)")
	addr := flag.String("addr", "127.0.0.1:5199", "listen address")
	minAge := flag.Duration("min-age", 24*time.Hour, "ignore versions published more recently than this (0 disables)")
	flag.Parse()
	if *wasm == "" || *cache == "" {
		log.Fatal("-wasm and -cache are required")
	}
	command := flag.Arg(0)
	if command != "dev" && command != "install" && command != "update" {
		log.Fatal("usage: serve [flags] dev|install|update")
	}
	if err := run(context.Background(), command, *wasm, *app, *cache, *addr, *minAge); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, command, wasm, app, cache, addr string, minAge time.Duration) error {
	start := time.Now()
	appDir, err := filepath.Abs(app)
	if err != nil {
		return err
	}
	cacheDir, err := filepath.Abs(cache)
	if err != nil {
		return err
	}
	tarballDir := filepath.Join(cacheDir, "tarballs")
	if err := os.MkdirAll(tarballDir, 0o755); err != nil {
		return err
	}
	h, err := newHelper(ctx, wasm, filepath.Join(cacheDir, "wazero"))
	if err != nil {
		return err
	}

	manifest, err := os.ReadFile(filepath.Join(appDir, "package.json"))
	if err != nil {
		return err
	}
	var declared struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(manifest, &declared); err != nil {
		return err
	}
	var reqs []string
	for _, deps := range []map[string]string{declared.Dependencies, declared.DevDependencies} {
		for name, version := range deps {
			reqs = append(reqs, name+"@"+version)
		}
	}
	slices.Sort(reqs)

	lockPath := filepath.Join(appDir, "js.lock")
	oldLock, err := os.ReadFile(lockPath)
	if errors.Is(err, fs.ErrNotExist) {
		oldLock = nil
	} else if err != nil {
		return err
	}
	locked := oldLock
	if command == "update" {
		locked = nil
	}
	packages, newLock, err := resolveAll(ctx, h, reqs, locked, command == "dev", minAge)
	if err != nil {
		return err
	}

	// One tree per lock content, so that a version change never collides.
	treeID := sha256.Sum256(newLock)
	pkgDir := filepath.Join(cacheDir, "trees", hex.EncodeToString(treeID[:8]))
	_, statErr := os.Stat(pkgDir)
	seen := map[string]string{}
	if statErr != nil {
		if err := os.MkdirAll(pkgDir+".tmp", 0o755); err != nil {
			return err
		}
	}
	for _, p := range packages {
		if other, ok := seen[p.Name]; ok {
			return fmt.Errorf("spike supports one version per name: %s and %s", other, p.ID)
		}
		seen[p.Name] = p.ID
		if statErr != nil {
			body, err := tarball(tarballDir, p)
			if err != nil {
				return err
			}
			if err := unpack(pkgDir+".tmp", p, body); err != nil {
				return err
			}
		}
		log.Printf("  %s", p.ID)
	}
	if statErr != nil {
		if err := os.Rename(pkgDir+".tmp", pkgDir); err != nil {
			return err
		}
	}

	if command != "dev" {
		// Written only after every package passed its integrity check.
		if bytes.Equal(oldLock, newLock) {
			log.Print("js.lock unchanged")
			return nil
		}
		if err := os.WriteFile(lockPath+".tmp", newLock, 0o644); err != nil {
			return err
		}
		if err := os.Rename(lockPath+".tmp", lockPath); err != nil {
			return err
		}
		log.Print("wrote js.lock")
		return nil
	}

	imports, err := importMap(h, appDir, pkgDir)
	if err != nil {
		return err
	}
	mapJSON, err := json.MarshalIndent(map[string]any{"imports": imports}, "", "  ")
	if err != nil {
		return err
	}
	log.Printf("import map:\n%s", mapJSON)

	appRoot, err := os.OpenRoot(appDir)
	if err != nil {
		return err
	}
	pkgRoot, err := os.OpenRoot(pkgDir)
	if err != nil {
		return err
	}

	clients := &hub{conns: map[*websocket.Conn]bool{}}
	go watch(appRoot.FS(), h, clients)

	mux := http.NewServeMux()
	mux.Handle("GET /@silk/ws", clients)
	mux.HandleFunc("GET /@silk/client", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(clientJS)
	})
	mux.Handle("GET /@pkg/", http.StripPrefix("/@pkg/", javascript(http.FileServerFS(pkgRoot.FS()))))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		page, err := fs.ReadFile(appRoot.FS(), "index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tag := `<script type="importmap">` + string(mapJSON) + `</script>` +
			`<script type="module" src="/@silk/client"></script>`
		io.WriteString(w, strings.Replace(string(page), "<!-- importmap -->", tag, 1))
	})
	mux.HandleFunc("GET /src/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if path.Ext(name) == "" {
			name += ".tsx"
		}
		if path.Ext(name) != ".tsx" {
			http.ServeFileFS(w, r, appRoot.FS(), name)
			return
		}
		source, err := fs.ReadFile(appRoot.FS(), name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		code, err := h.compile(path.Base(name), source)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, withHotContext("/"+name, code))
	})

	log.Printf("ready in %v: http://%s/", time.Since(start).Round(time.Millisecond), addr)
	return http.ListenAndServe(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	}))
}

// javascript forces the module MIME type, which the OS registry may get wrong.
func javascript(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ext := path.Ext(r.URL.Path); ext == ".js" || ext == ".mjs" {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		}
		next.ServeHTTP(w, r)
	})
}
