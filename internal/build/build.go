// Package build writes an app as static files.
package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	"github.com/foalk-inc/udone/internal/importmap"
)

// udone is where the output holds udone's own files, relative to it.
const udone = "@udone"

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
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
func Build(ctx context.Context, c compiler, appDir, outDir, cdn, lockID string, plugins []string) error {
	made, app, entries, err := builtRecord(ctx, c, appDir, lockID, plugins)
	if err != nil {
		return err
	}
	if err := clearOut(appDir, outDir); err != nil {
		return err
	}
	reached := map[string]bool{}
	for _, file := range append(entries, app.Static...) {
		reached[file] = true
	}
	page, renamed, err := copyApp(ctx, c, appDir, outDir, reached)
	if err != nil {
		return err
	}
	own := map[string]string{}
	for name, hashed := range renamed {
		own["./"+name] = "./" + hashed
	}
	head, err := made.Production.Head(cdn, "./"+udone+"/", "production", own)
	if err != nil {
		return err
	}
	head += preloads(cdn, app.Static, renamed, &made.Production)
	if err := os.WriteFile(filepath.Join(outDir, "index.html"), []byte(builtPage(page, head, renamed)), 0o644); err != nil {
		return err
	}
	return writeModules(outDir, cdn, &made.Production)
}

