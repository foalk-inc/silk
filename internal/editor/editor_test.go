package editor_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/editor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testTree is the packages of one lock in a cache, holding the file name.
func testTree(tb testing.TB, cache, lock, name string) string {
	tb.Helper()
	tree := filepath.Join(cache, "trees", lock, "node_modules")
	apptest.Write(tb, filepath.Join(tree, name), "")
	return tree
}

// readOptions reads the compilerOptions of the app's tsconfig.json, past its
// comment line.
func readOptions(tb testing.TB, app string) map[string]any {
	tb.Helper()
	content, err := os.ReadFile(filepath.Join(app, "tsconfig.json"))
	require.NoError(tb, err)
	require.True(tb, strings.HasPrefix(string(content), "// Written by udone"))
	_, body, _ := strings.Cut(string(content), "\n")
	var config struct {
		CompilerOptions map[string]any `json:"compilerOptions"`
		Include         []string       `json:"include"`
	}
	require.NoError(tb, json.Unmarshal([]byte(body), &config))
	assert.Equal(tb, []string{"src"}, config.Include)
	return config.CompilerOptions
}

func TestWrite(t *testing.T) {
	app := t.TempDir()
	tree := testTree(t, t.TempDir(), "a", "a.js")

	require.NoError(t, editor.Write(app, editor.Config{PkgDir: tree, JSXImportSource: "react"}))

	assert.FileExists(t, filepath.Join(app, "node_modules", "a.js"))
	options := readOptions(t, app)
	assert.Equal(t, "react-jsx", options["jsx"])
	assert.Equal(t, "react", options["jsxImportSource"])
	assert.Equal(t, true, options["strict"])
	assert.NotContains(t, options, "paths")
}

func TestWrite_Again(t *testing.T) {
	app, cache := t.TempDir(), t.TempDir()
	first, second := testTree(t, cache, "a", "a.js"), testTree(t, cache, "b", "b.js")
	require.NoError(t, editor.Write(app, editor.Config{PkgDir: first, JSXImportSource: "react"}))

	require.NoError(t, editor.Write(app, editor.Config{PkgDir: second, JSXImportSource: "preact"}))

	assert.FileExists(t, filepath.Join(app, "node_modules", "b.js"), "the link follows the lock")
	assert.NoFileExists(t, filepath.Join(app, "node_modules", "a.js"))
	assert.FileExists(t, filepath.Join(first, "a.js"), "what the old link led to is untouched")
	assert.Equal(t, "preact", readOptions(t, app)["jsxImportSource"])
}

func TestWrite_NotUdones(t *testing.T) {
	app := t.TempDir()
	apptest.Write(t, filepath.Join(app, "node_modules", "mine.js"), "")
	mine := `{"compilerOptions": {"strict": false}}`
	apptest.Write(t, filepath.Join(app, "tsconfig.json"), mine)

	err := editor.Write(app, editor.Config{PkgDir: testTree(t, t.TempDir(), "a", "a.js")})

	require.ErrorContains(t, err, "node_modules was not made by udone")
	require.ErrorContains(t, err, "tsconfig.json was not written by udone")
	assert.FileExists(t, filepath.Join(app, "node_modules", "mine.js"))
	content, readErr := os.ReadFile(filepath.Join(app, "tsconfig.json"))
	require.NoError(t, readErr)
	assert.Equal(t, mine, string(content))
}

func TestWrite_CompilerOptions(t *testing.T) {
	app := t.TempDir()

	err := editor.Write(app, editor.Config{PkgDir: testTree(t, t.TempDir(), "a", "a.js"), CompilerOptions: map[string]json.RawMessage{
		"strict":         json.RawMessage(`false`),
		"noUnusedLocals": json.RawMessage(`true`),
	}})

	require.NoError(t, err)
	options := readOptions(t, app)
	assert.Equal(t, false, options["strict"], "the app's options win")
	assert.Equal(t, true, options["noUnusedLocals"])
}

func TestWrite_JSX(t *testing.T) {
	tests := map[string]struct {
		config editor.Config
		jsx    any
		source any
		paths  bool
	}{
		"solid":         {config: editor.Config{JSXImportSource: "@solidjs/web"}, jsx: "preserve", source: "@solidjs/web"},
		"preact":        {config: editor.Config{JSXImportSource: "preact"}, jsx: "react-jsx", source: "preact"},
		"preact-compat": {config: editor.Config{JSXImportSource: "preact", PreactCompat: true}, jsx: "react-jsx", source: "preact", paths: true},
		"none":          {},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := t.TempDir()
			tt.config.PkgDir = testTree(t, t.TempDir(), "a", "a.js")

			require.NoError(t, editor.Write(app, tt.config))

			options := readOptions(t, app)
			assert.Equal(t, tt.jsx, options["jsx"])
			assert.Equal(t, tt.source, options["jsxImportSource"])
			_, paths := options["paths"]
			assert.Equal(t, tt.paths, paths)
		})
	}
}
