package compat

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testApp writes an app with the files the cases import.
func testApp(t *testing.T) string {
	t.Helper()
	app := t.TempDir()
	for name, content := range map[string]string{
		// With a comment and a trailing comma, as TypeScript allows.
		"tsconfig.json":               "{\n  // aliases\n  \"compilerOptions\": { \"paths\": { \"@/*\": [\"./src/*\"] }, },\n}",
		"src/App.tsx":                 "",
		"src/lib/utils.ts":            "",
		"src/components/index.ts":     "",
		"src/components/ui/b.tsx":     "",
		"src/index.css":               "",
		"src/card.module.css":         "",
		"src/data.json":               "{}",
		"node_modules/react/index.js": "",
	} {
		file := filepath.Join(app, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	return app
}

var all = Imports{TSResolution: true, CSSImport: true}

func TestImports_Rewrite(t *testing.T) {
	app := testApp(t)
	tests := map[string]struct {
		file string
		code string
		want string
	}{
		"without the extension":               {code: `import "./App";`, want: `import "./App.tsx";`},
		"a folder":                            {code: `import "./components";`, want: `import "./components/index.ts";`},
		"an alias":                            {code: `import "@/lib/utils";`, want: `import "./lib/utils.ts";`},
		"an alias from below":                 {file: "src/components/ui/b.tsx", code: `import "@/lib/utils";`, want: `import "../../lib/utils.ts";`},
		"a style sheet":                       {code: `import "./index.css";`, want: `import "./index.css.js";`},
		"import()":                            {code: `import("./App");`, want: `import("./App.tsx");`},
		"export from":                         {code: `export * from "./lib/utils";`, want: `export * from "./lib/utils.ts";`},
		"a package, even one in node_modules": {code: `import "react";`, want: `import "react";`},
		"nothing there":                       {code: `import "./missing";`, want: `import "./missing";`},
		"JSON said to be JSON":                {code: `import d from "./data.json" with { type: "json" }; d;`, want: `from "./data.json" with { type: "json" }`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.file == "" {
				tt.file = "src/main.tsx"
			}

			got, err := all.Rewrite(app, tt.file, tt.code)

			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
		})
	}
}

// What a browser would answer with a blank page is an error here.
func TestImports_Rewrite_Refused(t *testing.T) {
	app := testApp(t)
	tests := map[string]struct {
		code string
		want string
	}{
		"CSS modules": {code: `import s from "./card.module.css"; s;`, want: "CSS modules are not supported"},
		"JSON":        {code: `import d from "./data.json"; d;`, want: "not a module a browser can run"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := all.Rewrite(app, "src/main.tsx", tt.code)

			assert.ErrorContains(t, err, tt.want)
		})
	}
}

// The rest of the module is what the compiler made of it.
func TestImports_Rewrite_KeepsTheModule(t *testing.T) {
	code := `import { a } from "./lib/utils";
const unused = 1;
import.meta.hot?.accept();
export default function App() { return a; }
`

	got, err := all.Rewrite(testApp(t), "src/main.tsx", code)

	require.NoError(t, err)
	for _, want := range []string{`from "./lib/utils.ts"`, "unused = 1", "import.meta.hot?.accept()", "function App()", "as default"} {
		assert.Contains(t, got, want)
	}
}

// Each plugin allows its own kind of import, and the error names the one that
// is missing.
func TestImports_Rewrite_MissingPlugin(t *testing.T) {
	app := testApp(t)
	tests := map[string]struct {
		imports Imports
		code    string
		want    string
	}{
		"no extension":  {imports: Imports{CSSImport: true}, code: `import "./App";`, want: TSResolutionPlugin},
		"an alias":      {imports: Imports{CSSImport: true}, code: `import "@/lib/utils";`, want: TSResolutionPlugin},
		"a style sheet": {imports: Imports{TSResolution: true}, code: `import "./index.css";`, want: CSSImportPlugin},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := tt.imports.Rewrite(app, "src/main.tsx", tt.code)

			assert.ErrorContains(t, err, tt.want)
		})
	}
}
