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

// readOptions reads the compilerOptions of the app's tsconfig.json, past its
// comment line.
func readOptions(tb testing.TB, app string) map[string]any {
	tb.Helper()
	content, err := os.ReadFile(filepath.Join(app, "tsconfig.json"))
	require.NoError(tb, err)
	require.True(tb, strings.HasPrefix(string(content), "// Written by udone"))
	_, body, _ := strings.Cut(string(content), "\n")
	var config struct {
		CompilerOptions map[string]any `json:"compilerOptions"`
		Include         []string       `json:"include"`
	}
	require.NoError(tb, json.Unmarshal([]byte(body), &config))
	assert.Equal(tb, []string{"src"}, config.Include)
	return config.CompilerOptions
}

// paths is what the app's tsconfig.json maps, each target relative to tree.
func paths(tb testing.TB, app, tree string) map[string]string {
	tb.Helper()
	mapped, ok := readOptions(tb, app)["paths"].(map[string]any)
	require.True(tb, ok)
	got := map[string]string{}
	for specifier, targets := range mapped {
		list, ok := targets.([]any)
		require.True(tb, ok)
		require.Len(tb, list, 1)
		target, ok := list[0].(string)
		require.True(tb, ok)
		got[specifier] = strings.TrimPrefix(target, filepath.ToSlash(tree)+"/")
	}
	return got
}

func TestWrite_Paths(t *testing.T) {
	tests := map[string]struct {
		files    map[string]string // the packages
		imported string
		want     string // the file the import maps to; empty for none
	}{
		"types field": {
			files:    map[string]string{"kit/package.json": `{"types":"./types/kit.d.ts"}`, "kit/types/kit.d.ts": ""},
			imported: "kit",
			want:     "kit/types/kit.d.ts",
		},
		"beside main": {
			files:    map[string]string{"kit/package.json": `{"main":"lib.js"}`, "kit/lib.js": "", "kit/lib.d.ts": ""},
			imported: "kit",
			want:     "kit/lib.d.ts",
		},
		"index": {
			files:    map[string]string{"kit/package.json": `{}`, "kit/index.d.ts": ""},
			imported: "kit",
			want:     "kit/index.d.ts",
		},
		"subpath without exports": {
			files:    map[string]string{"kit/package.json": `{}`, "kit/button/index.d.ts": ""},
			imported: "kit/button",
			want:     "kit/button/index.d.ts",
		},
		"exports with a types condition": {
			files: map[string]string{
				"kit/package.json": `{"exports":{"./cors":{"types":"./types/cors.d.ts","import":"./cors.js"}}}`,
				"kit/cors.js":      "", "kit/types/cors.d.ts": "",
			},
			imported: "kit/cors",
			want:     "kit/types/cors.d.ts",
		},
		"nested conditions": {
			files: map[string]string{
				"kit/package.json": `{"exports":{"import":{"types":"./esm.d.mts","default":"./esm.mjs"},"require":"./cjs.js"}}`,
				"kit/esm.d.mts":    "", "kit/cjs.d.ts": "",
			},
			imported: "kit",
			want:     "kit/esm.d.mts",
		},
		"pattern": {
			files: map[string]string{
				"kit/package.json":      `{"exports":{"./*":"./dist/*.js","./icons/*":"./icons/*.js"}}`,
				"kit/icons/check.js":    "",
				"kit/icons/check.d.ts":  "",
				"kit/dist/icons/x.d.ts": "",
			},
			imported: "kit/icons/check",
			want:     "kit/icons/check.d.ts",
		},
		"not exported": {
			files:    map[string]string{"kit/package.json": `{"exports":{".":"./index.js"}}`, "kit/secret.d.ts": ""},
			imported: "kit/secret",
		},
		"the @types package": {
			files: map[string]string{
				"kit/package.json": `{"main":"index.js"}`, "kit/index.js": "",
				"@types/kit/package.json": `{"types":"index.d.ts"}`, "@types/kit/index.d.ts": "",
			},
			imported: "kit",
			want:     "@types/kit/index.d.ts",
		},
		"the @types package of a scoped name": {
			files:    map[string]string{"@scope/kit/package.json": `{}`, "@types/scope__kit/index.d.ts": ""},
			imported: "@scope/kit",
			want:     "@types/scope__kit/index.d.ts",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tree := apptest.App(t, tt.files)
			app := apptest.App(t, map[string]string{"src/main.ts": `import { x } from "` + tt.imported + `";`})

			_, err := editor.Write(app, editor.Config{PkgDir: tree})

			require.NoError(t, err)
			assert.Equal(t, tt.want, paths(t, app, tree)[tt.imported])
		})
	}
}

