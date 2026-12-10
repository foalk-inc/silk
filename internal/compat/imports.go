// Package compat lets the app's own modules write imports that a browser does
// not take, each kind turned on by a plugin of its own:
//
//   - ts-resolution-compat: as TypeScript resolves them with moduleResolution
//     "bundler", without the extension, naming a folder for its index file, or
//     through the paths of tsconfig.json.
//   - css-import-compat: a style sheet, as bundlers allow, which adds it to the
//     page.
//
// Each import is rewritten to the file it means. Only the app's modules are
// rewritten; packages are served as published.
package compat

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// The names package.json enables the plugins by.
const (
	TSResolutionPlugin = "ts-resolution-compat"
	CSSImportPlugin    = "css-import-compat"
)

// Imports says which kinds of import an app's plugins allow.
type Imports struct {
	TSResolution bool
	CSSImport    bool
}

// Of returns what plugins allow.
func Of(plugins []string) Imports {
	return Imports{
		TSResolution: slices.Contains(plugins, TSResolutionPlugin),
		CSSImport:    slices.Contains(plugins, CSSImportPlugin),
	}
}

// Any reports whether modules need rewriting at all.
func (i Imports) Any() bool { return i.TSResolution || i.CSSImport }

// Needs names the plugins that an import of the app needs and i lacks. as is
// the specifier as written in importer, and target the file it resolves to,
// both named as slash paths from the same directory. with says the import
// has attributes, which make it the web's own kind of import.
func (i Imports) Needs(importer, as, target string, with bool) []string {
	var needs []string
	exact := strings.HasPrefix(as, ".") && path.Join(path.Dir(importer), as) == target
	if !i.TSResolution && !exact {
		needs = append(needs, TSResolutionPlugin)
	}
	if !i.CSSImport && !with && path.Ext(target) == ".css" {
		needs = append(needs, CSSImportPlugin)
	}
	return needs
}

// Missing is the error for an import that needs plugins the app does not have.
func Missing(file, as string, needs []string) error {
	return fmt.Errorf("%s imports %q, which a browser cannot load; add %q to udone.plugins in package.json", file, as, strings.Join(needs, `" and "`))
}

// probe marks a resolution that Resolve asked for, so that the OnResolve
// handlers it passes through leave it to esbuild.
type probe struct{}

// Probing reports whether args are of a resolution that Resolve asked for.
func Probing(args api.OnResolveArgs) bool {
	_, ok := args.PluginData.(probe)
	return ok
}

// Resolve resolves an import as a bundler would, tsconfig.json's aliases
// included, and returns the file of the app it means. It reports false for a
// package and for what resolves to nothing.
func Resolve(b api.PluginBuild, appDir string, args api.OnResolveArgs) (string, bool) {
	found := b.Resolve(args.Path, api.ResolveOptions{
		Kind: args.Kind, Importer: args.Importer, Namespace: args.Namespace, ResolveDir: args.ResolveDir, PluginData: probe{},
	})
	if len(found.Errors) > 0 || found.External {
		return "", false
	}
	rel, err := filepath.Rel(appDir, found.Path)
	if err != nil || !filepath.IsLocal(rel) || slices.Contains(strings.Split(filepath.ToSlash(rel), "/"), "node_modules") {
		return "", false
	}
	return found.Path, true
}

// moduleExts are the extensions of the files a browser can run, compiled or
// not.
var moduleExts = []string{".tsx", ".ts", ".jsx", ".js", ".mjs"}

// Rewrite points the imports in code, the compiled module of the app file
// named file, at the files they mean. A style sheet's import is pointed at the
// module StyleModule writes beside it. An import that needs a plugin the app
// does not have is an error.
func (i Imports) Rewrite(appDir, file, code string) (string, error) {
	dir := filepath.Dir(filepath.Join(appDir, filepath.FromSlash(file)))
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: code, ResolveDir: dir, Sourcefile: path.Base(file), Loader: api.LoaderJS},
		AbsWorkingDir: appDir,
		Bundle:        true, Write: false, TreeShaking: api.TreeShakingFalse,
		Platform: api.PlatformBrowser, Format: api.FormatESModule, Charset: api.CharsetUTF8,
		LogLevel: api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "compat", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if Probing(args) || args.Kind == api.ResolveEntryPoint {
					return api.OnResolveResult{}, nil
				}
				asWritten := api.OnResolveResult{Path: args.Path, External: true}
				target, ok := Resolve(b, appDir, args)
				if !ok {
					return asWritten, nil
				}
				rel, err := filepath.Rel(dir, target)
				if err != nil {
					return asWritten, err
				}
				inApp, err := filepath.Rel(appDir, target)
				if err != nil {
					return asWritten, err
				}
				if needs := i.Needs(file, args.Path, filepath.ToSlash(inApp), len(args.With) > 0); len(needs) > 0 {
					return asWritten, Missing(file, args.Path, needs)
				}
				specifier := filepath.ToSlash(rel)
				if !strings.HasPrefix(specifier, "../") {
					specifier = "./" + specifier
				}
				switch ext := path.Ext(specifier); {
				case strings.HasSuffix(specifier, ".module.css"):
					return asWritten, fmt.Errorf("imports %q: CSS modules are not supported", args.Path)
				case ext == ".css" && len(args.With) == 0:
					specifier += ".js"
				case !slices.Contains(moduleExts, ext) && len(args.With) == 0:
					return asWritten, fmt.Errorf("imports %q, which is not a module a browser can run", args.Path)
				}
				return api.OnResolveResult{Path: specifier, External: true}, nil
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	return string(result.OutputFiles[0].Contents), nil
}

// StyleModule is the module that importing the style sheet named name loads:
// it adds the sheet, which sits beside it, to the page.
func StyleModule(name string) string {
	return `const link = document.createElement("link");
link.rel = "stylesheet";
link.href = new URL("./` + name + `", import.meta.url).href;
document.head.append(link);
`
}