// preloads declares up front the modules the page loads whatever it does: the
// app's, which the entries reach through static imports, and the packages',
// which the record lists with their hashes, so that the browser need not find
// them one import at a time. That includes udone's own modules: the CommonJS
// loader and wrappers, and the barrels' wrappers. A module only an import()
// reaches is not preloaded. An app module is preloaded under the name renamed
// gives it, the URL the import map sends its imports to.
func preloads(cdn string, static []string, renamed map[string]string, made *importmap.Map) string {
	var b strings.Builder
	link := func(href, integrity string) {
		b.WriteString(`<link rel="modulepreload" href="` + html.EscapeString(href) + `"`)
		if integrity != "" {
			b.WriteString(` integrity="` + html.EscapeString(integrity) + `"`)
		}
		b.WriteString(">")
	}
	for _, file := range static {
		if ext := path.Ext(file); ext == ".js" || importmap.Compiled(ext) {
			link("./"+servedName(builtName(file), renamed), "")
		}
	}
	if len(made.CommonJS) > 0 {
		link("./"+udone+"/"+importmap.LoaderPath, "")
		for _, specifier := range made.CommonJS {
			link("./"+udone+"/"+importmap.WrapperPath(specifier), "")
		}
	}
	for _, specifier := range slices.Sorted(maps.Keys(made.Barrels)) {
		link("./"+udone+"/"+importmap.BarrelPath(specifier), "")
	}
	for _, file := range made.Preload {
		link(cdn+file, made.Integrity[file])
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

// servedName is the name the built file name is written under: its hashed
// name in renamed, if it has one.
func servedName(name string, renamed map[string]string) string {
	if hashed, ok := renamed[name]; ok {
		return hashed
	}
	return name
}

// hashedName puts the hash of content into the file name name, so that a
// host can keep the file for good: other content, other name.
func hashedName(name string, content []byte) string {
	sum := sha256.Sum256(content)
	ext := path.Ext(name)
	return strings.TrimSuffix(name, ext) + "." + hex.EncodeToString(sum[:4]) + ext
}

// writeModules writes udone's own modules: the loader and a wrapper per
// CommonJS specifier, and a wrapper per barrel.
func writeModules(outDir, cdn string, made *importmap.Map) error {
	modules := map[string]string{}
	if len(made.CommonJS) > 0 {
		loader, err := made.Loader(cdn, "production")
		if err != nil {
			return err
		}
		modules[importmap.LoaderPath] = loader
	}
	for _, specifier := range made.CommonJS {
		modules[importmap.WrapperPath(specifier)], _ = made.Wrapper(specifier)
	}
	for specifier, b := range made.Barrels {
		modules[importmap.BarrelPath(specifier)] = b.Module
	}
	for name, code := range modules {
		target := filepath.Join(outDir, udone, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(code), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// copyApp writes the app's files into outDir, compiling TSX, but index.html,
// which it returns for the import map to go in. The modules reached, named
// relative to the app with slashes, are written under hashed names, which
// renamed gives by their built names: see hashedName. Their imports of each
// other stay as written, and the import map sends them to the hashed files,
// so a change to one module renames that module alone.
func copyApp(ctx context.Context, c compiler, appDir, outDir string, reached map[string]bool) (page string, renamed map[string]string, err error) {
	written := map[string]string{} // output file -> the app file it came from
	renamed = map[string]string{}
	err = filepath.WalkDir(appDir, func(name string, entry fs.DirEntry, err error) error {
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
			page = string(content)
			return nil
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
			code, err := c.Compile(ctx, filepath.Base(rel), content)
			if err != nil {
				return fmt.Errorf("%s: %w", filepath.ToSlash(rel), err)
			}
			if content, err = relativeImports(code); err != nil {
				return fmt.Errorf("%s: %w", filepath.ToSlash(rel), err)
			}
			target = filepath.Join(outDir, filepath.FromSlash(builtName(filepath.ToSlash(rel))))
		}
		if prior, ok := written[target]; ok {
			return fmt.Errorf("%s and %s both build to %s", prior, filepath.ToSlash(rel), filepath.ToSlash(filepath.Join(filepath.Dir(rel), filepath.Base(target))))
		}
		written[target] = filepath.ToSlash(rel)
		if slashed := filepath.ToSlash(rel); reached[slashed] && path.Ext(builtName(slashed)) == ".js" {
			hashed := hashedName(builtName(slashed), content)
			renamed[builtName(slashed)] = hashed
			target = filepath.Join(outDir, filepath.FromSlash(hashed))
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
	return page, renamed, err
}

// builtRecord reads js.importmap.json and checks that it was made from the
// current js.lock and plugins and covers every package the app imports. It
// also gives the entries, relative to the app with slashes.
func builtRecord(ctx context.Context, c compiler, appDir, lockID string, plugins []string) (*importmap.Record, *importmap.App, []string, error) {
	made, err := importmap.Read(filepath.Join(appDir, "js.importmap.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil, errors.New("js.importmap.json is missing; run udone tidy")
	} else if err != nil {
		return nil, nil, nil, err
	}
	if made.Lock != lockID {
		return nil, nil, nil, errors.New("js.importmap.json was made from another js.lock; run udone tidy")
	}
	if !slices.Equal(made.Plugins, plugins) {
		return nil, nil, nil, errors.New("js.importmap.json was made with other plugins; run udone tidy")
	}
	entries, err := importmap.Entries(appDir)
	if err != nil {
		return nil, nil, nil, err
	}
	app, err := importmap.WalkApp(ctx, c, appDir, entries)
	if err != nil {
		return nil, nil, nil, err
	}
	rels := make([]string, len(entries))
	for i, entry := range entries {
		rel, err := filepath.Rel(appDir, entry)
		if err != nil {
			return nil, nil, nil, err
		}
		rels[i] = filepath.ToSlash(rel)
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
		return nil, nil, nil, fmt.Errorf("js.importmap.json does not cover %s; run udone tidy", strings.Join(missing, ", "))
	}
	return &made, app, rels, nil
}

// skipped reports whether rel, relative to the app, stays out of the output.
func skipped(rel string) bool {
	switch filepath.ToSlash(rel) {
	case "package.json", "js.lock", "js.importmap.json", "dist":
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

// builtPage inserts head and makes the page's own URLs relative, naming the
// files renamed renames by their hashed names.
func builtPage(page, head string, renamed map[string]string) string {
	page = rootURL.ReplaceAllStringFunc(page, func(attr string) string {
		m := rootURL.FindStringSubmatch(attr)
		return m[1] + `="./` + servedName(builtName(m[2]), renamed) + `"`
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
		return nil, fmt.Errorf("imports %q without its file name; write the extension too", missing)
	}
	return []byte(built), nil
}
