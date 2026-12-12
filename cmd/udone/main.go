// Command udone builds React, Preact and Solid apps without Node.js: it
// resolves and fetches npm packages without node_modules, then serves every
// module unbundled with an import map.
//
//	udone new [flags] DIR   write the app of -template into DIR, then tidy it
//	udone dev [flags] [DIR] serve the app; use js.lock exactly, never write it
//	udone build [flags] [DIR]  write static files to -out; never write the lock
//	udone tidy [flags] [DIR]   match package.json to the imports, keep locked versions
//	udone version           print the version
//
// DIR is the app, the current directory by default. Flags come before it.
//
// The cache, in the user's cache directory unless -cache or UDONE_CACHE says
// otherwise, only makes things faster: dev serves the locked packages it holds
// locally, and the browser loads the rest from -cdn. build writes the
// packages into its output, minified, from the cache, where it keeps them
// minified for the next build. tidy and update also
// record js.importmap.json, so that dev needs no package files. When the app
// imports something the record does not cover, dev remakes the record.
//
// The framework is the one package.json declares: Solid (solid-js) is
// compiled by the Solid compiler, built into this binary as WASM, React
// (react) and Preact (preact) by esbuild's automatic JSX transform. CommonJS
// packages, such as React, need the commonjs plugin in package.json
// ("udone": {"plugins": ["commonjs"]}): in dev a loader then runs their files
// in the browser as published, and build makes them ES modules. With the preact-compat plugin, code written for React
// runs on Preact instead: react and react-dom resolve to preact/compat, and no
// CommonJS is involved. With the react-refresh plugin, an edit of a React
// component keeps the page's state, as React Fast Refresh does.
//
// Limits for now: one version per package name, polling file watcher, default
// registry only; a change to package.json needs tidy and a dev restart.
// Solid has HMR, and React with the react-refresh plugin; otherwise, and for
// Preact, an edit reloads the page.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/build"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/editor"
	"github.com/foalk-inc/udone/internal/files"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/scaffold"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/tidy"
	"github.com/foalk-inc/udone/internal/tsconfig"
	"github.com/foalk-inc/udone/internal/upgrade"
	"github.com/foalk-inc/udone/internal/wasm"
)

// The release build sets these with -ldflags -X.
var (
	version = "dev"
	date    = ""
)

// The release build puts udone-solid.wasm in embed/ (see embed/README.md).
//
//go:embed embed
var embedded embed.FS

const usage = `udone builds React, Preact and Solid apps without Node.js.

Usage:
  udone new [flags] DIR      write a new app into DIR (-template react, preact or solid)
  udone dev [flags] [DIR]    serve the app for development
  udone build [flags] [DIR]  write static files for production
  udone check [flags] [DIR]  report the app's type errors, and web features
                             beyond its baseline (-browsers: the browsers it needs)
  udone tidy [flags] [DIR]   match package.json and js.lock to the imports
                             (-u also takes the newest versions)
  udone upgrade              replace udone with the latest release
  udone version              print the version

DIR is the app, the current directory by default. Flags come before it.
Run "udone <command> -h" for a command's flags. Docs: https://docs.udone.dev
`

var commands = []string{"new", "dev", "build", "check", "tidy"}

type config struct {
	command, wasm, app, cache, cdn, addr, out, template string
	minAge                                              time.Duration
	update, verbose, check, browsers                    bool
}

func main() {
	os.Exit(cli(os.Args[1:]))
}

