// Command serve is udone's experimental dev server: resolve and fetch npm packages without
// Node or node_modules, then serve every module unbundled with an import map.
//
//	serve [flags] dev       use js.lock exactly; never write it
//	serve [flags] install   lock what is missing, keep locked versions
//	serve [flags] update    resolve everything again
//	serve [flags] tidy      match package.json to the imports, then install
//	serve [flags] build     write static files to -out; never write the lock
//	serve [flags] new DIR   write the app of -template into DIR, then tidy it
//
// The cache only makes dev faster: when -cache holds the locked packages they
// are served locally, otherwise the browser loads them from -cdn. install also
// records js.importmap.json so that dev needs no package files. When the app
// imports something the record does not cover, dev remakes the record.
//
// The framework is the one package.json declares: Solid (solid-js) is
// compiled by the Solid compiler, React (react) and Preact (preact) by esbuild's
// automatic JSX transform. CommonJS packages, such as React, need the
// commonjs plugin in package.json ("udone": {"plugins": ["commonjs"]}): a
// loader then runs their files in the browser as published.
// With the preact-compat plugin, code written for React runs on Preact instead:
// react and react-dom resolve to preact/compat, and no CommonJS is involved.
//
// With -cache, install, update, tidy, new and dev also keep .udone in the app,
// with links to the unpacked packages and their types, and write the app's
// tsconfig.json from package.json (see package editor), so that an editor's
// TypeScript finds them without node_modules.
//
// Limits for now: one version per package name, polling file watcher, default
// registry only; a change to package.json needs install and a dev restart.
// Only Solid has HMR; for React and Preact, an edit reloads the page.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/foalk-inc/udone/internal/build"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/editor"
	"github.com/foalk-inc/udone/internal/files"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/scaffold"
	"github.com/foalk-inc/udone/internal/tidy"
	"github.com/foalk-inc/udone/internal/wasm"
)

type config struct {
	command, wasm, app, cache, cdn, addr, out, template string
	minAge                                              time.Duration
}

func main() {
	var cfg config
	flag.StringVar(&cfg.wasm, "wasm", "", "path to udone-solid.wasm")
	flag.StringVar(&cfg.app, "app", "examples/solid", "application directory")
	flag.StringVar(&cfg.cache, "cache", "", "cache directory (global, outside the app); optional for dev")
	flag.StringVar(&cfg.cdn, "cdn", "https://cdn.jsdelivr.net/npm/", "where the browser loads packages that are not cached")
	flag.StringVar(&cfg.addr, "addr", "127.0.0.1:5199", "listen address")
	flag.StringVar(&cfg.out, "out", "", "build output directory (default <app>/dist)")
	flag.StringVar(&cfg.template, "template", "react", "the app new writes: "+strings.Join(scaffold.Templates(), ", "))
	flag.DurationVar(&cfg.minAge, "min-age", 24*time.Hour, "ignore versions published more recently than this (0 disables)")
	verbose := flag.Bool("v", false, "also log every request and fetched package")
	flag.Parse()
	cfg.command = flag.Arg(0)
	if cfg.command == "new" {
		cfg.app = flag.Arg(1)
	}
	if err := cfg.check(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, cfg, log)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "serve:", err)
		os.Exit(1)
	}
}

func (c config) check() error {
	if c.wasm == "" {
		return errors.New("-wasm is required")
	}
	if !slices.Contains([]string{"dev", "install", "update", "tidy", "build", "new"}, c.command) {
		return errors.New("usage: serve [flags] dev|install|update|tidy|build|new DIR")
	}
	if c.command == "new" && c.app == "" {
		return errors.New("usage: serve [flags] new DIR")
	}
	if c.command != "dev" && c.command != "build" && c.cache == "" {
		return errors.New("-cache is required for " + c.command)
	}
	return nil
}

