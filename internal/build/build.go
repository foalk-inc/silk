// Package build writes an app as static files.
package build

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/viteenv"
)

// udone is where the output holds udone's own files, relative to it.
const udone = "@udone"

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
}

type styleCompiler interface {
	Compile(ctx context.Context, file string, minify bool) ([]byte, error)
}

// Build writes the app as static files into outDir, for any static host and
// any base path: every URL it writes is relative. Packages load from cdn
// through the production import map recorded in js.importmap.json, which
// Build only reads; it must have been made from the js.lock named lockID and
// with plugins. With CommonJS packages or barrels the output also holds the
// loader and the wrappers, which need no package files either.
//
// c must compile for production, and CSS under src is minified here.
// Packages are served as published, so their files are not minified.
// styles compiles the style sheets that import Tailwind; it is nil without
// the tailwind plugin.
//
// It returns what the user should know of the build that did not stop it.
func Build(ctx context.Context, c compiler, styles styleCompiler, appDir, outDir, pkgDir, cdn, lockID string, plugins []string) (warnings []string, err error) {
	c = &cachedCompiler{c: c}
	made, entries, err := builtRecord(ctx, c, appDir, lockID, plugins)
	if err != nil {
		return nil, err
	}
	if err := clearOut(appDir, outDir); err != nil {
		return nil, err
	}
	imports := compat.Of(plugins)
	env, err := viteenv.New(plugins, appDir, "production")
	if err != nil {
		return nil, err
	}
	scripts, err := bundle(ctx, c, imports, env, appDir, outDir, entries)
	if err != nil {
		return nil, err
	}
	packages, prefix, dir := &made.Production, cdn, ""
	if pkgDir != "" {
		var hosted *importmap.Map
		dir, hosted, err = hostPackages(outDir, pkgDir, &made.Production)
		if err != nil {
			return nil, err
		}
		packages, prefix = hosted, "./"+dir
	}
	own, err := writeModules(outDir, cdn, dir, packages)
	if err != nil {
		return nil, err
	}
	head, err := packages.Head(prefix, own.url, "production")
	if err != nil {
		return nil, err
	}
	head += preloads(prefix, dir != "", scripts, packages, own)
	if err := copyApp(ctx, styles, imports, env, appDir, outDir, head, scripts); err != nil {
		return nil, err
	}
	return env.Unset(), nil
}

// preloads declares up front the modules the page loads whatever it does: the
// file that joins the app's entries, if they are several, and the packages',
// which the record lists with their hashes, so that the browser need not find
// them one import at a time. That includes udone's own modules: the CommonJS
// loader and wrappers, and the barrels' wrappers, and the CommonJS files the
// loader fetches, or that are modules when hosted. The page's own scripts
// need no preload.
func preloads(cdn string, hosted bool, scripts *bundled, made *importmap.Map, own ownModules) string {
	var b strings.Builder
	link := func(href, integrity string) {
		b.WriteString(`<link rel="modulepreload" href="` + html.EscapeString(href) + `"`)
		if integrity != "" {
			b.WriteString(` integrity="` + html.EscapeString(integrity) + `"`)
		}
		b.WriteString(">")
	}
	if !slices.Contains(slices.Collect(maps.Values(scripts.entries)), scripts.script) {
		link("./"+scripts.script, "")
	}
	if len(made.CommonJS) > 0 {
		if !hosted {
			link(own.url(importmap.LoaderPath), "")
		}
		for _, specifier := range made.CommonJS {
			link(own.url(importmap.WrapperPath(specifier)), "")
		}
	}
	for _, specifier := range slices.Sorted(maps.Keys(made.Barrels)) {
		link(own.url(importmap.BarrelPath(specifier)), "")
	}
	for _, file := range made.Preload {
		link(cdn+file, made.Integrity[file])
	}
	if hosted {
		// hostPackages made the CommonJS files modules.
		for _, file := range made.Fetch {
			link(cdn+file, made.Integrity[file])
		}
		return b.String()
	}
	// The loader fetches the CommonJS files only once the wrappers run, which
	// is after the browser has fetched and linked every module of the app.
	// Declared here, they load alongside the modules. The browser reuses a
	// preloaded response only for the same URL, integrity and CORS mode:
	// crossorigin is fetch()'s default, credentials for the same origin only.
	for _, file := range made.Fetch {
		b.WriteString(`<link rel="preload" as="fetch" crossorigin href="` + html.EscapeString(cdn+file) + `" integrity="` + html.EscapeString(made.Integrity[file]) + `">`)
	}
	return b.String()
}

