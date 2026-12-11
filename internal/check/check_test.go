package check_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// kit is a package with types, which re-exports a type of its own
// dependency, as many do.
var kit = map[string]string{
	"kit/package.json": `{"name":"kit","type":"module","exports":{".":{"types":"./index.d.ts","default":"./index.js"}}}`,
	"kit/index.d.ts":   `export { type Value } from "dep"; export declare function add(a: number, b: number): number;`,
	"dep/package.json": `{"name":"dep","types":"./index.d.ts"}`,
	"dep/index.d.ts":   `export type Value = { n: number };`,
}

func TestCheck(t *testing.T) {
	tests := map[string]struct {
		main string
		want []string
	}{
		"clean": {
			main: `import { add, type Value } from "kit"; const v: Value = { n: add(1, 2) }; console.log(v);`,
		},
		"type error": {
			main: "import { add } from \"kit\";\nconst n: string = add(1, 2);\nconsole.log(n);",
			want: []string{"src/main.ts:2:7: Type 'number' is not assignable to type 'string'."},
		},
		"type of a package's dependency": {
			main: `import type { Value } from "kit"; const v: Value = { n: "one" }; console.log(v);`,
			want: []string{"src/main.ts:1:54: Type 'string' is not assignable to type 'number'."},
		},
		"no such package": {
			main: `import { x } from "nope"; console.log(x);`,
			want: []string{"src/main.ts:1:19: Cannot find module 'nope' or its corresponding type declarations."},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tree := apptest.App(t, kit)
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCheck_WritesNothing(t *testing.T) {
	tree := apptest.App(t, kit)
	app := apptest.App(t, map[string]string{"src/main.ts": `import { add } from "kit"; add(1, 2);`})

	_, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree})

	require.NoError(t, err)
	entries, err := os.ReadDir(app)
	require.NoError(t, err)
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	assert.Equal(t, []string{"src"}, names, "no tsconfig.json, node_modules or .udone")
}

func TestCheck_JSX(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"ui/package.json": `{"name":"ui","exports":{"./jsx-runtime":{"types":"./jsx-runtime.d.ts"},"./jsx-dev-runtime":{"types":"./jsx-runtime.d.ts"}}}`,
		"ui/jsx-runtime.d.ts": `export namespace JSX { interface IntrinsicElements { div: { id?: string } } type Element = unknown }
export declare function jsx(type: unknown, props: unknown): JSX.Element;
export declare function jsxs(type: unknown, props: unknown): JSX.Element;`,
	})
	tests := map[string]struct {
		main string
		want []string
	}{
		"right props": {main: `export const page = <div id="a" />;`},
		"wrong props": {
			main: `export const page = <div id={1} />;`,
			want: []string{"src/main.tsx:1:26: Type 'number' is not assignable to type 'string'."},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.tsx": tt.main})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui"})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCheck_Aliases(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"src/main.ts":    `import { two } from "@/lib/two"; const s: string = two; console.log(s);`,
		"src/lib/two.ts": `export const two = 2;`,
	})

	got, err := check.Check(t.Context(), check.Config{
		AppDir: app, PkgDir: t.TempDir(),
		Aliases: map[string][]string{"@/*": {filepath.ToSlash(filepath.Join(app, "src")) + "/*"}},
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"src/main.ts:1:40: Type 'number' is not assignable to type 'string'."}, got,
		"the alias leads to the file, whose type is checked")
}

func TestCheck_PreactCompat(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"preact/package.json":        `{"name":"preact","types":"./index.d.ts"}`,
		"preact/index.d.ts":          `export declare const h: unknown;`,
		"preact/compat/package.json": `{"name":"preact-compat","types":"./index.d.ts"}`,
		"preact/compat/index.d.ts":   `export declare function useState<T>(v: T): [T, (v: T) => void];`,
	})
	app := apptest.App(t, map[string]string{"src/main.ts": `import { useState } from "react"; console.log(useState(0));`})
	tests := map[string]struct {
		plugins []string
		want    []string
	}{
		"with the plugin": {plugins: []string{importmap.PreactCompatPlugin}},
		"without it": {
			want: []string{"src/main.ts:1:26: Cannot find module 'react' or its corresponding type declarations."},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, Plugins: tt.plugins})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
