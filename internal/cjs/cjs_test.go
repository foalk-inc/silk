package cjs_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/cjs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testPackages is an unpacked tree with "old", a CommonJS package that picks
// its build by NODE_ENV the way React does, and "old-dom", which requires it.
func testPackages(tb testing.TB) string {
	tb.Helper()
	return apptest.App(tb, map[string]string{
		"old/package.json": `{"name":"old","main":"index.js"}`,
		"old/index.js": `if (process.env.NODE_ENV === "production") {
  module.exports = require("./prod.js");
} else {
  module.exports = require("./dev.js");
}`,
		"old/prod.js": `exports.useThing = () => "production";`,
		"old/dev.js": `"use strict";
exports.useThing = function () { return "development"; };
module.exports.version = "1";
Object.defineProperty(exports, "frozen", { value: true });
if (exports.useThing === undefined) {}`,
		"old-dom/package.json": `{"name":"old-dom","exports":{"./client":"./client.js"}}`,
		"old-dom/client.js":    `const old = require("old"); module.exports = { createRoot: () => old.useThing(), hydrate };`,
	})
}

func TestConvert(t *testing.T) {
	pkgDir, out := testPackages(t), t.TempDir()

	err := cjs.Convert(pkgDir, out, []string{"old", "old-dom/client"}, false)

	require.NoError(t, err)
	old := read(t, filepath.Join(out, cjs.File("old")))
	assert.Contains(t, old, "export {", "the names found must be exported")
	for _, name := range []string{"useThing", "version", "frozen"} {
		assert.Contains(t, old, name)
	}
	assert.NotContains(t, old, `"production"`, "the development build must be chosen")
	client := read(t, filepath.Join(out, filepath.FromSlash(cjs.File("old-dom/client"))))
	for _, name := range []string{"createRoot", "hydrate"} {
		assert.Contains(t, client, name)
	}

	chunks, err := os.ReadDir(filepath.Join(out, "chunks"))
	require.NoError(t, err)
	var holding int
	for _, chunk := range chunks {
		if strings.Contains(read(t, filepath.Join(out, "chunks", chunk.Name())), `"development"`) {
			holding++
		}
	}
	assert.Equal(t, 1, holding, "code the modules share must be in one chunk")
	assert.NotContains(t, client, `"development"`)
}

func TestConvert_Production(t *testing.T) {
	pkgDir, out := testPackages(t), t.TempDir()

	err := cjs.Convert(pkgDir, out, []string{"old", "old-dom/client"}, true)

	require.NoError(t, err)
	var all strings.Builder
	all.WriteString(read(t, filepath.Join(out, cjs.File("old"))))
	chunks, err := os.ReadDir(filepath.Join(out, "chunks"))
	require.NoError(t, err)
	for _, chunk := range chunks {
		all.WriteString(read(t, filepath.Join(out, "chunks", chunk.Name())))
	}
	assert.Contains(t, all.String(), `"production"`, "the production build must be chosen")
	assert.NotContains(t, all.String(), `"development"`)
	assert.NotContains(t, all.String(), "useThing = ", "the output must be minified")
}

func TestConvert_Unresolved(t *testing.T) {
	err := cjs.Convert(testPackages(t), t.TempDir(), []string{"missing"}, false)

	assert.ErrorContains(t, err, "missing")
}

func read(tb testing.TB, name string) string {
	tb.Helper()
	content, err := os.ReadFile(name)
	require.NoError(tb, err)
	return string(content)
}
