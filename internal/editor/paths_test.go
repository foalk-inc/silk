package editor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// relative is what typePaths found, each declaration file relative to tree.
func relative(tree string, found map[string][]string) map[string]string {
	got := map[string]string{}
	for specifier, files := range found {
		got[specifier] = strings.TrimPrefix(files[0], filepath.ToSlash(tree)+"/")
	}
	return got
}

func TestTypePaths(t *testing.T) {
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

			got, err := typePaths(app, Config{PkgDir: tree})

			require.NoError(t, err)
			assert.Equal(t, tt.want, relative(tree, got)[tt.imported])
		})
	}
}

// What a declaration file imports is mapped too, however deep.
func TestTypePaths_Follows(t *testing.T) {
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

	got, err := typePaths(app, Config{PkgDir: tree, Dependencies: []string{"declared", "@types/kit"}, JSXImportSource: "jsx"})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"kit":             "kit/index.d.ts",
		"style":           "style/index.d.ts",
		"color":           "color/index.d.ts",
		"globals":         "globals/index.d.ts",
		"declared":        "declared/index.d.ts",
		"jsx":             "jsx/index.d.ts",
		"jsx/jsx-runtime": "jsx/jsx-runtime.d.ts",
	}, relative(tree, got))
}