// builtName is the name, relative to the output, of the file at name below
// src: compiled files are written as .js.
func builtName(name string) string {
	if ext := path.Ext(name); strings.HasPrefix(name, "src/") && importmap.Compiled(ext) {
		return strings.TrimSuffix(name, ext) + ".js"
	}
	return name
}

// ownModules maps the path of each of udone's own modules below udone's
// files, such as importmap.LoaderPath, to the name it is written as.
type ownModules map[string]string

// url is the URL of the module at path, relative to the page.
func (o ownModules) url(path string) string {
	return "./" + udone + "/" + o[path]
}

// writeModules writes udone's own modules: the loader and a wrapper per
// CommonJS specifier, and a wrapper per barrel. Like the app's scripts, each
// is named by its content, so that a host can keep it for good: a returning
// visit then revalidates index.html alone. The wrappers name the loader, so
// it is written first. With the packages hosted below dir, whose CommonJS
// files hostPackages made modules, there is no loader, and each wrapper
// imports its file.
func writeModules(outDir, cdn, dir string, made *importmap.Map) (ownModules, error) {
	own := ownModules{}
	write := func(path, code string) error {
		own[path] = contentName(path, code)
		return writeFile(outDir, udone+"/"+own[path], code)
	}
	if dir != "" {
		for _, specifier := range made.CommonJS {
			wrapper := udone + "/" + importmap.WrapperPath(specifier)
			code, _ := made.ModuleWrapper(specifier, relativeURL(path.Dir(wrapper), dir+made.Imports[specifier])) // a CommonJS specifier has one
			if err := write(importmap.WrapperPath(specifier), code); err != nil {
				return nil, err
			}
		}
	} else if len(made.CommonJS) > 0 {
		loader, err := made.Loader(cdn, "production")
		if err != nil {
			return nil, err
		}
		if err := write(importmap.LoaderPath, loader); err != nil {
			return nil, err
		}
		for _, specifier := range made.CommonJS {
			wrapper, _ := made.Wrapper(specifier, own[importmap.LoaderPath]) // a CommonJS specifier has one
			if err := write(importmap.WrapperPath(specifier), wrapper); err != nil {
				return nil, err
			}
		}
	}
	for specifier, b := range made.Barrels {
		if err := write(importmap.BarrelPath(specifier), b.Module); err != nil {
			return nil, err
		}
	}
	return own, nil
}

