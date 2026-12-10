package importmap_test

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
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

// mainPage loads src/main.tsx, the entry the walks start from.
const mainPage = `<script type="module" src="/src/main.tsx"></script>`

func TestRecord_BrowserMap(t *testing.T) {
	made := importmap.Map{
		Imports: map[string]string{
			"greet":      "greet@1.0.0/index.js",
			"old":        "old@1.0.0/index.js",
			"old/client": "old@1.0.0/client.js",
		},
		Integrity: map[string]string{"greet@1.0.0/index.js": "sha384-x"},
		CommonJS:  []string{"old", "old/client"},
	}

	got, err := made.BrowserMap("https://cdn.test/npm/", "/esm/")

	require.NoError(t, err)
	assert.JSONEq(t, `{
		"imports": {
			"greet": "https://cdn.test/npm/greet@1.0.0/index.js",
			"old": "/esm/old.js",
			"old/client": "/esm/old/client.js"
		},
		"integrity": {"https://cdn.test/npm/greet@1.0.0/index.js": "sha384-x"}
	}`, string(got))
}

func TestWrite(t *testing.T) {
	name := filepath.Join(t.TempDir(), "js.importmap.json")
	made := &importmap.Record{
		Lock: "lock-1", Map: importmap.Map{Imports: map[string]string{"greet": "greet@1.0.0/index.js"}},
	}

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
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": `import { x } from "bare"; console.log(x);`})

	_, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, []npm.Package{p})

	assert.ErrorContains(t, err, "cannot load as written")
}

func TestMake_Entry(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	greet, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{
		"package.json": `{"name":"greet","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export const hello = 1;`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{greet}))
	tests := map[string]string{
		"src/main.ts":  `import { hello } from "greet"; const n: number = hello; console.log(n);`,
		"src/main.jsx": `import { hello } from "greet"; console.log(hello);`,
		"src/main.js":  `import { hello } from "greet"; console.log(hello);`,
	}
	for file, source := range tests {
		t.Run(file, func(t *testing.T) {
			page := `<script type="module" src="/` + file + `"></script>`
			app := apptest.App(t, map[string]string{"index.html": page, file: source})

			made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, []npm.Package{greet})

			require.NoError(t, err)
			assert.Equal(t, "greet@1.0.0/index.js", made.Production.Imports["greet"])
		})
	}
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
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": `import("kit").then(console.log, console.error);`})

	_, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, []npm.Package{p})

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
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": `import { load } from "lib"; load();`})

	made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, []npm.Package{p})

	require.NoError(t, err, "the package handles the failure, and so does the browser")
	assert.Equal(t, map[string]string{"lib": "lib@1.0.0/index.js"}, made.Imports)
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
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": `import { hello } from "greet"; console.log(hello);`})

	made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, packages)

	require.NoError(t, err)
	assert.Equal(t, []string{"old"}, made.CommonJS, "a package reaching CommonJS needs it converted too")
	assert.Equal(t, map[string]string{"greet": "greet@1.0.0/index.js", "old": "old@1.0.0/index.js"}, made.Imports)
	assert.Equal(t, []string{"greet@1.0.0/index.js"}, slices.Collect(maps.Keys(made.Integrity)),
		"the browser never loads the CommonJS files, so they need no hash")
}

func TestMake_Production(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	p, _ := npmtest.Package(t, "dual", "1.0.0", map[string]string{
		"package.json": `{"name":"dual","version":"1.0.0","type":"module","exports":{".":{"development":"./dev.js","default":"./prod.js"}}}`,
		"dev.js":       `export const mode = "development";`,
		"prod.js":      `export const mode = "production";`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": `import { mode } from "dual"; console.log(mode);`})

	made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, []npm.Package{p})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"dual": "dual@1.0.0/dev.js"}, made.Imports)
	assert.Equal(t, []string{"dual@1.0.0/dev.js"}, slices.Collect(maps.Keys(made.Integrity)))
	assert.Equal(t, map[string]string{"dual": "dual@1.0.0/prod.js"}, made.Production.Imports)
	assert.Equal(t, []string{"dual@1.0.0/prod.js"}, slices.Collect(maps.Keys(made.Production.Integrity)),
		"the browser loads only the production file, and checks it")
}

// fakeCompiler returns the same code for every file.
type fakeCompiler struct{ code string }

func (f fakeCompiler) Compile(context.Context, string, []byte) (string, error) { return f.code, nil }

func TestMake_CompilesForEachBuild(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	p, _ := npmtest.Package(t, "tool", "1.0.0", map[string]string{
		"package.json":   `{"name":"tool","version":"1.0.0","type":"module","exports":{"./dev-runtime":"./dev-runtime.js","./runtime":"./runtime.js"}}`,
		"dev-runtime.js": `export const run = 1;`,
		"runtime.js":     `export const run = 2;`,
	})
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, []npm.Package{p}))
	app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": `export {};`})
	development := fakeCompiler{code: `import "tool/dev-runtime";`}
	production := fakeCompiler{code: `import "tool/runtime";`}

	made, err := importmap.Make(ctx, development, production, app, tree, []npm.Package{p})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"tool/dev-runtime": "tool@1.0.0/dev-runtime.js"}, made.Imports)
	assert.Equal(t, map[string]string{"tool/runtime": "tool@1.0.0/runtime.js"}, made.Production.Imports,
		"a production build imports what its own compiler emits")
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