func run(ctx context.Context, cfg config, log *slog.Logger) (err error) {
	appDir, err := filepath.Abs(cfg.app)
	if err != nil {
		return err
	}
	if cfg.command == "new" {
		if err := scaffold.Write(appDir, cfg.template); err != nil {
			return err
		}
		fmt.Printf("wrote the %s app in %s\n", cfg.template, appDir)
		cfg.command = "tidy" // adds what the app imports, at the newest versions
		defer func() {
			if err == nil {
				fmt.Printf("next: serve -app %s dev\n", cfg.app)
			}
		}()
	}
	var cacheDir, wazeroDir string // empty: dev without a cache
	if cfg.cache != "" {
		if cacheDir, err = filepath.Abs(cfg.cache); err != nil {
			return err
		}
		wazeroDir = filepath.Join(cacheDir, "wazero")
	}
	h, err := wasm.New(ctx, cfg.wasm, wazeroDir, log)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, h.Close(context.WithoutCancel(ctx))) }()
	client := npm.NewClient(npm.Registry, h, cfg.minAge, log)

	manifestPath := filepath.Join(appDir, "package.json")
	content, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	lockPath := filepath.Join(appDir, "js.lock")
	oldLock, err := os.ReadFile(lockPath)
	if errors.Is(err, fs.ErrNotExist) {
		oldLock = nil
	} else if err != nil {
		return err
	}
	locked := oldLock
	if cfg.command == "update" {
		locked = nil
	}
	if cfg.command == "tidy" {
		m, err := npm.ParseManifest(content)
		if err != nil {
			return err
		}
		c, err := compilerFor(m, h, false)
		if err != nil {
			return err
		}
		result, err := tidy.Tidy(ctx, c, client, appDir, content, locked)
		if err != nil {
			return err
		}
		content, locked = result.Manifest, result.Lock
		for _, added := range result.Added {
			fmt.Printf("added %s\n", added)
		}
		for _, removed := range result.Removed {
			fmt.Printf("removed %s\n", removed)
		}
	}
	declared, err := npm.ParseManifest(content)
	if err != nil {
		return err
	}
	// After tidy, which may have added the framework that picks them.
	development, err := compilerFor(declared, h, false)
	if err != nil {
		return err
	}
	production, err := compilerFor(declared, h, true)
	if err != nil {
		return err
	}
	frozen := cfg.command == "dev" || cfg.command == "build"
	packages, newLock, err := client.Resolve(ctx, declared.Reqs(), locked, frozen)
	if err != nil {
		return err
	}
	lockID := importmap.LockID(newLock)

	switch cfg.command {
	case "build":
		out := cfg.out
		if out == "" {
			out = filepath.Join(appDir, "dist")
		}
		outDir, err := filepath.Abs(out)
		if err != nil {
			return err
		}
		if err := build.Build(ctx, production, appDir, outDir, cfg.cdn, lockID, declared.Udone.Plugins); err != nil {
			return err
		}
		fmt.Printf("built %s\n", outDir)
		return nil
	case "dev":
		var pkgDir string
		if cacheDir != "" {
			pkgDir = treeDir(cacheDir, lockID)
			if err := forEditor(ctx, client, cacheDir, appDir, lockID, packages, declared, log); err != nil {
				return err
			}
		}
		ln, err := net.Listen("tcp", cfg.addr)
		if err != nil {
			return err
		}
		return dev.Serve(ctx, ln, dev.Options{
			Compiler: development, Production: production, Fetcher: client, AppDir: appDir, CacheDir: cacheDir, PkgDir: pkgDir,
			LockID: lockID, Packages: packages, Declared: declared, CDN: cfg.cdn, Log: log,
		})
	}

	pkgDir := treeDir(cacheDir, lockID)
	if err := forEditor(ctx, client, cacheDir, appDir, lockID, packages, declared, log); err != nil {
		return err
	}
	made, err := importmap.Make(ctx, development, production, appDir, pkgDir, packages, declared.Udone.Plugins)
	if err != nil {
		return err
	}
	made.Lock = lockID
	// Written only after every package passed its integrity check.
	if cfg.command == "tidy" {
		if err := replace(manifestPath, content); err != nil {
			return err
		}
	}
	if err := replace(lockPath, newLock); err != nil {
		return err
	}
	recordPath := filepath.Join(appDir, "js.importmap.json")
	changed, err := importmap.Write(recordPath, made)
	if err != nil {
		return err
	}
	report(recordPath, changed)
	return nil
}

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
}

// compilerFor picks the TSX compiler for the framework that m declares, for
// production or development. With none, TSX is only stripped of its types.
// With the preact-compat plugin the framework is Preact, even if m declares
// react too for packages that ask for it.
func compilerFor(m npm.Manifest, h *wasm.Helper, production bool) (compiler, error) {
	name, err := framework(m)
	if err != nil {
		return nil, err
	}
	switch name {
	case "solid-js":
		if production {
			return h.Production(), nil
		}
		return h, nil
	case "react", "preact":
		return jsx.Compiler{ImportSource: name, Production: production}, nil
	}
	return jsx.Compiler{Production: production}, nil
}

// framework is the package whose JSX the app writes, as m declares it:
// "solid-js", "react", "preact", or empty for none. With the preact-compat
// plugin it is Preact, even if m declares react too for packages that ask for
// it.
func framework(m npm.Manifest) (string, error) {
	if slices.Contains(m.Udone.Plugins, importmap.PreactCompatPlugin) {
		if !m.Declares("preact") {
			return "", fmt.Errorf("the %s plugin needs preact in package.json", importmap.PreactCompatPlugin)
		}
		if m.Declares("solid-js") {
			return "", fmt.Errorf("the %s plugin runs React code on Preact; package.json declares solid-js too", importmap.PreactCompatPlugin)
		}
		return "preact", nil
	}
	var found []string
	for _, name := range []string{"preact", "react", "solid-js"} {
		if m.Declares(name) {
			found = append(found, name)
		}
	}
	switch len(found) {
	case 0:
		return "", nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("package.json declares more than one framework: %s", strings.Join(found, ", "))
}

// forEditor unpacks the packages and their types into the cache, and lets the
// editor of appDir find them (see package editor).
func forEditor(ctx context.Context, client *npm.Client, cacheDir, appDir, lockID string, packages []npm.Package, declared npm.Manifest, log *slog.Logger) error {
	name, err := framework(declared)
	if err != nil {
		return err
	}
	pkgDir, typesDir := treeDir(cacheDir, lockID), filepath.Join(cacheDir, "types", lockID)
	if err := client.Fetch(ctx, cacheDir, pkgDir, packages); err != nil {
		return err
	}
	if err := client.FetchTypes(ctx, cacheDir, typesDir, packages); err != nil {
		return err
	}
	err = editor.Write(appDir, editor.Config{
		Packages: pkgDir, Types: typesDir, Framework: name, CompilerOptions: declared.Udone.CompilerOptions,
	})
	if errors.Is(err, editor.ErrNotWritten) {
		log.Warn("editor: "+err.Error(), "hint", "remove it to let udone write it from package.json")
		return nil
	}
	return err
}

// treeDir holds the unpacked packages of one lock content, so that a version
// change never collides.
func treeDir(cacheDir, lockID string) string {
	return filepath.Join(cacheDir, "trees", lockID)
}

func replace(name string, content []byte) error {
	changed, err := files.Replace(name, content)
	if err != nil {
		return err
	}
	report(name, changed)
	return nil
}

func report(name string, changed bool) {
	if changed {
		fmt.Printf("wrote %s\n", filepath.Base(name))
	} else {
		fmt.Printf("%s unchanged\n", filepath.Base(name))
	}
}
