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

type testConfig struct {
	CompilerOptions map[string]any `json:"compilerOptions"`
	Include         []string       `json:"include"`
}

// readConfig reads the app's tsconfig.json, past its comment line.
func readConfig(tb testing.TB, app string) testConfig {
	tb.Helper()
	content, err := os.ReadFile(filepath.Join(app, "tsconfig.json"))
	require.NoError(tb, err)
	require.True(tb, strings.HasPrefix(string(content), "// Written by udone"))
	_, body, _ := strings.Cut(string(content), "\n")
	var config testConfig
	require.NoError(tb, json.Unmarshal([]byte(body), &config))
	return config
}

// testTrees is a cache holding the packages and types of one lock.
func testTrees(tb testing.TB) (packages, types string) {
	tb.Helper()
	cache := tb.TempDir()
	packages, types = filepath.Join(cache, "trees", "a"), filepath.Join(cache, "types", "a")
	apptest.Write(tb, filepath.Join(packages, "react", "index.js"), "")
	apptest.Write(tb, filepath.Join(types, "@types", "react", "index.d.ts"), "")
	apptest.Write(tb, filepath.Join(types, "@types", "scope__thing", "index.d.ts"), "")
	return packages, types
}

func TestWrite(t *testing.T) {
	app := t.TempDir()
	packages, types := testTrees(t)

	require.NoError(t, editor.Write(app, editor.Config{Packages: packages, Types: types, Framework: "react"}))

	assert.FileExists(t, filepath.Join(app, ".udone", "packages", "react", "index.js"))
	assert.FileExists(t, filepath.Join(app, ".udone", "types", "@types", "react", "index.d.ts"))
	ignore, err := os.ReadFile(filepath.Join(app, ".udone", ".gitignore"))
	require.NoError(t, err)
	assert.Equal(t, "*\n", string(ignore), "the directory must stay out of git")
	config := readConfig(t, app)
	assert.Equal(t, []string{"src"}, config.Include)
	assert.Equal(t, "react-jsx", config.CompilerOptions["jsx"])
	assert.Equal(t, "react", config.CompilerOptions["jsxImportSource"])
	assert.Equal(t, true, config.CompilerOptions["strict"])
	assert.Equal(t, map[string]any{
		"*":            []any{"./.udone/packages/*", "./.udone/types/@types/*"},
		"@scope/thing": []any{"./.udone/packages/@scope/thing", "./.udone/types/@types/scope__thing"},
	}, config.CompilerOptions["paths"])
}

func TestWrite_CompilerOptions(t *testing.T) {
	app := t.TempDir()
	packages, types := testTrees(t)

	err := editor.Write(app, editor.Config{Packages: packages, Types: types, Framework: "react", CompilerOptions: map[string]json.RawMessage{
		"strict":               json.RawMessage(`false`),
		"noUnusedLocals":       json.RawMessage(`true`),
		"paths":                json.RawMessage(`{"@/*": ["./src/*"]}`),
		"verbatimModuleSyntax": json.RawMessage(`true`),
	}})

	require.NoError(t, err)
	options := readConfig(t, app).CompilerOptions
	assert.Equal(t, false, options["strict"], "the app's options win")
	assert.Equal(t, true, options["noUnusedLocals"])
	assert.Equal(t, true, options["verbatimModuleSyntax"])
	paths, ok := options["paths"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, []any{"./src/*"}, paths["@/*"], "the app's paths are added")
	assert.Contains(t, paths, "*", "and udone's kept")
}

func TestWrite_CompilerOptions_BadPaths(t *testing.T) {
	err := editor.Write(t.TempDir(), editor.Config{Packages: t.TempDir(), Types: t.TempDir(), CompilerOptions: map[string]json.RawMessage{
		"paths": json.RawMessage(`["not", "a", "map"]`),
	}})

	assert.ErrorContains(t, err, "udone.compilerOptions.paths")
}

func TestWrite_Replaces(t *testing.T) {
	app := t.TempDir()
	cache := t.TempDir()
	for _, lock := range []string{"a", "b"} {
		apptest.Write(t, filepath.Join(cache, "trees", lock, lock+".js"), "")
	}

	for _, framework := range []string{"react", "preact"} {
		lock := map[string]string{"react": "a", "preact": "b"}[framework]
		require.NoError(t, editor.Write(app, editor.Config{
			Packages: filepath.Join(cache, "trees", lock), Types: filepath.Join(cache, "types", lock), Framework: framework,
		}))
	}

	assert.FileExists(t, filepath.Join(app, ".udone", "packages", "b.js"), "the links follow the lock")
	assert.NoFileExists(t, filepath.Join(app, ".udone", "packages", "a.js"))
	assert.Equal(t, "preact", readConfig(t, app).CompilerOptions["jsxImportSource"], "udone's own tsconfig.json is rewritten")
}

func TestWrite_NotUdones(t *testing.T) {
	app := t.TempDir()
	mine := `{"compilerOptions": {"strict": false}}`
	apptest.Write(t, filepath.Join(app, "tsconfig.json"), mine)

	err := editor.Write(app, editor.Config{Packages: t.TempDir(), Types: t.TempDir(), Framework: "react"})

	assert.ErrorIs(t, err, editor.ErrNotWritten)
	content, readErr := os.ReadFile(filepath.Join(app, "tsconfig.json"))
	require.NoError(t, readErr)
	assert.Equal(t, mine, string(content), "a tsconfig.json of the user's is never overwritten")
	_, linkErr := os.Readlink(filepath.Join(app, ".udone", "packages"))
	assert.NoError(t, linkErr, "the links are made all the same")
}

func TestWrite_Framework(t *testing.T) {
	tests := map[string]struct {
		framework string
		jsx       any
		source    any
	}{
		"solid":  {framework: "solid-js", jsx: "preserve", source: "solid-js"},
		"preact": {framework: "preact", jsx: "react-jsx", source: "preact"},
		"none":   {},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := t.TempDir()

			require.NoError(t, editor.Write(app, editor.Config{Packages: t.TempDir(), Types: t.TempDir(), Framework: tt.framework}))

			options := readConfig(t, app).CompilerOptions
			assert.Equal(t, tt.jsx, options["jsx"])
			assert.Equal(t, tt.source, options["jsxImportSource"])
		})
	}
}