// What a declaration file imports is mapped too, however deep.
func TestWrite_Paths_Follows(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"kit/index.d.ts":        `/// <reference types="globals" />` + "\n" + `export * from "./more.js";`,
		"kit/more.d.ts":         `import type { Style } from "style"; export declare const s: Style;`,
		"style/index.d.ts":      `export type Style = import("color").Color;`,
		"color/index.d.ts":      `export type Color = string;`,
		"globals/index.d.ts":    ``,
		"declared/index.d.ts":   ``,
		"unrelated/index.d.ts":  ``,
		"jsx/jsx-runtime.d.ts":  ``,
		"jsx/index.d.ts":        ``,
		"@types/kit/index.d.ts": ``,
	})
	app := apptest.App(t, map[string]string{"src/main.ts": `import "kit";`})

	_, err := editor.Write(app, editor.Config{PkgDir: tree, Dependencies: []string{"declared", "@types/kit"}, JSXImportSource: "jsx"})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"kit":             "kit/index.d.ts",
		"style":           "style/index.d.ts",
		"color":           "color/index.d.ts",
		"globals":         "globals/index.d.ts",
		"declared":        "declared/index.d.ts",
		"jsx":             "jsx/index.d.ts",
		"jsx/jsx-runtime": "jsx/jsx-runtime.d.ts",
	}, paths(t, app, tree))
}

func TestWrite_PreactCompat(t *testing.T) {
	tree := apptest.App(t, map[string]string{"preact/compat.d.ts": ""})
	app := apptest.App(t, map[string]string{"src/main.ts": `import "react";`})

	_, err := editor.Write(app, editor.Config{PkgDir: tree, Plugins: []string{importmap.PreactCompatPlugin}})

	require.NoError(t, err)
	assert.Equal(t, "preact/compat.d.ts", paths(t, app, tree)["react"])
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

func TestWrite_NotUdones(t *testing.T) {
	mine := `{"compilerOptions": {"strict": false}}`
	app := apptest.App(t, map[string]string{"tsconfig.json": mine})

	_, err := editor.Write(app, editor.Config{PkgDir: t.TempDir()})

	require.ErrorContains(t, err, "was not written by udone")
	content, readErr := os.ReadFile(filepath.Join(app, "tsconfig.json"))
	require.NoError(t, readErr)
	assert.Equal(t, mine, string(content))
}

func TestWrite_CompilerOptions(t *testing.T) {
	tree := apptest.App(t, map[string]string{"kit/index.d.ts": ""})
	app := t.TempDir()

	_, err := editor.Write(app, editor.Config{PkgDir: tree, Dependencies: []string{"kit"}, CompilerOptions: map[string]json.RawMessage{
		"strict":         json.RawMessage(`false`),
		"noUnusedLocals": json.RawMessage(`true`),
		"paths":          json.RawMessage(`{"@/*": ["./src/*"]}`),
	}})

	require.NoError(t, err)
	options := readOptions(t, app)
	assert.Equal(t, false, options["strict"], "the app's options win")
	assert.Equal(t, true, options["noUnusedLocals"])
	got := paths(t, app, tree)
	assert.Equal(t, "./src/*", got["@/*"], "the app's paths are added")
	assert.Equal(t, "kit/index.d.ts", got["kit"], "and udone's kept")
}

func TestWrite_CompilerOptions_BadPaths(t *testing.T) {
	_, err := editor.Write(t.TempDir(), editor.Config{PkgDir: t.TempDir(), CompilerOptions: map[string]json.RawMessage{
		"paths": json.RawMessage(`["not", "a", "map"]`),
	}})

	assert.ErrorContains(t, err, "udone.compilerOptions.paths")
}

func TestWrite_CompilerOptions_JSX(t *testing.T) {
	for _, key := range []string{"jsx", "jsxImportSource", "jsxFactory", "jsxFragmentFactory"} {
		t.Run(key, func(t *testing.T) {
			app := t.TempDir()

			_, err := editor.Write(app, editor.Config{PkgDir: t.TempDir(), JSXImportSource: "react", CompilerOptions: map[string]json.RawMessage{
				key: json.RawMessage(`"hono/jsx/dom"`),
			}})

			assert.ErrorContains(t, err, "udone.compilerOptions."+key)
			assert.NoFileExists(t, filepath.Join(app, "tsconfig.json"))
		})
	}
}

func TestWrite_JSX(t *testing.T) {
	tests := map[string]struct {
		source string
		jsx    any
		want   any
	}{
		"solid":  {source: "@solidjs/web", jsx: "preserve", want: "@solidjs/web"},
		"preact": {source: "preact", jsx: "react-jsx", want: "preact"},
		"none":   {},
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