// copyApp writes the app's files into outDir, but for the modules that bundle
// wrote into scripts, and inserts the import map into index.html. A
// plain .js is copied too, for a URL may name it.
//
// A style sheet under src is also written under a name that carries its
// content's hash, as src/style.1a2b3c4d.css, which index.html links to, so
// that a host can keep it for good; its own name still serves what imports
// it by that.
func copyApp(ctx context.Context, styles styleCompiler, imports compat.Imports, env viteenv.Env, appDir, outDir, head string, scripts *bundled) error {
	written := map[string]string{} // output file -> the app file it came from
	for entry := range scripts.entries {
		// bundle names the entry's file by its content, but the entry's
		// import.meta.url names where its module would be, as src/main.js, and
		// nothing else may be written there.
		written[filepath.Join(outDir, filepath.FromSlash(builtName(entry)))] = entry
	}
	hashed := maps.Clone(scripts.entries) // app file -> the file index.html links to
	var page []byte                       // index.html, written once every style sheet's name is known
	err := filepath.WalkDir(appDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(appDir, name)
		if err != nil || rel == "." {
			return err
		}
		if skipped(rel) || name == outDir {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		target := filepath.Join(outDir, rel)
		switch {
		case rel == "index.html":
			page = content
			return nil
		case filepath.Ext(rel) == ".css" && strings.HasPrefix(filepath.ToSlash(rel), "src/") && tailwind.Uses(content):
			if styles == nil {
				return tailwind.NotEnabled(filepath.ToSlash(rel))
			}
			if content, err = styles.Compile(ctx, filepath.ToSlash(rel), true); err != nil {
				return err
			}
		case filepath.Ext(rel) == ".css" && strings.HasPrefix(filepath.ToSlash(rel), "src/"):
			minified := api.Transform(string(content), api.TransformOptions{
				Loader: api.LoaderCSS, Sourcefile: filepath.ToSlash(rel),
				MinifyWhitespace: true, MinifySyntax: true,
			})
			if len(minified.Errors) > 0 {
				return fmt.Errorf("%s: %s", filepath.ToSlash(rel), minified.Errors[0].Text)
			}
			content = minified.Code
		case importmap.Compiled(filepath.Ext(rel)) && strings.HasPrefix(filepath.ToSlash(rel), "src/"):
			return nil // bundled
		case (filepath.Ext(rel) == ".js" || filepath.Ext(rel) == ".mjs") && strings.HasPrefix(filepath.ToSlash(rel), "src/"):
			// A plain module is copied as it is, unless a plugin gives it
			// import.meta.env or has its imports rewritten.
			code, err := env.Module(filepath.ToSlash(rel), string(content))
			if err == nil {
				code, err = imports.Rewrite(appDir, filepath.ToSlash(rel), code, false)
			}
			if err == nil && imports.Any() {
				content, err = relativeImports(code)
			} else if err == nil {
				content = []byte(code)
			}
			if err != nil {
				return fmt.Errorf("%s: %w", filepath.ToSlash(rel), err)
			}
		}
		if prior, ok := written[target]; prior == filepath.ToSlash(rel) {
			return nil // an entry, which bundle wrote
		} else if ok {
			return fmt.Errorf("%s and %s both build to %s", prior, filepath.ToSlash(rel), filepath.ToSlash(filepath.Join(filepath.Dir(rel), filepath.Base(target))))
		}
		written[target] = filepath.ToSlash(rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if imports.CSS && filepath.Ext(rel) == ".css" && strings.HasPrefix(filepath.ToSlash(rel), "src/") {
			// What an import of the style sheet loads.
			if _, err := os.Stat(name + ".js"); err == nil {
				return fmt.Errorf("%s.js is what an import of %[1]s builds to; rename it", filepath.ToSlash(rel))
			}
			if err := os.WriteFile(target+".js", []byte(compat.StyleModule(filepath.Base(target))), 0o644); err != nil {
				return err
			}
		}
		if filepath.Ext(rel) == ".css" && strings.HasPrefix(filepath.ToSlash(rel), "src/") {
			hashed[filepath.ToSlash(rel)] = contentName(filepath.ToSlash(rel), string(content))
			if err := writeFile(outDir, hashed[filepath.ToSlash(rel)], string(content)); err != nil {
				return err
			}
		}
		return os.WriteFile(target, content, 0o644)
	})
	if err != nil || page == nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, "index.html"), []byte(builtPage(string(page), head, hashed)), 0o644)
}

