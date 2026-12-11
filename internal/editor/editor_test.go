package editor_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/editor"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// readOptions reads the compilerOptions of the .udone/tsconfig.json that
// Write wrote, past its comment line.
func readOptions(tb testing.TB, app string) map[string]any {
	tb.Helper()
	content, err := os.ReadFile(filepath.Join(app, ".udone", "tsconfig.json"))
	require.NoError(tb, err)
	require.True(tb, strings.HasPrefix(string(content), "// Written by udone"))
	_, body, _ := strings.Cut(string(content), "\n")
	var config struct {
		CompilerOptions map[string]any `json:"compilerOptions"`
		Include         []string       `json:"include"`
	}
	require.NoError(tb, json.Unmarshal([]byte(body), &config))
	assert.Equal(tb, []string{"../src"}, config.Include)
	return config.CompilerOptions
}

// TypeScript finds the packages through typeRoots, not paths, which the app's
// tsconfig.json, extending the file, would replace with its aliases: each
// import as declared in .udone/types, then the cache's packages.
func TestWrite(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"kit/package.json":      `{"exports": {"./button": {"types": "./types/button.d.ts"}}}`,
		"kit/types/button.d.ts": "export declare const Button: string;",
	})
	app := apptest.App(t, map[string]string{"src/main.ts": `import { Button } from "kit/button";`})

	_, err := editor.Write(app, editor.Config{PkgDir: tree})

	require.NoError(t, err)
	options := readOptions(t, app)
	assert.Equal(t, []any{"./types", filepath.ToSlash(tree), filepath.ToSlash(filepath.Join(tree, "@types"))}, options["typeRoots"])
	assert.NotContains(t, options, "paths")
	content, err := os.ReadFile(filepath.Join(app, ".udone", "types", "kit", "button.d.ts"))
	require.NoError(t, err)
	assert.Equal(t, `export * from "`+filepath.ToSlash(tree)+`/kit/types/button";`+"\n", string(content), "a subpath of exports, which typeRoots alone would not find")
}

// A module is declared as its declaration file exports.
func TestWrite_Declared(t *testing.T) {
	tests := map[string]struct {
		file        string
		declaration string
		want        string
	}{
		"export =":       {file: "kit/index.d.ts", declaration: "declare namespace K {}\nexport = K;", want: "import target = require(\"TREE/kit/index\");\nexport = target;\n"},
		"ES module":      {file: "kit/index.d.ts", declaration: "export declare const defaultValue: 1;", want: "export * from \"TREE/kit/index\";\n"},
		"with a default": {file: "kit/index.d.ts", declaration: "declare const c: {}; export default c;", want: "export * from \"TREE/kit/index\";\nexport { default } from \"TREE/kit/index\";\n"},
		".d.mts":         {file: "kit/index.d.mts", declaration: "export {};", want: "export * from \"TREE/kit/index.mjs\";\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tree := apptest.App(t, map[string]string{tt.file: tt.declaration})
			app := apptest.App(t, map[string]string{"src/main.ts": `import "kit";`})

			_, err := editor.Write(app, editor.Config{PkgDir: tree})

			require.NoError(t, err)
			content, err := os.ReadFile(filepath.Join(app, ".udone", "types", "kit.d.ts"))
			require.NoError(t, err)
			assert.Equal(t, strings.ReplaceAll(tt.want, "TREE", filepath.ToSlash(tree)), string(content))
		})
	}
}

// What preact/compat stands in for is declared under the name the app
// imports.
func TestWrite_PreactCompat(t *testing.T) {
	tree := apptest.App(t, map[string]string{"preact/compat.d.ts": "export {};"})
	app := apptest.App(t, map[string]string{"src/main.ts": `import "react";`})

	_, err := editor.Write(app, editor.Config{PkgDir: tree, Plugins: []string{importmap.PreactCompatPlugin}})

	require.NoError(t, err)
	content, err := os.ReadFile(filepath.Join(app, ".udone", "types", "react.d.ts"))
	require.NoError(t, err)
	assert.Equal(t, `export * from "`+filepath.ToSlash(tree)+`/preact/compat";`+"\n", string(content))
}

// A declaration no longer needed goes.
func TestWrite_PreactCompat_Removed(t *testing.T) {
	tree := apptest.App(t, map[string]string{"preact/compat.d.ts": ""})
	app := apptest.App(t, map[string]string{"src/main.ts": `import "react";`})
	_, err := editor.Write(app, editor.Config{PkgDir: tree, Plugins: []string{importmap.PreactCompatPlugin}})
	require.NoError(t, err)

	_, err = editor.Write(app, editor.Config{PkgDir: tree})

	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(app, ".udone", "types", "react.d.ts"))
}

func TestWrite_Again(t *testing.T) {
	app := t.TempDir()
	config := editor.Config{PkgDir: t.TempDir(), JSXImportSource: "react"}
	changed, err := editor.Write(app, config)
	require.NoError(t, err)
	assert.True(t, changed)

	changed, err = editor.Write(app, config)

	require.NoError(t, err)
	assert.False(t, changed)
}

func TestWrite_JSX(t *testing.T) {
	tests := map[string]struct {
		source string
		jsx    any
		want   any
	}{
		"solid":  {source: "@solidjs/web", jsx: "preserve", want: "@solidjs/web"},
		"preact": {source: "preact", jsx: "react-jsx", want: "preact"},
		"none":   {jsx: "react"}, // classic: React.createElement, or a /** @jsx */ pragma's function
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := t.TempDir()

			_, err := editor.Write(app, editor.Config{PkgDir: t.TempDir(), JSXImportSource: tt.source})

			require.NoError(t, err)
			options := readOptions(t, app)
			assert.Equal(t, tt.jsx, options["jsx"])
			assert.Equal(t, tt.want, options["jsxImportSource"])
		})
	}
}
