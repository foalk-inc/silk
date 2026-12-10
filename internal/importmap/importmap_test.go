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

	got, err := made.Head("https://cdn.test/npm/", "/@udone/")

	require.NoError(t, err)
	mapJSON, ok := strings.CutPrefix(got, `<script type="importmap">`)
	require.True(t, ok, got)
	mapJSON, ok = strings.CutSuffix(mapJSON, `</script>`)
	require.True(t, ok, got)
	assert.JSONEq(t, `{
		"imports": {
			"greet": "https://cdn.test/npm/greet@1.0.0/index.js",
			"old": "/@udone/cjs/old.js",
			"old/client": "/@udone/cjs/old/client.js"
		},
		"integrity": {"https://cdn.test/npm/greet@1.0.0/index.js": "sha384-x"}
	}`, mapJSON)
	assert.NotContains(t, got, "process", "no package needs the shim")
}

func TestRecord_Head_Process(t *testing.T) {
	made := importmap.Record{Imports: map[string]string{}, Process: true}

	got, err := made.Head("https://cdn.test/npm/", "/@udone/")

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

	_, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p}, nil)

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

	_, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p}, nil)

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

	made, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p}, nil)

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

			made, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, []npm.Package{p}, nil)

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
		"impl.js":      `exports.x = 1; Object.defineProperty(exports, "y", { value: 2 }); exports.default = 3; try { require("missing"); } catch {}`,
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

	t.Run("without the plugin", func(t *testing.T) {
		_, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, packages, nil)

		assert.ErrorContains(t, err, `imports "old", which is CommonJS; add "commonjs" to udone.plugins`)
	})

	t.Run("unknown plugin", func(t *testing.T) {
		_, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, packages, []string{"comonjs"})

		assert.ErrorContains(t, err, `unknown plugin "comonjs"`)
	})

	t.Run("with the plugin", func(t *testing.T) {
		made, err := importmap.Make(ctx, wasmtest.Helper(t), app, tree, packages, []string{importmap.CommonJSPlugin})

		require.NoError(t, err)
		assert.Equal(t, []string{"old"}, made.CommonJS, "a package reaching CommonJS needs the loader too")
		assert.Equal(t, []string{importmap.CommonJSPlugin}, made.Plugins)
		assert.Equal(t, map[string]string{"greet": "greet@1.0.0/index.js", "old": "old@1.0.0/index.js"}, made.Imports)
		assert.ElementsMatch(t, []string{"greet@1.0.0/index.js", "old@1.0.0/index.js", "old@1.0.0/impl.js"},
			slices.Collect(maps.Keys(made.Integrity)), "the loader fetches the CommonJS files with their hash")
		assert.Equal(t, map[string]map[string]string{
			"old@1.0.0/index.js": {"./impl.js": "old@1.0.0/impl.js"},
			"old@1.0.0/impl.js":  {}, // the missing optional require throws in the browser too
		}, made.Requires)
		assert.Equal(t, map[string][]string{"old@1.0.0/index.js": {"x", "y"}}, made.Exports,
			"a file that replaces its exports with another's has that file's names")
	})
}

func TestRecord_Wrapper(t *testing.T) {
	made := importmap.Record{
		Imports:  map[string]string{"old": "old@1.0.0/index.js", "@scope/old/client": "@scope/old@1.0.0/client.js"},
		CommonJS: []string{"@scope/old/client", "old"},
		Exports:  map[string][]string{"old@1.0.0/index.js": {"x", "y"}},
	}
	tests := map[string]struct {
		specifier string
		want      []string
	}{
		"with names": {specifier: "old", want: []string{
			`import { load } from "../cjs.js";`,
			`const m = await load("old@1.0.0/index.js");`,
			`const _0 = m.x;`, `const _1 = m.y;`, `export { _0 as x, _1 as y };`,
		}},
		"deeper, without names": {specifier: "@scope/old/client", want: []string{
			`import { load } from "../../../cjs.js";`,
			`const m = await load("@scope/old@1.0.0/client.js");`,
		}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := made.Wrapper(tt.specifier)

			require.True(t, ok)
			for _, line := range tt.want {
				assert.Contains(t, got, line)
			}
			assert.Contains(t, got, "export default ")
		})
	}

	_, ok := made.Wrapper("greet")
	assert.False(t, ok, "only CommonJS specifiers have a wrapper")
}

func TestRecord_Loader(t *testing.T) {
	made := importmap.Record{
		Integrity: map[string]string{"old@1.0.0/index.js": "sha384-a", "greet@1.0.0/index.js": "sha384-b"},
		Requires:  map[string]map[string]string{"old@1.0.0/index.js": {"greet": "greet@1.0.0/index.js"}},
	}

	got, err := made.Loader("https://cdn.test/npm/")

	require.NoError(t, err)
	config, _, ok := strings.Cut(got, "\n")
	require.True(t, ok)
	assert.Equal(t, `const config = {"integrity":{"old@1.0.0/index.js":"sha384-a"},"prefix":"https://cdn.test/npm/",`+
		`"requires":{"old@1.0.0/index.js":{"greet":"greet@1.0.0/index.js"}}};`, config,
		"ES modules load through the import map, which has their hash")
	assert.Contains(t, got, "export async function load(")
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