// cli runs the command in args and returns the exit code.
func cli(args []string) int {
	cfg, err := parse(args, os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	switch cfg.command {
	case "help":
		fmt.Print(usage)
		return 0
	case "version":
		fmt.Println(versionLine())
		return 0
	}

	level := slog.LevelInfo
	if cfg.verbose {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if cfg.command == "upgrade" {
		err = upgradeSelf(ctx, os.Getenv("UDONE_VERSION"))
	} else {
		err = run(ctx, cfg, log)
	}
	if errors.Is(err, errReported) {
		return 1 // check has printed what it found
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "udone:", err)
		return 1
	}
	return 0
}

// errReported is what check returns once it has printed what it found, type
// errors or uses of web features beyond the app's baseline: the exit status
// says it, as go vet's does.
var errReported = errors.New("check found problems")

// upgradeSelf replaces this binary with the release of wanted, or the latest
// when it is empty.
func upgradeSelf(ctx context.Context, wanted string) error {
	if version == "dev" {
		return errors.New("this udone was built from source; upgrade replaces released binaries only")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	replaced, err := upgrade.Run(ctx, upgrade.Options{Release: upgrade.Release(wanted), Asset: upgrade.Asset(), Executable: exe})
	if err != nil {
		return err
	}
	if !replaced {
		fmt.Printf("%s is up to date\n", versionLine())
		return nil
	}
	installed, err := exec.CommandContext(ctx, exe, "version").Output()
	if err != nil {
		return fmt.Errorf("the new udone does not run: %w", err)
	}
	fmt.Printf("upgraded from %s to %s", versionLine(), installed)
	fmt.Printf("To verify where it was built: gh attestation verify %s --repo %s\n", exe, upgrade.Repo)
	return nil
}

func versionLine() string {
	if date == "" {
		return "udone " + version
	}
	return fmt.Sprintf("udone %s (%s)", version, date)
}

// parse reads the command, its flags and the app directory from args.
func parse(args []string, stderr io.Writer) (config, error) {
	if len(args) == 0 {
		return config{}, errors.New(strings.TrimRight(usage, "\n"))
	}
	cfg := config{command: args[0]}
	switch cfg.command {
	case "help", "-h", "-help", "--help":
		return config{command: "help"}, nil
	case "version", "-version", "--version":
		return config{command: "version"}, nil
	case "upgrade":
		if len(args) > 1 {
			return config{}, errors.New("udone upgrade takes no arguments; set UDONE_VERSION for a particular version")
		}
		return config{command: "upgrade"}, nil
	}
	if cfg.command == "update" { // either may be meant
		return config{}, errors.New("udone: there is no update command. Did you mean:\n  udone upgrade   to upgrade udone itself\n  udone tidy -u   to update your app's packages")
	}
	if !slices.Contains(commands, cfg.command) {
		return config{}, fmt.Errorf("udone: unknown command %q\n\n%s", cfg.command, strings.TrimRight(usage, "\n"))
	}

	cacheDefault := os.Getenv("UDONE_CACHE")
	if cacheDefault == "" {
		if dir, err := os.UserCacheDir(); err == nil {
			cacheDefault = filepath.Join(dir, "udone")
		}
	}
	set := flag.NewFlagSet("udone "+cfg.command, flag.ContinueOnError)
	set.SetOutput(stderr)
	set.StringVar(&cfg.wasm, "wasm", os.Getenv("UDONE_WASM"), "udone-solid.wasm to use in place of the built-in one")
	set.StringVar(&cfg.cache, "cache", cacheDefault, "cache directory, outside the app")
	set.DurationVar(&cfg.minAge, "min-age", 24*time.Hour, "ignore versions published more recently than this (0 disables)")
	set.BoolVar(&cfg.verbose, "v", false, "also log every request and fetched package")
	switch cfg.command {
	case "tidy":
		set.BoolVar(&cfg.update, "u", false, "resolve every package again, taking the newest versions package.json allows")
	case "dev":
		set.StringVar(&cfg.addr, "addr", "127.0.0.1:5199", "listen address")
		set.StringVar(&cfg.cdn, "cdn", "https://cdn.jsdelivr.net/npm/", "where the browser loads packages that are not cached")
		set.BoolVar(&cfg.check, "check", true, "print the app's type errors as they change, as udone check finds them")
	case "check":
		set.BoolVar(&cfg.browsers, "browsers", false, "also print the earliest version of each browser that supports every web feature the app uses")
	case "build":
		set.StringVar(&cfg.out, "out", "", "output directory (default DIR/dist)")
	case "new":
		set.StringVar(&cfg.template, "template", "react", "the app to write: "+strings.Join(scaffold.Templates(), ", "))
	}
	if err := set.Parse(args[1:]); err != nil {
		return config{}, err
	}
	if set.NArg() > 1 {
		return config{}, fmt.Errorf("udone %s: one directory at most, and flags before it", cfg.command)
	}
	cfg.app = set.Arg(0)
	if cfg.app == "" {
		if cfg.command == "new" {
			return config{}, errors.New("usage: udone new [flags] DIR")
		}
		cfg.app = "."
	}
	if cfg.cache == "" {
		return config{}, errors.New("no cache directory: set -cache or UDONE_CACHE")
	}
	return cfg, nil
}

// solidCompiler is the WASM -wasm names, or else the one built in.
func solidCompiler(path string) ([]byte, error) {
	if path != "" {
		return os.ReadFile(path)
	}
	binary, err := embedded.ReadFile("embed/udone-solid.wasm")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("this udone was built without udone-solid.wasm: pass -wasm or set UDONE_WASM")
	}
	return binary, err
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
				fmt.Printf("next: cd %s && udone dev\n", cfg.app)
			}
		}()
	}
	cacheDir, err := filepath.Abs(cfg.cache)
	if err != nil {
		return err
	}
	binary, err := solidCompiler(cfg.wasm)
	if err != nil {
		return err
	}
	h, err := wasm.New(ctx, binary, filepath.Join(cacheDir, "wazero"), log)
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
	if cfg.update {
		locked = nil
	}
	var added, removed []string // what tidy changed in package.json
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
		added, removed = result.Added, result.Removed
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
	frozen := cfg.command != "tidy" // new is tidy by now
	packages, newLock, err := client.Resolve(ctx, declared.Reqs(), locked, frozen)
	if err != nil {
		return err
	}
	lockID := importmap.LockID(newLock)
	releases := tailwind.Releases
	if frozen {
		releases = "" // only tidy pins an executable
	}
	pin, err := tailwindPin(ctx, releases, declared, packages, appDir)
	if err != nil {
		return err
	}
	// Left nil, not a nil pointer, without the plugin.
	var styles interface {
		Compile(ctx context.Context, file string, minify bool) ([]byte, error)
	}
	if pin != nil && frozen && cfg.command != "check" { // check compiles no styles
		pkgDir := treeDir(cacheDir, lockID)
		if err := client.Fetch(ctx, cacheDir, pkgDir, packages); err != nil {
			return err
		}
		opened, err := tailwind.Open(ctx, tailwind.Options{
			Pin: pin, Releases: tailwind.Releases, AppDir: appDir, CacheDir: cacheDir, PkgDir: pkgDir, LockID: lockID,
			Downloading: func(version string) {
				fmt.Fprintf(os.Stderr, "downloading Tailwind %s (about 100 MB, once)\n", version)
			},
		})
		if err != nil {
			return err
		}
		styles = opened
	}

	// checkApp is udone check's, for check and for dev. With features, it
	// also finds the web features the app uses.
	checkApp := func(ctx context.Context, features *baseline.Data) (check.Result, error) {
		pkgDir := treeDir(cacheDir, lockID)
		if err := client.Fetch(ctx, cacheDir, pkgDir, packages); err != nil {
			return check.Result{}, err
		}
		// The types of React and the like are packages of their own, which
		// only the editor's types fetch otherwise.
		if err := client.FetchTypes(ctx, cacheDir, pkgDir, packages); err != nil {
			return check.Result{}, err
		}
		return check.Check(ctx, check.Config{
			AppDir: appDir, PkgDir: pkgDir, JSXImportSource: jsxImportSource(development),
			Aliases: tsconfig.Aliases(appDir), Plugins: declared.Udone.Plugins, Features: features,
		})
	}
	switch cfg.command {
	case "check":
		target, err := baseline.ParseTarget(declared.Udone.Baseline)
		if err != nil {
			return err
		}
		var data *baseline.Data
		if target != nil || cfg.browsers {
			if data, err = webFeatures(ctx, client, cacheDir); err != nil {
				return err
			}
		}
		result, err := checkApp(ctx, data)
		if err != nil {
			return err
		}
		lines := result.Errors
		if target != nil {
			lines = append(lines, data.Violations(*target, result.Uses)...)
		}
		for _, line := range lines {
			fmt.Println(line)
		}
		if cfg.browsers {
			reqs, err := data.Requirements(result.Uses)
			if err != nil {
				return err
			}
			if err := printRequirements(os.Stdout, reqs); err != nil {
				return err
			}
		}
		if len(lines) > 0 {
			return errReported
		}
		return nil
	case "build":
		out := cfg.out
		if out == "" {
			out = filepath.Join(appDir, "dist")
		}
		outDir, err := filepath.Abs(out)
		if err != nil {
			return err
		}
		pkgDir := treeDir(cacheDir, lockID)
		if err := client.Fetch(ctx, cacheDir, pkgDir, packages); err != nil {
			return err
		}
		warnings, err := build.Build(ctx, production, styles, appDir, outDir, pkgDir, filepath.Join(cacheDir, "minified"), lockID, declared.Udone.Plugins)
		if err != nil {
			return err
		}
		for _, w := range warnings {
			fmt.Fprintf(os.Stderr, "warning: %s\n", w)
		}
		record, err := importmap.Read(filepath.Join(appDir, "js.importmap.json"))
		if err != nil {
			return err
		}
		warn(record.Production.Slow)
		fmt.Printf("built %s\n", outDir)
		return nil
	case "dev":
		pkgDir := treeDir(cacheDir, lockID)
		ln, err := net.Listen("tcp", cfg.addr)
		if err != nil {
			return err
		}
		var types func(context.Context) error
		if _, extended := tsconfig.ExtendsGenerated(appDir); extended {
			types = func(ctx context.Context) error {
				if err := client.Fetch(ctx, cacheDir, pkgDir, packages); err != nil {
					return err
				}
				return writeEditor(ctx, client, development, declared, packages, appDir, cacheDir, pkgDir)
			}
		}
		var checkTypes func(context.Context) ([]string, error)
		if cfg.check {
			checkTypes = func(ctx context.Context) ([]string, error) {
				result, err := checkApp(ctx, nil)
				return result.Errors, err
			}
		}
		return dev.Serve(ctx, ln, dev.Options{
			Compiler: development, Production: production, Styles: styles, Tailwind: pin, Fetcher: client, AppDir: appDir, CacheDir: cacheDir, PkgDir: pkgDir,
			LockID: lockID, Packages: packages, Declared: declared, CDN: cfg.cdn, Log: log, Types: types,
			Check: checkTypes, Out: os.Stdout,
		})
	}

	// Only tidy, and new through it, gets this far.
	pkgDir := treeDir(cacheDir, lockID)
	if err := client.Fetch(ctx, cacheDir, pkgDir, packages); err != nil {
		return err
	}
	made, err := importmap.Make(ctx, development, production, appDir, pkgDir, packages, declared.Udone.Plugins)
	if err != nil {
		return err
	}
	made.Lock, made.Tailwind = lockID, pin
	// Written only after every package passed its integrity check.
	if cfg.command == "tidy" {
		if err := replace(manifestPath, content); err != nil {
			return err
		}
		// Only now: a failure before leaves package.json as it was.
		for _, name := range added {
			fmt.Printf("added %s\n", name)
		}
		for _, name := range removed {
			fmt.Printf("removed %s\n", name)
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
	warn(made.Slow)
	// The app runs without its editor's types, so a failure is no reason to fail.
	switch has, extended := tsconfig.ExtendsGenerated(appDir); {
	case extended:
		if err := writeEditor(ctx, client, development, declared, packages, appDir, cacheDir, pkgDir); err != nil {
			fmt.Fprintf(os.Stderr, "warning: editor types: %v\n", err)
		}
	case has:
		fmt.Fprintf(os.Stderr, "note: for your editor to find the packages' types, add \"extends\": %q to tsconfig.json\n", "./"+tsconfig.Generated)
	}
	return nil
}

// writeEditor writes .udone/tsconfig.json, which the app's tsconfig.json
// extends, so that its editor finds the types of the packages in pkgDir. c
// compiles the app.
func writeEditor(ctx context.Context, client *npm.Client, c compiler, declared npm.Manifest, packages []npm.Package, appDir, cacheDir, pkgDir string) error {
	if err := client.FetchTypes(ctx, cacheDir, pkgDir, packages); err != nil {
		return err
	}
	name := filepath.Join(appDir, filepath.FromSlash(tsconfig.Generated))
	_, err := os.Stat(name)
	created := errors.Is(err, fs.ErrNotExist)
	changed, err := editor.Write(appDir, editor.Config{
		PkgDir:          pkgDir,
		Dependencies:    slices.Concat(slices.Collect(maps.Keys(declared.Dependencies)), slices.Collect(maps.Keys(declared.DevDependencies))),
		JSXImportSource: jsxImportSource(c),
		Plugins:         declared.Udone.Plugins,
	})
	if err != nil {
		return err
	}
	if changed {
		fmt.Printf("wrote %s\n", tsconfig.Generated)
	} else {
		fmt.Printf("%s unchanged\n", tsconfig.Generated)
	}
	if created && !gitIgnored(appDir, ".udone") {
		fmt.Fprintf(os.Stderr, "warning: .udone holds paths of this machine: add /.udone/ to .gitignore\n")
	}
	return nil
}

// gitIgnored reports whether the app's .gitignore names the file name at its
// root, as the templates do.
func gitIgnored(appDir, name string) bool {
	content, err := os.ReadFile(filepath.Join(appDir, ".gitignore"))
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(content)) {
		if line = strings.TrimSuffix(strings.TrimSpace(line), "/"); line == name || line == "/"+name {
			return true
		}
	}
	return false
}

