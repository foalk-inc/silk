package importmap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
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
	write(app, "tsconfig.json", `{"compilerOptions": {"paths": {"@/*": ["./src/*"]}}}`)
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

	made, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, []string{compat.CSSPlugin, compat.TSPlugin})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"greet": "greet@1.0.0/index.js"}, made.Imports, "an alias is not a package, and what a style sheet imports is not either")
}

func TestMake_CompatMissing(t *testing.T) {
	tests := map[string]struct {
		plugins []string
		want    string
	}{
		"no resolution": {plugins: []string{compat.CSSPlugin}, want: compat.TSPlugin},
		"no CSS import": {plugins: []string{compat.TSPlugin}, want: compat.CSSPlugin},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app, pkgDir := bundlerApp(t)
			c := jsx.Compiler{ImportSource: "react"}

			_, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, tt.plugins)

			assert.ErrorContains(t, err, tt.want)
		})
	}
}

// A package's style sheet is not a module, with the plugins or without.
func TestMake_PackageStyleSheet(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "greet", "style.css"), []byte(`p {}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "greet", "package.json"), []byte(`{"name": "greet", "version": "1.0.0"}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(`import "greet/style.css";`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, []string{compat.CSSPlugin})

	assert.ErrorContains(t, err, "a .css file of a package")
}
