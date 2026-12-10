// Package build writes an app as static files.
package build

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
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
// with plugins. With CommonJS packages the output also holds the loader and
// the wrappers, which need no package files either.
//
// c must compile for production, and CSS under src is minified here.
// Packages are served as published, so their files are not minified.
func Build(ctx context.Context, c compiler, appDir, outDir, cdn, lockID string, plugins []string) error {
	made, err := builtRecord(ctx, c, appDir, lockID, plugins)
	if err != nil {
		return err
	}
	if err := clearOut(appDir, outDir); err != nil {
		return err
	}
	if err := copyApp(ctx, c, appDir, outDir, cdn, made); err != nil {
		return err
	}
	return writeCommonJS(outDir, cdn, &made.Production)
}

// writeCommonJS writes the loader and a wrapper per CommonJS specifier.
func writeCommonJS(outDir, cdn string, made *importmap.Map) error {
	if len(made.CommonJS) == 0 {
		return nil
	}
	loader, err := made.Loader(cdn, "production")
	if err != nil {
		return err
	}
	modules := map[string]string{importmap.LoaderPath: loader}
	for _, specifier := range made.CommonJS {
		modules[importmap.WrapperPath(specifier)], _ = made.Wrapper(specifier)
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

// copyApp writes the app's files into outDir, compiling TSX and inserting the
// import map into index.html.
func copyApp(ctx context.Context, c compiler, appDir, outDir, cdn string, made *importmap.Record) error {
	written := map[string]string{} // output file -> the app file it came from
	return filepath.WalkDir(appDir, func(name string, entry fs.DirEntry, err error) error {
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
			head, err := made.Production.Head(cdn, "./"+udone+"/", "production")
			if err != nil {
				return err
			}
			content = []byte(builtPage(string(content), head))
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
			target = strings.TrimSuffix(target, filepath.Ext(rel)) + ".js"
		}
		if prior, ok := written[target]; ok {
			return fmt.Errorf("%s and %s both build to %s", prior, filepath.ToSlash(rel), filepath.ToSlash(filepath.Join(filepath.Dir(rel), filepath.Base(target))))
		}
		written[target] = filepath.ToSlash(rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
}

// builtRecord reads js.importmap.json and checks that it was made from the
// current js.lock and plugins and covers every package the app imports.
func builtRecord(ctx context.Context, c compiler, appDir, lockID string, plugins []string) (*importmap.Record, error) {
	made, err := importmap.Read(filepath.Join(appDir, "js.importmap.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("js.importmap.json is missing; run install")
	} else if err != nil {
		return nil, err
	}
	if made.Lock != lockID {
		return nil, errors.New("js.importmap.json was made from another js.lock; run install")
	}
	if !slices.Equal(made.Plugins, plugins) {
		return nil, errors.New("js.importmap.json was made with other plugins; run install")
	}
	entries, err := importmap.Entries(appDir)
	if err != nil {
		return nil, err
	}
	wanted, err := importmap.AppImports(ctx, c, appDir, entries)
	if err != nil {
		return nil, err
	}
	var missing []string
	for specifier := range wanted {
		if _, ok := made.Production.Imports[specifier]; !ok {
			missing = append(missing, specifier)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return nil, fmt.Errorf("js.importmap.json does not cover %s; run install", strings.Join(missing, ", "))
	}
	return &made, nil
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
	rel, err := filepath.Rel(outDir, appDir)
	if err != nil {
		return err
	}
	if rel == "." || filepath.IsLocal(rel) {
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

// builtPage inserts head and makes the page's own URLs relative.
func builtPage(page, head string) string {
	page = rootURL.ReplaceAllStringFunc(page, func(attr string) string {
		m := rootURL.FindStringSubmatch(attr)
		target := m[2]
		if strings.HasPrefix(target, "src/") && importmap.Compiled(path.Ext(target)) {
			target = strings.TrimSuffix(target, path.Ext(target)) + ".js"
		}
		return m[1] + `="./` + target + `"`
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