// jsxImportSource is the package whose JSX types an editor needs for an app
// that c compiles, or empty for none.
func jsxImportSource(c compiler) string {
	if j, ok := c.(jsx.Compiler); ok {
		return j.ImportSource
	}
	return "@solidjs/web" // the Solid compiler
}

// tailwindPin returns the pin of the Tailwind that the app's plugin runs, or
// nil without the plugin. The one js.importmap.json records is kept as long as
// js.lock has its version.
func tailwindPin(ctx context.Context, releases string, declared npm.Manifest, packages []npm.Package, appDir string) (*tailwind.Pin, error) {
	if !slices.Contains(declared.Udone.Plugins, tailwind.Plugin) {
		return nil, nil
	}
	record, err := importmap.Read(filepath.Join(appDir, "js.importmap.json"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return tailwind.PinFor(ctx, releases, packages, record.Tailwind)
}

// warn tells the user what in the app makes its page slow.
func warn(slow []importmap.Slow) {
	for _, s := range slow {
		fmt.Fprintf(os.Stderr, "warning: %s\n", s)
	}
}

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
}

// compilerFor picks the TSX compiler for the framework that m declares, for
// production or development. With none, TSX is only stripped of its types.
// With the preact-compat plugin the framework is Preact, even if m declares
// react too for packages that ask for it. With the react-refresh plugin it is
// React, even before tidy has declared react, and the development compiler
// registers components for Fast Refresh.
func compilerFor(m npm.Manifest, h *wasm.Helper, production bool) (compiler, error) {
	if slices.Contains(m.Udone.Plugins, importmap.PreactCompatPlugin) {
		if slices.Contains(m.Udone.Plugins, importmap.ReactRefreshPlugin) {
			return nil, fmt.Errorf("the %s plugin is for React, not Preact with %s", importmap.ReactRefreshPlugin, importmap.PreactCompatPlugin)
		}
		if !m.Declares("preact") {
			return nil, fmt.Errorf("the %s plugin needs preact in package.json", importmap.PreactCompatPlugin)
		}
		if m.Declares("solid-js") {
			return nil, fmt.Errorf("the %s plugin runs React code on Preact; package.json declares solid-js too", importmap.PreactCompatPlugin)
		}
		return jsx.Compiler{ImportSource: "preact", Production: production}, nil
	}
	if slices.Contains(m.Udone.Plugins, importmap.ReactRefreshPlugin) {
		for _, other := range []string{"preact", "solid-js"} {
			if m.Declares(other) {
				return nil, fmt.Errorf("the %s plugin is for React; package.json declares %s", importmap.ReactRefreshPlugin, other)
			}
		}
		return jsx.Compiler{ImportSource: "react", Production: production, Refresh: !production}, nil
	}
	var solid compiler = h
	if production {
		solid = h.Production()
	}
	compilers := map[string]compiler{
		"solid-js": solid,
		"react":    jsx.Compiler{ImportSource: "react", Production: production},
		"preact":   jsx.Compiler{ImportSource: "preact", Production: production},
	}
	var found []string
	for name := range compilers {
		if m.Declares(name) {
			found = append(found, name)
		}
	}
	switch len(found) {
	case 0:
		return jsx.Compiler{Production: production}, nil
	case 1:
		return compilers[found[0]], nil
	}
	slices.Sort(found)
	return nil, fmt.Errorf("package.json declares more than one framework: %s", strings.Join(found, ", "))
}

// webFeatures reads the data of web-features, fetched into the cache once.
func webFeatures(ctx context.Context, client *npm.Client, cacheDir string) (*baseline.Data, error) {
	dir := filepath.Join(cacheDir, "web-features", baseline.Package.Version)
	if err := client.Fetch(ctx, cacheDir, dir, []npm.Package{baseline.Package}); err != nil {
		return nil, err
	}
	return baseline.Load(filepath.Join(dir, "web-features", "data.json"))
}

// printRequirements writes a table of the earliest version of each browser
// that the app needs, with the feature that needs it.
func printRequirements(w io.Writer, reqs []baseline.Requirement) error {
	var table strings.Builder
	for _, r := range reqs {
		version, by := r.Version, ""
		switch {
		case r.By == nil:
			version = "any"
		case version == "":
			version = "none"
		}
		if r.By != nil {
			by = fmt.Sprintf("\t%s (%s)\t%s", baseline.Name(r.By.Key), r.By.FeatureNames(), r.By.Pos())
		}
		table.WriteString(r.Name + "\t" + version + by + "\n")
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := io.WriteString(tw, table.String()); err != nil {
		return err
	}
	return tw.Flush()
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