// builtRecord reads js.importmap.json and checks that it was made from the
// current js.lock and plugins and covers every package the app imports.
func builtRecord(ctx context.Context, c compiler, appDir, lockID string, plugins []string) (*importmap.Record, []string, error) {
	made, err := importmap.Read(filepath.Join(appDir, "js.importmap.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, errors.New("js.importmap.json is missing; run udone tidy")
	} else if err != nil {
		return nil, nil, err
	}
	if made.Lock != lockID {
		return nil, nil, errors.New("js.importmap.json was made from another js.lock; run udone tidy")
	}
	if !slices.Equal(made.Plugins, plugins) {
		return nil, nil, errors.New("js.importmap.json was made with other plugins; run udone tidy")
	}
	entries, err := importmap.Entries(appDir)
	if err != nil {
		return nil, nil, err
	}
	app, err := importmap.WalkApp(ctx, c, appDir, entries)
	if err != nil {
		return nil, nil, err
	}
	var missing []string
	for specifier := range app.Imports {
		if _, ok := made.Production.Imports[specifier]; !ok {
			missing = append(missing, specifier)
		}
	}
	missing = append(missing, made.Production.Stale(app)...)
	if len(missing) > 0 {
		slices.Sort(missing)
		return nil, nil, fmt.Errorf("js.importmap.json does not cover %s; run udone tidy", strings.Join(missing, ", "))
	}
	return &made, entries, nil
}

// skipped reports whether rel, relative to the app, stays out of the output.
func skipped(rel string) bool {
	switch filepath.ToSlash(rel) {
	case "package.json", "js.lock", "js.importmap.json", "tsconfig.json", "dist":
		return true
	}
	return strings.HasPrefix(filepath.Base(rel), ".")
}

// clearOut empties outDir when it is inside the app. One outside the app may
// hold files that are not a previous build, so it is only written over. A
// directory that holds the app is refused.
func clearOut(appDir, outDir string) error {
	// On different Windows volumes, Rel fails: neither holds the other.
	if rel, err := filepath.Rel(outDir, appDir); err == nil && (rel == "." || filepath.IsLocal(rel)) {
		return fmt.Errorf("-out %s contains the app; choose a directory of its own", outDir)
	}
	if inSrc, err := filepath.Rel(filepath.Join(appDir, "src"), outDir); err == nil && (inSrc == "." || filepath.IsLocal(inSrc)) {
		return fmt.Errorf("-out %s is inside src", outDir)
	}
	if inApp, err := filepath.Rel(appDir, outDir); err == nil && filepath.IsLocal(inApp) {
		if err := os.RemoveAll(outDir); err != nil {
			return err
		}
	}
	return os.MkdirAll(outDir, 0o755)
}

// Root-relative URLs in src and href attributes.
var rootURL = regexp.MustCompile(`\b(src|href)="/([^"/][^"]*)"`)

// builtPage inserts head and makes the page's own URLs relative, pointing
// those of hashed, the entries and style sheets, at the files named by their
// content.
func builtPage(page, head string, hashed map[string]string) string {
	page = rootURL.ReplaceAllStringFunc(page, func(attr string) string {
		m := rootURL.FindStringSubmatch(attr)
		built, ok := hashed[m[2]]
		if !ok {
			built = builtName(m[2])
		}
		return m[1] + `="./` + built + `"`
	})
	return strings.Replace(page, "<!-- importmap -->", head, 1)
}

// Relative specifiers in the static, side-effect and dynamic imports that the
// compiler prints, always in double quotes.
var relativeSpecifier = regexp.MustCompile(`(\bfrom\s*|\bimport\s*\(?\s*)"(\.\.?/[^"]*)"`)

// relativeImports points relative imports at the built files: an import of
// Counter.tsx must load Counter.js. An import without an extension is an
// error, as it is in dev.
func relativeImports(code string) ([]byte, error) {
	var missing string
	built := relativeSpecifier.ReplaceAllStringFunc(code, func(found string) string {
		m := relativeSpecifier.FindStringSubmatch(found)
		specifier := m[2]
		switch ext := path.Ext(specifier); {
		case ext == "":
			missing = specifier
		case importmap.Compiled(ext):
			specifier = strings.TrimSuffix(specifier, ext) + ".js"
		}
		return m[1] + `"` + specifier + `"`
	})
	if missing != "" {
		return nil, fmt.Errorf("imports %q without its file name; write the extension, or add %q to udone.plugins in package.json", missing, compat.TSPlugin)
	}
	return []byte(built), nil
}
