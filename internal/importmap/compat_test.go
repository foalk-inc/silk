package importmap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/viteenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bundlerApp is written as for a bundler, and imports no package but the one
// in pkgDir, behind an alias.
func bundlerApp(t *testing.T) (app, pkgDir string) {
	t.Helper()
	app, pkgDir = t.TempDir(), t.TempDir()
	write := func(dir, name, content string) {
		file := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	write(app, "index.html", `<script type="module" src="/src/main.ts"></script>`)
	write(app, "package.json", `{"udone": {"compilerOptions": {"paths": {"@/*": ["./src/*"]}}}}`)
	write(app, "src/main.ts", `import { a } from "@/lib/a"; import "./style.css"; console.log(a);`)
	write(app, "src/lib/a.ts", `export { greet as a } from "greet";`)
	write(app, "src/style.css", `@import "tailwindcss"; p { background: url("./missing.png") }`)
	write(pkgDir, "greet/package.json", `{"name": "greet", "version": "1.0.0", "exports": "./index.js"}`)
	write(pkgDir, "greet/index.js", `export const greet = 1;`)
	return app, pkgDir
}

func TestMake_Compat(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	c := jsx.Compiler{ImportSource: "react"}

	made, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, []string{compat.CSSPlugin, tailwind.Plugin, compat.TSPlugin})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"greet": "greet@1.0.0/index.js"}, made.Imports, "an alias is not a package, and what a style sheet imports is not either")
}

// All the plugins an app needs are named at once, with the field that turns
// them on.
func TestMake_NeedPlugins(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, []string{CommonJSPlugin})

	require.Error(t, err)
	assert.Equal(t, `the app needs plugins it does not have on:
  css-import     src/main.ts imports "./style.css", to import a style sheet from a module: import "./index.css"
  tailwind       src/style.css uses Tailwind, to compile Tailwind CSS 4
  ts-resolve     src/main.ts imports "@/lib/a", to import as TypeScript resolves: without extensions, of folders, and through the aliases in package.json
Turn them on in package.json:
  "udone": { "plugins": ["commonjs", "css-import", "tailwind", "ts-resolve"] }
What each one does: https://docs.udone.dev/plugins`, err.Error())
}

func TestMake_UnknownPlugin(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, []string{"tailwindcss"})

	assert.ErrorContains(t, err, `unknown plugin "tailwindcss" in udone.plugins; the plugins are:`)
	assert.ErrorContains(t, err, "\n  tailwind       compile Tailwind CSS 4")
}

// A package's style sheet is not a module, with the plugins or without.
func TestMake_PackageStyleSheet(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "greet", "style.css"), []byte(`p {}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "greet", "package.json"), []byte(`{"name": "greet", "version": "1.0.0"}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(`import "greet/style.css";`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, []string{compat.CSSPlugin, tailwind.Plugin, compat.TSPlugin})

	assert.ErrorContains(t, err, "a .css file of a package")
}

// A style sheet the page links is not among what the modules import, and
// needs the plugin all the same.
func TestMake_NeedPlugins_LinkedSheet(t *testing.T) {
	app, pkgDir := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "index.html"), []byte(`<link rel="stylesheet" href="/src/style.css"><script type="module" src="/src/main.ts"></script>`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(`console.log(1);`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "style.css"), []byte(`@import "tailwindcss";`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, nil)

	assert.ErrorContains(t, err, "tailwind       src/style.css uses Tailwind")
}

func TestMake_NeedPlugins_ViteEnv(t *testing.T) {
	app, pkgDir := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "index.html"), []byte(`<script type="module" src="/src/main.tsx"></script>`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.tsx"), []byte(`const api: string = import.meta.env.VITE_API; console.log(api);`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, nil)
	assert.ErrorContains(t, err, "vite-env       src/main.tsx reads import.meta.env, to read import.meta.env as Vite defines it")

	_, err = Make(t.Context(), c, c, app, pkgDir, nil, []string{viteenv.Plugin})
	assert.NoError(t, err)
}

// An asset needs no plugin, though esbuild has no loader for it.
func TestMake_Asset(t *testing.T) {
	app, pkgDir := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "index.html"), []byte(`<script type="module" src="/src/main.ts"></script>`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(`import logo from "./logo.svg"; console.log(logo);`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "logo.svg"), []byte(`<svg/>`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, nil)

	assert.NoError(t, err)
}
