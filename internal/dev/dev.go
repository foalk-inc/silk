// Package dev is the development server: every module unbundled, packages
// through an import map, and HMR over a WebSocket.
package dev

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
	"golang.org/x/sync/errgroup"
)

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
}

type fetcher interface {
	Fetch(ctx context.Context, cacheDir, pkgDir string, packages []npm.Package) error
}

// Options describe the app that Serve serves.
type Options struct {
	Compiler compiler // for development
	// Production compiles for production, only to find what a production
	// build imports for js.importmap.json.
	Production compiler
	Fetcher    fetcher
	AppDir     string
	CacheDir   string // empty: no cache, packages load from CDN
	PkgDir     string // the unpacked packages of the lock; empty without a cache
	LockID     string
	Packages   []npm.Package // as locked
	Declared   npm.Manifest
	CDN        string
	Log        *slog.Logger
}

type server struct {
	c       compiler
	app     fs.FS
	imports *mapping
	clients *hub
	log     *slog.Logger
}

// Serve serves the app on ln until ctx is done.
func Serve(ctx context.Context, ln net.Listener, o Options) (err error) {
	// CommonJS packages converted to ES modules are kept with the cache, or
	// for as long as the server runs.
	esmRoot := filepath.Join(o.CacheDir, "esm")
	if o.CacheDir == "" {
		if esmRoot, err = os.MkdirTemp("", "udone-esm-*"); err != nil {
			return err
		}
		defer func() { err = errors.Join(err, os.RemoveAll(esmRoot)) }()
	} else if err := os.MkdirAll(esmRoot, 0o755); err != nil {
		return err
	}
	imports := &mapping{
		c: o.Compiler, production: o.Production, fetcher: o.Fetcher, appDir: o.AppDir, cacheDir: o.CacheDir, pkgDir: o.PkgDir,
		lockID: o.LockID, packages: o.Packages, declared: o.Declared, esmRoot: esmRoot, log: o.Log,
	}
	if err := imports.load(); err != nil {
		return err
	}
	if _, err := imports.refresh(ctx); err != nil {
		return err
	}
	prefix, local := o.CDN, false
	if o.PkgDir != "" {
		if _, err := os.Stat(o.PkgDir); err == nil {
			prefix, local = "/@udone/npm/", true
		}
	}
	specifiers, hashed := imports.size()
	o.Log.Info("import map", "imports", specifiers, "hashed", hashed, "from", prefix)

	appRoot, err := os.OpenRoot(o.AppDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, appRoot.Close()) }()
	s := &server{
		c: o.Compiler, app: appRoot.FS(), imports: imports,
		clients: &hub{log: o.Log, conns: map[*websocket.Conn]bool{}}, log: o.Log,
	}
	mux := http.NewServeMux()
	mux.Handle("GET /@udone/ws", s.clients)
	mux.HandleFunc("GET /@udone/client", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(clientJS) // not actionable: the page has gone
	})
	if local {
		pkgRoot, err := os.OpenRoot(o.PkgDir)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, pkgRoot.Close()) }()
		mux.Handle("GET /@udone/npm/", http.StripPrefix("/@udone/npm/", javascript(npm.Files(pkgRoot.FS(), o.Packages))))
	}
	mux.Handle("GET /@udone/esm/", http.StripPrefix("/@udone/esm/", javascript(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, os.DirFS(imports.converted()), r.URL.Path)
	}))))
	mux.HandleFunc("GET /{$}", s.page(prefix))
	mux.HandleFunc("GET /src/", s.source)

	o.Log.Info("ready", "url", "http://"+ln.Addr().String()+"/")
	g, ctx := errgroup.WithContext(ctx)
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			o.Log.Debug("request", "method", r.Method, "path", r.URL.Path)
			mux.ServeHTTP(w, r)
		}),
		BaseContext:       func(net.Listener) context.Context { return ctx }, // ends HMR connections too
		ReadHeaderTimeout: 10 * time.Second,
	}
	g.Go(func() error {
		s.watch(ctx)
		return nil
	})
	g.Go(func() error {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	})
	g.Go(func() error {
		if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	return g.Wait()
}

// page is index.html with the import map and the HMR client.
func (s *server) page(prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		page, err := fs.ReadFile(s.app, "index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		mapJSON, err := s.imports.browserMap(prefix, "/@udone/esm/")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		tag := `<script type="importmap">` + string(mapJSON) + `</script>` +
			`<script type="module" src="/@udone/client"></script>`
		_, _ = io.WriteString(w, strings.Replace(string(page), "<!-- importmap -->", tag, 1)) // not actionable: the page has gone
	}
}

// source serves files below src, compiling TSX, TS and JSX.
func (s *server) source(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if path.Ext(name) == "" {
		var err error
		if name, err = importmap.Extensionless(s.app, name); errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		} else if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	if !importmap.Compiled(path.Ext(name)) {
		http.ServeFileFS(w, r, s.app, name)
		return
	}
	source, err := fs.ReadFile(s.app, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	code, err := s.c.Compile(r.Context(), path.Base(name), source)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = io.WriteString(w, withHotContext("/"+name, code)) // not actionable: the page has gone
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
