package importmap_test

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecord_Head(t *testing.T) {
	made := importmap.Record{
		Imports: map[string]string{
			"greet":      "greet@1.0.0/index.js",
			"old":        "old@1.0.0/index.js",
			"old/client": "old@1.0.0/client.js",
		},
		Integrity: map[string]string{"greet@1.0.0/index.js": "sha384-x"},
		CommonJS:  []string{"old", "old/client"},
	}

	got, err := made.Head("https://cdn.test/npm/", "/esm/")

	require.NoError(t, err)
	mapJSON, ok := strings.CutPrefix(got, `<script type="importmap">`)
	require.True(t, ok, got)
	mapJSON, ok = strings.CutSuffix(mapJSON, `</script>`)
	require.True(t, ok, got)
	assert.JSONEq(t, `{
		"imports": {
			"greet": "https://cdn.test/npm/greet@1.0.0/index.js",
			"old": "/esm/old.js",
			"old/client": "/esm/old/client.js"
		},
		"integrity": {"https://cdn.test/npm/greet@1.0.0/index.js": "sha384-x"}
	}`, mapJSON)
	assert.NotContains(t, got, "process", "no package needs the shim")
}

func TestRecord_Head_Process(t *testing.T) {
	made := importmap.Record{Imports: map[string]string{}, Process: true}

	got, err := made.Head("https://cdn.test/npm/", "/esm/")

	require.NoError(t, err)
	assert.Equal(t, `<script type="importmap">{"imports":{},"integrity":{}}</script>`+
		`<script>globalThis.process = { env: { NODE_ENV: "development" } };</script>`, got)
}

func TestWrite(t *testing.T) {
	name := filepath.Join(t.TempDir(), "js.importmap.json")
	made := &importmap.Record{Lock: "lock-1", Imports: map[string]string{"greet": "greet@1.0.0/index.js"}}

	first, err := importmap.Write(name, made)
	require.NoError(t, err)
	second, err := importmap.Write(name, made)
	require.NoError(t, err)
	got, err := importmap.Read(name)
	require.NoError(t, err)

	assert.True(t, first)
	assert.False(t, second, "the same record must leave the file alone")
	assert.Equal(t, *made, got)
}

func TestMake_UnloadableRelativeImport(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	p, _ := npmtest.Package(t, "bare", "1.0.0", map[string]string{
		"package.json": `{"name":"bare","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export * from "./util";`, // no extension: a browser cannot load it
		"util.js":      `export const x = 1;`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
	app := apptest.App(t, map[string]string{"src/main.tsx": `import { x } from "bare"; console.log(x);`})

	_, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p})

	assert.ErrorContains(t, err, "cannot load as written")
}

func TestMake_Unresolved(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	p, _ := npmtest.Package(t, "kit", "1.0.0", map[string]string{
		"package.json": `{"name":"kit","version":"1.0.0","type":"module","exports":{"./button":"./button.js"}}`,
		"button.js":    `export const Button = 1;`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
	// The root of kit is not exported. esbuild only warns about an import()
	// that handles its own failure, but the browser would fail all the same.
	app := apptest.App(t, map[string]string{"src/main.tsx": `import("kit").then(console.log, console.error);`})

	_, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p})

	assert.EqualError(t, err, `src/main.tsx imports "kit", which no locked package provides`)
}

func TestMake_OptionalImportInPackage(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	p, _ := npmtest.Package(t, "lib", "1.0.0", map[string]string{
		"package.json": `{"name":"lib","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export const load = () => import("optional-peer").catch(() => null);`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
	app := apptest.App(t, map[string]string{"src/main.tsx": `import { load } from "lib"; load();`})

	made, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p})

	require.NoError(t, err, "the package handles the failure, and so does the browser")
	assert.Equal(t, map[string]string{"lib": "lib@1.0.0/index.js"}, made.Imports)
}

func TestMake_Process(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		index string
		want  bool
	}{
		"reads process.env": {index: `export const dev = process.env.NODE_ENV !== "production";`, want: true},
		"does not":          {index: `export const dev = true;`, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p, _ := npmtest.Package(t, "lib", "1.0.0", map[string]string{
				"package.json": `{"name":"lib","version":"1.0.0","type":"module","main":"index.js"}`,
				"index.js":     tt.index,
			})
			cache := t.TempDir()
			tree := filepath.Join(cache, "tree")
			require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
			app := apptest.App(t, map[string]string{"src/main.tsx": `import { dev } from "lib"; console.log(dev);`})

			made, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p})

			require.NoError(t, err)
			assert.Equal(t, tt.want, made.Process)
		})
	}
}

func TestMake_CommonJS(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	old, _ := npmtest.Package(t, "old", "1.0.0", map[string]string{
		"package.json": `{"name":"old","version":"1.0.0","main":"index.js"}`,
		"index.js":     `module.exports = require("./impl.js");`,
		"impl.js":      `exports.x = 1;`,
	})
	greet, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{
		"package.json": `{"name":"greet","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `import { x } from "old"; export const hello = x;`,
	})
	packages := []npm.Package{old, greet}
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, packages))
	app := apptest.App(t, map[string]string{"src/main.tsx": `import { hello } from "greet"; console.log(hello);`})

	made, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, packages)

	require.NoError(t, err)
	assert.Equal(t, []string{"old"}, made.CommonJS, "a package reaching CommonJS needs it converted too")
	assert.Equal(t, map[string]string{"greet": "greet@1.0.0/index.js", "old": "old@1.0.0/index.js"}, made.Imports)
	assert.Equal(t, []string{"greet@1.0.0/index.js"}, slices.Collect(maps.Keys(made.Integrity)),
		"the browser never loads the CommonJS files, so they need no hash")
}

func TestPackageName(t *testing.T) {
	tests := map[string]struct {
		specifier string
		want      string
	}{
		"plain":           {specifier: "greet", want: "greet"},
		"subpath":         {specifier: "greet/a/b", want: "greet"},
		"scoped":          {specifier: "@scope/greet", want: "@scope/greet"},
		"scoped, subpath": {specifier: "@scope/greet/a", want: "@scope/greet"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, importmap.PackageName(tt.specifier))
		})
	}
}
