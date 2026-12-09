// Package cjs turns CommonJS packages, which a browser cannot load, into ES
// modules. React is the main case: it is published as CommonJS only.
package cjs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// File is where Convert writes the module for specifier, relative to its
// output directory.
func File(specifier string) string {
	return specifier + ".js"
}

// Convert writes an ES module for each specifier, resolved among the unpacked
// packages in pkgDir, to outDir/File(specifier). The modules are made in one
// go, so that code they share, such as React itself for "react" and
// "react-dom/client", is loaded once, from a chunk of its own. Everything a
// module requires is included in it. production selects the production
// files of packages, and minifies.
//
// The names a module exports are found the way Node's cjs-module-lexer finds
// them, without running the code: from assignments to exports.name and from
// module.exports = require(...), followed.
func Convert(pkgDir, outDir string, specifiers []string, production bool) error {
	entries := make([]api.EntryPoint, 0, len(specifiers))
	for _, s := range specifiers {
		entries = append(entries, api.EntryPoint{InputPath: "udone-cjs:" + s, OutputPath: s})
	}
	result := api.Build(api.BuildOptions{
		EntryPointsAdvanced: entries,
		AbsWorkingDir:       pkgDir,
		NodePaths:           []string{pkgDir},
		Bundle:              true, Splitting: true, Write: true,
		Outdir: outDir, ChunkNames: "chunks/[name]-[hash]",
		Platform: api.PlatformBrowser, Format: api.FormatESModule,
		Conditions:       conditions(production),
		Define:           map[string]string{"process.env.NODE_ENV": strconv.Quote(environment(production))},
		LogLevel:         api.LogLevelSilent,
		MinifyWhitespace: production, MinifyIdentifiers: production, MinifySyntax: production,
		Plugins: []api.Plugin{{Name: "cjs", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `^udone-cjs:`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				return api.OnResolveResult{Path: strings.TrimPrefix(args.Path, "udone-cjs:"), Namespace: "udone-cjs"}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "udone-cjs"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				names, err := exports(b, args.Path, pkgDir, api.ResolveJSImportStatement, map[string]bool{})
				if err != nil {
					return api.OnLoadResult{}, err
				}
				contents := entry(args.Path, names)
				return api.OnLoadResult{Contents: &contents, Loader: api.LoaderJS, ResolveDir: pkgDir}, nil
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return errors.New(result.Errors[0].Text)
	}
	return nil
}

// Conditions are the `exports` conditions that select a package's
// development or production files; the browser condition is implied.
func conditions(production bool) []string {
	if production {
		return nil
	}
	return []string{"development"}
}

func environment(production bool) string {
	if production {
		return "production"
	}
	return "development"
}

// entry re-exports specifier: its module.exports as the default export, and
// each property found as a named export.
func entry(specifier string, names []string) string {
	from := strconv.Quote(specifier)
	var b strings.Builder
	b.WriteString("export { default } from " + from + ";\n")
	if len(names) > 0 {
		b.WriteString("export { " + strings.Join(names, ", ") + " } from " + from + ";\n")
	}
	return b.String()
}

var (
	// exports.name = and module.exports.name =
	assigned = regexp.MustCompile(`(?:^|[^.\w$])(?:module\.)?exports\.([A-Za-z_$][\w$]*)\s*=[^=]`)
	// Object.defineProperty(exports, "name"
	defined = regexp.MustCompile(`Object\.defineProperty\(\s*(?:module\.)?exports\s*,\s*["']([A-Za-z_$][\w$]*)["']`)
	// module.exports = { a, b: x }, also as esbuild annotates its CommonJS output
	literal = regexp.MustCompile(`module\.exports\s*=\s*\{([^{}]*)\}`)
	// module.exports = require("./x")
	reexport = regexp.MustCompile(`module\.exports\s*=\s*require\(\s*["']([^"']+)["']\s*\)`)
	key      = regexp.MustCompile(`^\s*([A-Za-z_$][\w$]*)\s*(?::|$)`)
)

// exports lists the names that the module specifier, resolved from dir, sets
// on its exports, sorted. Both branches of a condition count, so a package
// that picks its development or production build gives the names of both.
func exports(b api.PluginBuild, specifier, dir string, kind api.ResolveKind, seen map[string]bool) ([]string, error) {
	resolved := b.Resolve(specifier, api.ResolveOptions{ResolveDir: dir, Kind: kind})
	if len(resolved.Errors) > 0 {
		return nil, fmt.Errorf("%s: %s", specifier, resolved.Errors[0].Text)
	}
	if resolved.External || seen[resolved.Path] {
		return nil, nil
	}
	seen[resolved.Path] = true
	source, err := os.ReadFile(resolved.Path)
	if err != nil {
		return nil, err
	}
	text := string(source)
	found := map[string]bool{}
	for _, m := range assigned.FindAllStringSubmatch(text, -1) {
		found[m[1]] = true
	}
	for _, m := range defined.FindAllStringSubmatch(text, -1) {
		found[m[1]] = true
	}
	for _, m := range literal.FindAllStringSubmatch(text, -1) {
		for _, field := range strings.Split(m[1], ",") {
			if k := key.FindStringSubmatch(field); k != nil {
				found[k[1]] = true
			}
		}
	}
	for _, m := range reexport.FindAllStringSubmatch(text, -1) {
		names, err := exports(b, m[1], filepath.Dir(resolved.Path), api.ResolveJSRequireCall, seen)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			found[name] = true
		}
	}
	delete(found, "default")
	delete(found, "__esModule")
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}
