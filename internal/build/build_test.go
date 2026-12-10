package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path"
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

// readHashed reads the file that the build wrote for name, relative to out,
// under a name that carries a hash of its content, as src/main.1a2b3c4d.js for
// src/main.js, and returns that name relative to out with it.
func readHashed(tb testing.TB, out, name string) (string, string) {
	tb.Helper()
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	found, err := filepath.Glob(filepath.Join(out, filepath.FromSlash(stem)) + ".????????" + ext)
	require.NoError(tb, err)
	require.Len(tb, found, 1, "one file for %s", name)
	content, err := os.ReadFile(found[0])
	require.NoError(tb, err)
	rel, err := filepath.Rel(out, found[0])
	require.NoError(tb, err)
	rel = filepath.ToSlash(rel)
	sum := sha256.Sum256(content)
	require.Equal(tb, stem+"."+hex.EncodeToString(sum[:4])+ext, rel, "the name carries the hash of the content")
	return rel, string(content)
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

	require.NoError(t, build(ctx, wasmtest.Helper(t).Production(), nil, app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))

	var built []string
	require.NoError(t, filepath.WalkDir(out, func(name string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			rel, _ := filepath.Rel(out, name)
			built = append(built, filepath.ToSlash(rel))
		}
		return err
	}))
	script, main := readHashed(t, out, "src/main.js")
	hashedStyle, hashedStyleCode := readHashed(t, out, "src/style.css")
	assert.ElementsMatch(t, []string{"index.html", "favicon.svg", script, "src/style.css", hashedStyle, "vendor/vendor.css"}, built,
		"the app's modules are bundled into the entry's file")
	assert.Contains(t, main, `from"greet"`, "package imports stay bare for the import map, and the output is minified")
	assert.NotContains(t, main, "Counter.js", "the app's own modules are in the file")
	assert.NotContains(t, main, "import.meta.hot", "production code has no hot module code")
	style, err := os.ReadFile(filepath.Join(out, "src", "style.css"))
	require.NoError(t, err)
	assert.Equal(t, "p{color:red}\n", string(style))
	assert.Equal(t, string(style), hashedStyleCode, "the style sheet is also under a name that carries its hash")
	vendor, err := os.ReadFile(filepath.Join(out, "vendor", "vendor.css"))
	require.NoError(t, err)
	assert.Equal(t, "a { color: blue; }", string(vendor), "CSS outside src is copied as it is")

	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Equal(t, `<link rel="stylesheet" href="./`+hashedStyle+`" />`+
		`<script type="importmap">{"imports":{"@solidjs/web":"https://cdn.test/npm/@solidjs/web@2.0.5/dist/web.js","greet":"https://cdn.test/npm/greet@1.0.0/index.js"},`+
		`"integrity":{"https://cdn.test/npm/greet@1.0.0/index.js":"sha384-x"}}</script>`+
		`<link rel="modulepreload" href="https://cdn.test/npm/greet@1.0.0/index.js" integrity="sha384-x">`+
		`<script type="module" src="./`+script+`"></script><a href="https://example.test/">x</a>`, string(page))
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

	require.NoError(t, build(ctx, wasmtest.Helper(t).Production(), nil, app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))

	script, main := readHashed(t, out, "src/main.js")
	assert.NotContains(t, main, "number", "types must be stripped")
	assert.Contains(t, main, `from"@solidjs/web"`, "JSX must be compiled by Solid")
	assert.Contains(t, main, `console.log("plain")`, "plain JavaScript is bundled too")
	assert.NotRegexp(t, `["']\.\.?/`, main, "no module is left to import")
	plain, err := os.ReadFile(filepath.Join(out, "src", "plain.js"))
	require.NoError(t, err)
	assert.Equal(t, `console.log("plain");`, string(plain), "plain JavaScript is copied as it is, for a URL may name it")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `src="./`+script+`"`)
}

