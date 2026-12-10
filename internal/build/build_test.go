package build

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
			Preload:   []string{"greet@1.0.0/index.js"},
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
		"src/main.tsx":          `import { hello } from "greet"; import Counter from "./parts/Counter.tsx"; console.log(hello, Counter);`,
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
	mainName, main := testHashed(t, out, "src/main.js")
	counterName, counter := testHashed(t, out, "src/parts/Counter.js")
	assert.ElementsMatch(t, []string{"index.html", "favicon.svg", mainName, counterName, "src/style.css", "vendor/vendor.css"}, built)

	assert.Contains(t, main, `from"./parts/Counter.js"`, "the output must be minified, and imports keep their names")
	assert.Contains(t, main, `from"greet"`, "package imports stay bare for the import map")
	assert.NotContains(t, counter, "import.meta.hot", "production code has no hot module code")
	style, err := os.ReadFile(filepath.Join(out, "src", "style.css"))
	require.NoError(t, err)
	assert.Equal(t, "p{color:red}\n", string(style))
	vendor, err := os.ReadFile(filepath.Join(out, "vendor", "vendor.css"))
	require.NoError(t, err)
	assert.Equal(t, "a { color: blue; }", string(vendor), "CSS outside src is copied as it is")

	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Equal(t, `<link rel="stylesheet" href="./src/style.css" />`+
		`<script type="importmap">{"imports":{`+
		`"./src/main.js":"./`+mainName+`","./src/parts/Counter.js":"./`+counterName+`",`+
		`"@solidjs/web":"https://cdn.test/npm/@solidjs/web@2.0.5/dist/web.js","greet":"https://cdn.test/npm/greet@1.0.0/index.js"},`+
		`"integrity":{"https://cdn.test/npm/greet@1.0.0/index.js":"sha384-x"}}</script>`+
		`<link rel="modulepreload" href="./`+counterName+`">`+
		`<link rel="modulepreload" href="https://cdn.test/npm/greet@1.0.0/index.js" integrity="sha384-x">`+
		`<script type="module" src="./`+mainName+`"></script><a href="https://example.test/">x</a>`, string(page))
}

// testHashed finds the module built as name in out under its hashed name, and
// checks the hash is that of its content. It gives the hashed name, relative
// to out, and the content.
func testHashed(tb testing.TB, out, name string) (hashed, content string) {
	tb.Helper()
	found, err := filepath.Glob(filepath.Join(out, filepath.FromSlash(strings.TrimSuffix(name, ".js")+".*.js")))
	require.NoError(tb, err)
	require.Len(tb, found, 1, name)
	b, err := os.ReadFile(found[0])
	require.NoError(tb, err)
	rel, err := filepath.Rel(out, found[0])
	require.NoError(tb, err)
	hashed = filepath.ToSlash(rel)
	require.Equal(tb, hashedName(name, b), hashed, "the name carries the hash of the content")
	return hashed, string(b)
}

func TestHashedName(t *testing.T) {
	a := hashedName("src/parts/Counter.js", []byte("a"))

	assert.Regexp(t, `^src/parts/Counter\.[0-9a-f]{8}\.js$`, a)
	assert.Equal(t, a, hashedName("src/parts/Counter.js", []byte("a")), "the same content, the same name")
	assert.NotEqual(t, a, hashedName("src/parts/Counter.js", []byte("b")), "other content, another name")
}

