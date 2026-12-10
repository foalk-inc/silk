package build

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testLock = `{"version":"5"}`

// testBuildApp is an app whose js.importmap.json was made from testLock and maps
// "greet", differently for development and production; files are relative to
// the app.
func testBuildApp(tb testing.TB, files map[string]string) string {
	tb.Helper()
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Map: importmap.Map{
			Imports:   map[string]string{"greet": "greet@1.0.0/dev.js"},
			Integrity: map[string]string{"greet@1.0.0/dev.js": "sha384-dev"},
		},
		Production: importmap.Map{
			Imports: map[string]string{
				"greet":        "greet@1.0.0/index.js",
				"@solidjs/web": "@solidjs/web@2.0.5/dist/web.js", // the compiler's import
			},
			Integrity: map[string]string{"greet@1.0.0/index.js": "sha384-x"},
		},
	}
	app := apptest.App(tb, files)
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(tb, err)
	return app
}

const testPage = `<link rel="stylesheet" href="/src/style.css" /><!-- importmap -->` +
	`<script type="module" src="/src/main.tsx"></script><a href="https://example.test/">x</a>`

func TestBuild(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":            testPage,
		"package.json":          `{}`,
		"js.lock":               testLock,
		".gitignore":            "dist",
		"favicon.svg":           "<svg/>",
		"src/main.tsx":          `import { hello } from "greet"; import Counter from "./parts/Counter"; console.log(hello, Counter);`,
		"src/parts/Counter.tsx": `export default function Counter() { return <p>1</p>; }`,
		"src/style.css":         `p { color: red; }`,
		"vendor/vendor.css":     `a { color: blue; }`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, Build(ctx, wasmtest.Helper(t).Production(), app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))

	var built []string
	require.NoError(t, filepath.WalkDir(out, func(name string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			rel, _ := filepath.Rel(out, name)
			built = append(built, filepath.ToSlash(rel))
		}
		return err
	}))
	assert.ElementsMatch(t, []string{"index.html", "favicon.svg", "src/main.js", "src/parts/Counter.js", "src/style.css", "vendor/vendor.css"}, built)

	main, err := os.ReadFile(filepath.Join(out, "src", "main.js"))
	require.NoError(t, err)
	assert.Contains(t, string(main), `from"./parts/Counter.js"`, "the output must be minified")
	assert.Contains(t, string(main), `from"greet"`, "package imports stay bare for the import map")
	counter, err := os.ReadFile(filepath.Join(out, "src", "parts", "Counter.js"))
	require.NoError(t, err)
	assert.NotContains(t, string(counter), "import.meta.hot", "production code has no hot module code")
	style, err := os.ReadFile(filepath.Join(out, "src", "style.css"))
	require.NoError(t, err)
	assert.Equal(t, "p{color:red}\n", string(style))
	vendor, err := os.ReadFile(filepath.Join(out, "vendor", "vendor.css"))
	require.NoError(t, err)
	assert.Equal(t, "a { color: blue; }", string(vendor), "CSS outside src is copied as it is")

	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Equal(t, `<link rel="stylesheet" href="./src/style.css" />`+
		`<script type="importmap">{"imports":{"@solidjs/web":"https://cdn.test/npm/@solidjs/web@2.0.5/dist/web.js","greet":"https://cdn.test/npm/greet@1.0.0/index.js"},`+
		`"integrity":{"https://cdn.test/npm/greet@1.0.0/index.js":"sha384-x"}}</script>`+
		`<script type="module" src="./src/main.js"></script><a href="https://example.test/">x</a>`, string(page))
}