func TestBuild_Preload(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import "./a.ts"; import "greet"; import("./Lazy.tsx");`,
		"src/a.ts":     `export const a = 1;`,
		"src/Lazy.tsx": `export const lazy = 1;`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(ctx, wasmtest.Helper(t).Production(), nil, app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))

	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `<link rel="modulepreload" href="https://cdn.test/npm/greet@1.0.0/index.js" integrity="sha384-x">`)
	assert.NotContains(t, string(page), `modulepreload" href="./`, "the entry's file, which holds the app, is the page's own script")
}

// The page's entries share modules, which must run once, so they are
// bundled together, and each entry's file loads that.
func TestBuild_Entries(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html": `<!-- importmap --><script type="module" src="/src/a.tsx"></script>` +
			`<script type="module" src="/src/b/b.ts"></script>`,
		"src/a.tsx":     `import { count } from "./shared.ts"; console.log("a", count()); await new Promise(() => {});`,
		"src/b/b.ts":    `import { count } from "../shared.ts"; console.log("b", count());`,
		"src/shared.ts": `let n = 0; export const count = () => ++n;`,
	})
	out := filepath.Join(app, "dist")

	require.NoError(t, build(ctx, wasmtest.Helper(t).Production(), nil, app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil))

	app, joined := readHashed(t, out, "@udone/app.js")
	assert.Equal(t, 1, strings.Count(joined, "++"), "the shared module is there once")
	assert.Less(t, strings.Index(joined, `"a"`), strings.Index(joined, `"b"`), "the entries run in the page's order")
	assert.Equal(t, 2, strings.Count(joined, ".catch(reportError)"),
		"each entry starts as its script would, though the one before awaits forever")
	a, aCode := readHashed(t, out, "src/a.js")
	assert.Equal(t, `import "../`+app+`";`, aCode)
	b, bCode := readHashed(t, out, "src/b/b.js")
	assert.Equal(t, `import "../../`+app+`";`, bCode)
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `<link rel="modulepreload" href="./`+app+`">`)
	assert.Contains(t, string(page), `<script type="module" src="./`+a+`"></script><script type="module" src="./`+b+`"></script>`)
}

func TestBuild_Modules(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		files   map[string]string // besides index.html, below src
		want    []string          // in src/main.js
		wantNot []string
		wantErr string
	}{
		"circular imports": {
			files: map[string]string{
				"main.tsx": `import { even } from "./even.ts"; console.log(even(4));`,
				"even.ts":  `import { odd } from "./odd.ts"; export function even(n: number): boolean { return n === 0 || odd(n - 1); }`,
				"odd.ts":   `import { even } from "./even.ts"; export function odd(n: number): boolean { return n !== 0 && even(n - 1); }`,
			},
			want:    []string{"===0", "!==0"},
			wantNot: []string{"even.", "odd."},
		},
		"import()": {
			files: map[string]string{
				"main.tsx": `const { lazy } = await import("./Lazy.tsx"); console.log(lazy);`,
				"Lazy.tsx": `export const lazy = "lazy module";`,
			},
			want:    []string{`"lazy module"`},
			wantNot: []string{"Lazy."},
		},
		"other files": {
			files: map[string]string{
				"main.tsx":       `import "./parts/Part.tsx"; import data from "./main.json" with { type: "json" }; console.log(data);`,
				"main.json":      `{}`,
				"parts/p.json":   `[]`,
				"parts/Part.tsx": `import data from "./p.json" with { type: "json" }; console.log(data);`,
			},
			want: []string{`from"./main.json"with{type:"json"}`, `from"./parts/p.json"with{type:"json"}`},
		},
		"import.meta.url": {
			files: map[string]string{
				"main.tsx":      `import { logo } from "./parts/logo.ts"; console.log(logo, import.meta.url);`,
				"parts/logo.ts": `export const logo = new URL("./logo.svg", import.meta.url).href;`,
			},
			want: []string{`new URL("./main.js",import.meta.url)`, `new URL("./parts/logo.js",import.meta.url)`},
		},
		"modules without import or export": {
			files: map[string]string{
				"main.tsx":      `import "./vendor/umd.js"; import("./side.js");`,
				"vendor/umd.js": `(function (root, f) { if (typeof module === "object" && module.exports) module.exports = f(); else root.Lib = f(); })(globalThis, () => 1);`,
				"side.js":       `console.log("side", this);`,
			},
			// Modules, as the browser runs them: module is a global, and this
			// is undefined.
			want:    []string{`typeof module=="object"`, `console.log("side",void 0)`},
			wantNot: []string{"exports:{}"},
		},
		"import.meta.resolve": {
			files: map[string]string{
				"main.tsx":       `import { data, pkg } from "./parts/where.ts"; console.log(data, pkg);`,
				"parts/where.ts": `export const data = import.meta.resolve("./x.json"); export const pkg = import.meta.resolve("greet");`,
			},
			// Against the module's own URL, but for a bare specifier, which
			// the import map resolves.
			want:    []string{`new URL("./parts/where.js",import.meta.url)`, `import.meta.resolve(`},
			wantNot: []string{`import.meta.resolve("./x.json")`},
		},
		"file names that are not ASCII": {
			files: map[string]string{
				"main.tsx": `import "./部品/a.ts"; import data from "./データ.json" with { type: "json" }; console.log(data);`,
				"部品/a.ts":  `console.log(import.meta.url);`,
				"データ.json": `{}`,
			},
			want: []string{`new URL("./部品/a.js",import.meta.url)`, `from"./データ.json"with{type:"json"}`},
		},
		"import.meta.url in a string": {
			files: map[string]string{"main.tsx": `console.log("import.meta.url", import.meta.url);`},
			want:  []string{`"import.meta.url"`, `new URL("./main.js",import.meta.url)`},
		},
		"package": {
			files: map[string]string{"main.tsx": `export { hello } from "greet";`},
			want:  []string{`from"greet"`},
		},
		"without the extension": {
			files:   map[string]string{"main.tsx": `import "./a";`, "a.ts": ``},
			wantErr: `src/main.tsx imports "./a", which a browser cannot load; add "ts-resolve"`,
		},
		"missing file": {
			files:   map[string]string{"main.tsx": `import "./gone.ts";`},
			wantErr: `"./gone.ts"`,
		},
		"outside the app": {
			files:   map[string]string{"main.tsx": `import "../../x.ts";`},
			wantErr: `"../../x.ts"`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"index.html": testPage}
			for name, content := range tt.files {
				files["src/"+name] = content
			}
			app := testBuildApp(t, files)
			out := filepath.Join(app, "dist")

			err := build(ctx, wasmtest.Helper(t).Production(), nil, app, out, "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			_, main := readHashed(t, out, "src/main.js")
			for _, want := range tt.want {
				assert.Contains(t, main, want)
			}
			for _, not := range tt.wantNot {
				assert.NotContains(t, main, not)
			}
		})
	}
}

func TestBuild_SameOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import "greet";`,
		"src/main.js":  `console.log("plain");`,
	})

	err := build(ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), "https://cdn.test/npm/", importmap.LockID([]byte(testLock)), nil)

	assert.ErrorContains(t, err, "both build to src/main.js")
}

