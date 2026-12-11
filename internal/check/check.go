// Package check type-checks an app with TypeScript's own compiler, embedded
// in udone, without a tsconfig.json, node_modules or any file of udone's in
// the app. The compiler sees the app through a file system of udone's: the
// app's node_modules is the lock's package tree in the cache, and its
// tsconfig.json is one udone makes in memory from what dev and build use.
package check

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/importmap"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/bundled"
	"github.com/foalk-inc/udone/internal/tsgo/compiler"
	"github.com/foalk-inc/udone/internal/tsgo/diagnosticwriter"
	"github.com/foalk-inc/udone/internal/tsgo/locale"
	"github.com/foalk-inc/udone/internal/tsgo/scanner"
	"github.com/foalk-inc/udone/internal/tsgo/tsoptions"
	"github.com/foalk-inc/udone/internal/tsgo/vfs/osvfs"
)

// Config is what Check needs to know of the app.
type Config struct {
	AppDir string // absolute
	PkgDir string // the lock's package tree, laid out as node_modules is
	// JSXImportSource is the package whose jsx-runtime the app's JSX
	// compiles to, such as "react", or "@solidjs/web" for Solid's compiler,
	// or empty for none.
	JSXImportSource string
	// Aliases are the app's, as dev and build resolve them, with absolute
	// targets.
	Aliases map[string][]string
	Plugins []string // the app's, which may load one package in place of another
}

// configName is where the tsconfig.json udone makes seems to be. Nothing is
// written there.
const configName = ".udone-check.tsconfig.json"

// Check type-checks the app and returns one line per error, as
// "path:line:col: message", with paths relative to the app.
func Check(ctx context.Context, c Config) ([]string, error) {
	app := filepath.ToSlash(c.AppDir)
	tsconfig, err := tsconfigFor(c, app)
	if err != nil {
		return nil, err
	}
	fs := bundled.WrapFS(&overlay{
		FS:    osvfs.FS(),
		app:   app,
		tree:  filepath.ToSlash(c.PkgDir),
		files: map[string]string{app + "/" + configName: tsconfig},
	})
	host := compiler.NewCachedFSCompilerHost(app, fs, bundled.LibPath(), nil, nil, nil)
	config, diags := tsoptions.GetParsedCommandLineOfConfigFile(app+"/"+configName, nil, nil, host, nil)
	if len(diags) > 0 {
		return format(app, diags), nil
	}
	program := compiler.NewProgram(compiler.ProgramOptions{Config: config, Host: host})
	all := compiler.GetDiagnosticsOfAnyProgram(ctx, program, nil, false, program.GetBindDiagnostics, program.GetSemanticDiagnostics)
	return format(app, compiler.SortAndDeduplicateDiagnostics(all)), nil
}

// tsconfigFor is the tsconfig.json for the app at app, as udone compiles it.
func tsconfigFor(c Config, app string) (string, error) {
	options := map[string]any{
		"target":                     "esnext",
		"module":                     "esnext",
		"moduleResolution":           "bundler",
		"lib":                        []string{"esnext", "dom"},
		"types":                      []string{},
		"strict":                     true,
		"allowImportingTsExtensions": true, // udone serves "./Counter.tsx" as written
		"isolatedModules":            true, // files are compiled one at a time
		"noEmit":                     true,
		"skipLibCheck":               true,
	}
	switch c.JSXImportSource {
	case "":
	case "@solidjs/web":
		options["jsx"], options["jsxImportSource"] = "preserve", c.JSXImportSource
	default:
		options["jsx"], options["jsxImportSource"] = "react-jsx", c.JSXImportSource
	}
	paths := maps.Clone(c.Aliases)
	if slices.Contains(c.Plugins, importmap.PreactCompatPlugin) {
		if paths == nil {
			paths = map[string][]string{}
		}
		compat := app + "/node_modules/preact/compat"
		for _, name := range []string{"react", "react-dom"} {
			paths[name] = []string{compat}
			paths[name+"/*"] = []string{compat + "/*"}
		}
	}
	if len(paths) > 0 {
		options["paths"] = paths
	}
	content, err := json.Marshal(map[string]any{"compilerOptions": options, "include": []string{"src"}})
	return string(content), err
}

func format(app string, diags []*ast.Diagnostic) []string {
	var lines []string
	for _, d := range diags {
		message := diagnosticwriter.FlattenDiagnosticMessage(diagnosticwriter.WrapASTDiagnostic(d), "\n\t", locale.Default)
		if d.File() == nil {
			lines = append(lines, message)
			continue
		}
		line, character := scanner.GetECMALineAndUTF16CharacterOfPosition(d.File(), d.Pos())
		name := strings.TrimPrefix(d.File().FileName(), app+"/")
		lines = append(lines, fmt.Sprintf("%s:%d:%d: %s", name, line+1, int(character)+1, message))
	}
	return lines
}
