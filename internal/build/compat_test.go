package build

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An app written for a bundler: the output holds only what a browser takes.
func TestBuild_Compat(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	app := testBuildApp(t, map[string]string{
		"index.html":       testPage,
		"package.json":     `{"udone": {"compilerOptions": {"paths": {"@/*": ["./src/*"]}}}}`,
		"src/main.tsx":     `import "greet"; import "./style.css"; import "./img/icon"; import { a } from "@/lib/a"; import { b } from "./old"; console.log(a, b);`,
		"src/lib/a.ts":     `export const a = 1;`,
		"src/old/index.js": `export { a as b } from "../lib/a";`,
		"src/style.css":    `p { color: red }`,
		"src/img/icon.ts":  `import logo from "../logo.svg"; console.log(logo);`,
		"src/logo.svg":     `<svg/>`,
	})
	plugins := []string{compat.CSSPlugin, compat.TSPlugin}
	recordPath := filepath.Join(app, "js.importmap.json")
	made, err := importmap.Read(recordPath)
	require.NoError(t, err)
	made.Plugins = plugins
	_, err = importmap.Write(recordPath, &made)
	require.NoError(t, err)
	out := filepath.Join(app, "dist")

	require.NoError(t, build(ctx, wasmtest.Helper(t).Production(), nil, app, out, "https://cdn.test/npm/", made.Lock, plugins))

	read := func(name string) string {
		content, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		require.NoError(t, err)
		return string(content)
	}
	_, main := readHashed(t, out, "src/main.js")
	assert.Contains(t, main, `"./style.css.js"`)
	assert.Contains(t, main, `console.log(1,1)`, "the alias and the folder's index are bundled")
	assert.NotContains(t, main, "lib/a")
	assert.Contains(t, read("src/old/index.js"), `"../lib/a.js"`, "a plain module, copied, has its imports rewritten")
	assert.Contains(t, read("src/style.css.js"), `new URL("./style.css", import.meta.url)`)
	assert.Contains(t, main, `"./logo.svg"`, "an asset's URL is its own, as copied")
	assert.NotContains(t, main, "logo.svg.js")
	assert.Equal(t, "<svg/>", read("src/logo.svg"))
}
