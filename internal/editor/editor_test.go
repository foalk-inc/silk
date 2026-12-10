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

// readConfig reads the tsconfig.json that Write keeps, past its comment line.
func readConfig(tb testing.TB, app string) map[string]any {
	tb.Helper()
	content, err := os.ReadFile(filepath.Join(app, editor.Dir, "tsconfig.json"))
	require.NoError(tb, err)
	_, body, ok := strings.Cut(string(content), "\n")
	require.True(tb, ok)
	require.True(tb, strings.HasPrefix(string(content), "//"))
	var config struct {
		CompilerOptions map[string]any `json:"compilerOptions"`
	}
	require.NoError(tb, json.Unmarshal([]byte(body), &config))
	return config.CompilerOptions
}

func TestWrite(t *testing.T) {
	app, cache := t.TempDir(), t.TempDir()
	packages, types := filepath.Join(cache, "trees", "a"), filepath.Join(cache, "types", "a")
	apptest.Write(t, filepath.Join(packages, "react", "index.js"), "")
	apptest.Write(t, filepath.Join(types, "@types", "react", "index.d.ts"), "")
	apptest.Write(t, filepath.Join(types, "@types", "scope__thing", "index.d.ts"), "")

	require.NoError(t, editor.Write(app, editor.Config{Packages: packages, Types: types, Framework: "react"}))

	assert.FileExists(t, filepath.Join(app, ".udone", "packages", "react", "index.js"))
	assert.FileExists(t, filepath.Join(app, ".udone", "types", "@types", "react", "index.d.ts"))
	ignore, err := os.ReadFile(filepath.Join(app, ".udone", ".gitignore"))
	require.NoError(t, err)
	assert.Equal(t, "*\n", string(ignore), "the directory must stay out of git")
	options := readConfig(t, app)
	assert.Equal(t, "react-jsx", options["jsx"])
	assert.Equal(t, "react", options["jsxImportSource"])
	assert.Equal(t, map[string]any{
		"*":            []any{"./packages/*", "./types/@types/*"},
		"@scope/thing": []any{"./packages/@scope/thing", "./types/@types/scope__thing"},
	}, options["paths"])
}

func TestWrite_FollowsTheLock(t *testing.T) {
	app, cache := t.TempDir(), t.TempDir()
	for _, lock := range []string{"a", "b"} {
		apptest.Write(t, filepath.Join(cache, "trees", lock, lock+".js"), "")
	}

	for _, lock := range []string{"a", "b"} {
		require.NoError(t, editor.Write(app, editor.Config{
			Packages: filepath.Join(cache, "trees", lock), Types: filepath.Join(cache, "types", lock),
		}))
	}

	assert.FileExists(t, filepath.Join(app, ".udone", "packages", "b.js"))
	assert.NoFileExists(t, filepath.Join(app, ".udone", "packages", "a.js"))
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

			options := readConfig(t, app)
			assert.Equal(t, tt.jsx, options["jsx"])
			assert.Equal(t, tt.source, options["jsxImportSource"])
		})
	}
}