func TestBuild_Hashed(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	files := map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import "./a.ts"; import "greet"; import("./Lazy.tsx");`,
		"src/a.ts":     `export const a = 1;`,
		"src/Lazy.tsx": `export const lazy = 1;`,
	}
	build := func(files map[string]string) (main, a string) {
		app := testBuildApp(t, files)
		out := filepath.Join(app, "dist")
		require.NoError(t, Build(ctx, wasmtest.Helper(t).Production(), app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))
		main, _ = testHashed(t, out, "src/main.js")
		a, _ = testHashed(t, out, "src/a.js")
		assert.FileExists(t, filepath.Join(out, "src", "Lazy.js"), "a module only an import() reaches keeps its name")
		return main, a
	}

	main, a := build(files)
	files["src/a.ts"] = `export const a = 2;`
	main2, a2 := build(files)

	assert.NotEqual(t, a, a2, "a changed module gets a new name")
	assert.Equal(t, main, main2, "its importers keep theirs: the import map renames it")
}

func TestBuild_Languages(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   `<!-- importmap --><script type="module" src="/src/main.ts"></script>`,
		"src/main.ts":  `import { hello } from "greet"; import { double } from "./util.ts"; import Card from "./Card.jsx"; import "./plain.js"; const n: number = double(2); console.log(hello, Card, n);`,
		"src/util.ts":  `export const double = (n: number): number => n * 2;`,
		"src/Card.jsx": `export default function Card() { return <p>card</p>; }`,
		"src/plain.js": `console.log("plain");`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, Build(ctx, wasmtest.Helper(t).Production(), app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))

	mainName, main := testHashed(t, out, "src/main.js")
	assert.Contains(t, main, `from"./util.js"`)
	assert.Contains(t, main, `from"./Card.js"`)
	assert.Contains(t, main, `import"./plain.js"`)
	assert.NotContains(t, main, "number", "types must be stripped")
	_, card := testHashed(t, out, "src/Card.js")
	assert.Contains(t, card, `from"@solidjs/web"`, "JSX must be compiled by Solid")
	_, plain := testHashed(t, out, "src/plain.js")
	assert.Equal(t, `console.log("plain");`, plain, "plain JavaScript is copied as it is")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `src="./`+mainName+`"`)
}

func TestBuild_Preload(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":     testPage,
		"src/main.tsx":   `import "./a.ts"; import "./plain.js"; import "greet"; import("./Lazy.tsx");`,
		"src/a.ts":       `import "./deep/b.jsx"; export const a = 1;`,
		"src/deep/b.jsx": `export const b = 1;`,
		"src/plain.js":   `export const plain = 1;`,
		"src/Lazy.tsx":   `export const lazy = 1;`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, Build(ctx, wasmtest.Helper(t).Production(), app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))

	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	for _, want := range []string{"src/a.js", "src/deep/b.js", "src/plain.js"} {
		hashed, _ := testHashed(t, out, want)
		assert.Contains(t, string(page), `<link rel="modulepreload" href="./`+hashed+`">`)
	}
	assert.NotContains(t, string(page), "Lazy", "a module only an import() reaches loads when it is wanted")
	assert.NotContains(t, string(page), `modulepreload" href="./src/main.`, "the entry is the page's own script")
}

func TestBuild_SameOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import "./a.ts"; import "./a.jsx"; import "greet";`,
		"src/a.ts":     `export const a = 1;`,
		"src/a.jsx":    `export const a = 2;`,
	})

	err := Build(ctx, wasmtest.Helper(t).Production(), app, filepath.Join(app, "dist"), "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil)

	assert.ErrorContains(t, err, "both build to src/a.js")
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
	assert.Contains(t, string(page), `<link rel="modulepreload" href="./@udone/cjs.js"><link rel="modulepreload" href="./@udone/cjs/old.js">`,
		"the loader and the wrapper load first thing")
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

	assert.ErrorContains(t, err, "does not cover greet; run udone tidy", "a record from before the production map must be made again")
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

// A path through \\localhost\C$ is another volume than C: to Go, as a
// second drive is, so this needs no second drive.
func TestClearOut_OtherVolume(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("volumes are a Windows notion")
	}
	app := filepath.Join(t.TempDir(), "app")
	apptest.Write(t, filepath.Join(app, "src", "main.tsx"), "")
	out := filepath.Join(t.TempDir(), "site")
	unc := `\\localhost\` + strings.Replace(out, ":", "$", 1)
	if _, err := os.Stat(filepath.Dir(unc)); err != nil {
		t.Skip("no administrative share here:", err)
	}

	err := clearOut(app, unc)

	assert.NoError(t, err)
	assert.DirExists(t, out)
}

func TestRelativeImports(t *testing.T) {
	tests := map[string]struct {
		code    string
		want    string
		wantErr string
	}{
		"parent":         {code: `export { b } from "../b.tsx";`, want: `export { b } from "../b.js";`},
		"tsx":            {code: `import "./c.tsx";`, want: `import "./c.js";`},
		"ts":             {code: `import "./c.ts";`, want: `import "./c.js";`},
		"jsx":            {code: `import "./c.jsx";`, want: `import "./c.js";`},
		"js":             {code: `import "./c.js";`, want: `import "./c.js";`},
		"dynamic":        {code: `import("./d.ts")`, want: `import("./d.js")`},
		"minified":       {code: `import o from"./A.tsx";import"./c.ts";export{b}from"../b.js";`, want: `import o from"./A.js";import"./c.js";export{b}from"../b.js";`},
		"other file":     {code: `import "./e.css";`, want: `import "./e.css";`},
		"package":        {code: `import "solid-js/web";`, want: `import "solid-js/web";`},
		"string literal": {code: `const s = "./f";`, want: `const s = "./f";`},
		"extensionless":  {code: `import A from "./A";`, wantErr: `imports "./A" without its file name`},
		"directory":      {code: `import A from "./parts/";`, wantErr: `imports "./parts/" without its file name`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := relativeImports(tt.code)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}