func TestBuild_CommonJS(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock:    importmap.LockID([]byte(testLock)),
		Plugins: []string{importmap.CommonJSPlugin},
		Production: importmap.Map{
			Imports:   map[string]string{"old": "old@1.0.0/index.js"},
			Integrity: map[string]string{"old@1.0.0/index.js": "sha384-x"},
			CommonJS:  []string{"old"},
			Requires:  map[string]map[string]string{"old@1.0.0/index.js": {}},
			Exports:   map[string][]string{"old@1.0.0/index.js": {"hello"}},
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import { hello } from "old"; console.log(hello);`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	out := filepath.Join(app, "dist")

	err = Build(ctx, wasmtest.Helper(t).Production(), app, out, "https://cdn.test/npm/", made.Lock, made.Plugins)

	require.NoError(t, err)
	loader, err := os.ReadFile(filepath.Join(out, "@udone", "cjs.js"))
	require.NoError(t, err)
	assert.Contains(t, string(loader), `"prefix":"https://cdn.test/npm/"`, "the files load from the CDN as published")
	assert.Contains(t, string(loader), `"nodeEnv":"production"`, "packages must see the production environment")
	wrapper, err := os.ReadFile(filepath.Join(out, "@udone", "cjs", "old.js"))
	require.NoError(t, err)
	assert.Contains(t, string(wrapper), `export { _0 as hello };`)
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `"old":"./@udone/cjs/old.js"`)
}

func TestBuild_DevelopmentOnlyRecord(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock: importmap.LockID([]byte(testLock)),
		Map:  importmap.Map{Imports: map[string]string{"greet": "greet@1.0.0/dev.js"}},
	}
	app := apptest.App(t, map[string]string{"index.html": testPage, "src/main.tsx": `import "greet";`})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)

	err = Build(ctx, wasmtest.Helper(t).Production(), app, filepath.Join(app, "dist"), "https://cdn.test/npm/", made.Lock, nil)

	assert.ErrorContains(t, err, "does not cover greet; run install", "a record from before the production map must be made again")
}

func TestBuild_Record(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		main    string
		lock    string
		plugins []string
		remove  bool
		want    string
	}{
		"missing":         {main: `import "greet";`, lock: testLock, remove: true, want: "js.importmap.json is missing"},
		"from other lock": {main: `import "greet";`, lock: `{"version":"5","x":1}`, want: "another js.lock"},
		"not covering":    {main: `import "greet"; import "other";`, lock: testLock, want: "does not cover other"},
		"other plugins":   {main: `import "greet";`, lock: testLock, plugins: []string{"commonjs"}, want: "with other plugins"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := testBuildApp(t, map[string]string{"index.html": testPage, "src/main.tsx": tt.main, "dist/keep": "x"})
			if tt.remove {
				require.NoError(t, os.Remove(filepath.Join(app, "js.importmap.json")))
			}

			err := Build(ctx, wasmtest.Helper(t).Production(), app, filepath.Join(app, "dist"), "https://cdn.test/npm/", importmap.LockID([]byte(tt.lock)), tt.plugins)

			assert.ErrorContains(t, err, tt.want)
			assert.FileExists(t, filepath.Join(app, "dist", "keep"), "a failed build must leave the output alone")
		})
	}
}

func TestClearOut(t *testing.T) {
	tests := map[string]struct {
		out      string // relative to a directory holding "app"
		existing string // a file already in out
		kept     bool   // whether existing survives
		wantErr  bool
	}{
		"own directory, with files": {out: "app/dist", existing: "old.js"},
		"outside, new":              {out: "site"},
		"outside, with files":       {out: "site", existing: "notes.txt", kept: true},
		"the app":                   {out: "app", existing: "src/main.tsx", kept: true, wantErr: true},
		"above the app":             {out: ".", existing: "app/src/main.tsx", kept: true, wantErr: true},
		"inside sources":            {out: "app/src/dist", wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			app, out := filepath.Join(root, "app"), filepath.Join(root, filepath.FromSlash(tt.out))
			apptest.Write(t, filepath.Join(app, "src", "main.tsx"), "")
			if tt.existing != "" {
				apptest.Write(t, filepath.Join(out, filepath.FromSlash(tt.existing)), "x")
			}

			err := clearOut(app, out)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.DirExists(t, out)
			}
			if tt.existing != "" {
				_, statErr := os.Stat(filepath.Join(out, filepath.FromSlash(tt.existing)))
				assert.Equal(t, tt.kept, statErr == nil)
			}
		})
	}
}

func TestRelativeImports(t *testing.T) {
	tests := map[string]struct {
		code string
		want string
	}{
		"extensionless":  {code: `import A from "./A";`, want: `import A from "./A.js";`},
		"parent":         {code: `export { b } from "../b";`, want: `export { b } from "../b.js";`},
		"tsx":            {code: `import "./c.tsx";`, want: `import "./c.js";`},
		"dynamic":        {code: `import("./d")`, want: `import("./d.js")`},
		"minified":       {code: `import o from"./A";import"./c.tsx";export{b}from"../b";`, want: `import o from"./A.js";import"./c.js";export{b}from"../b.js";`},
		"other file":     {code: `import "./e.css";`, want: `import "./e.css";`},
		"package":        {code: `import "solid-js/web";`, want: `import "solid-js/web";`},
		"string literal": {code: `const s = "./f";`, want: `const s = "./f";`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, relativeImports(tt.code))
		})
	}
}