func TestBuild_CommonJS(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	made := &importmap.Record{
		Lock:    importmap.LockID([]byte(testLock)),
		Plugins: []string{importmap.CommonJSPlugin},
		Production: importmap.Map{
			Imports:   map[string]string{"old": "old@1.0.0/index.js"},
			Integrity: map[string]string{"old@1.0.0/index.js": "sha384-x", "old@1.0.0/lib.js": "sha384-y"},
			CommonJS:  []string{"old"},
			Requires:  map[string]map[string]string{"old@1.0.0/index.js": {"./lib.js": "old@1.0.0/lib.js"}, "old@1.0.0/lib.js": {}},
			Exports:   map[string][]string{"old@1.0.0/index.js": {"hello"}},
			Fetch:     []string{"old@1.0.0/index.js", "old@1.0.0/lib.js"},
		},
	}
	app := apptest.App(t, map[string]string{
		"index.html":   testPage,
		"src/main.tsx": `import { hello } from "old"; console.log(hello);`,
	})
	_, err := importmap.Write(filepath.Join(app, "js.importmap.json"), made)
	require.NoError(t, err)
	out := filepath.Join(app, "dist")

	err = build(ctx, wasmtest.Helper(t).Production(), nil, app, out, "https://cdn.test/npm/", made.Lock, made.Plugins)

	require.NoError(t, err)
	loaderName, loader := readHashed(t, out, "@udone/cjs.js")
	assert.Contains(t, loader, `"prefix":"https://cdn.test/npm/"`, "the files load from the CDN as published")
	assert.Contains(t, loader, `"nodeEnv":"production"`, "packages must see the production environment")
	wrapperName, wrapper := readHashed(t, out, "@udone/cjs/old.js")
	assert.Contains(t, wrapper, `export { _0 as hello };`)
	assert.Contains(t, wrapper, `from "../`+path.Base(loaderName)+`"`, "the wrapper imports the loader by its hashed name")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(page), `"old":"./`+wrapperName+`"`)
	assert.Contains(t, string(page), `<link rel="modulepreload" href="./`+loaderName+`"><link rel="modulepreload" href="./`+wrapperName+`">`,
		"the loader and the wrapper load first thing")
	assert.Contains(t, string(page),
		`<link rel="preload" as="fetch" crossorigin href="https://cdn.test/npm/old@1.0.0/index.js" integrity="sha384-x">`+
			`<link rel="preload" as="fetch" crossorigin href="https://cdn.test/npm/old@1.0.0/lib.js" integrity="sha384-y">`,
		"the files the loader fetches load alongside the modules")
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

	err = build(ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), "https://cdn.test/npm/", made.Lock, nil)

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

			err := build(ctx, wasmtest.Helper(t).Production(), nil, app, filepath.Join(app, "dist"), "https://cdn.test/npm/", importmap.LockID([]byte(tt.lock)), tt.plugins)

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

// build is Build for a test that looks at the output and not the warnings.
func build(ctx context.Context, c compiler, styles styleCompiler, appDir, outDir, cdn, lockID string, plugins []string) error {
	_, err := Build(ctx, c, styles, appDir, outDir, "", cdn, lockID, plugins)
	return err
}
