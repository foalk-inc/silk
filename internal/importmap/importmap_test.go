package importmap_test

import (
	"context"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/silk/internal/apptest"
	"github.com/foalk-inc/silk/internal/importmap"
	"github.com/foalk-inc/silk/internal/npm"
	"github.com/foalk-inc/silk/internal/npm/npmtest"
	"github.com/foalk-inc/silk/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecord_BrowserMap(t *testing.T) {
	made := importmap.Record{
		Imports:   map[string]string{"greet": "greet@1.0.0/index.js"},
		Integrity: map[string]string{"greet@1.0.0/index.js": "sha384-x"},
	}

	got, err := made.BrowserMap("https://cdn.test/npm/")

	require.NoError(t, err)
	assert.JSONEq(t, `{
		"imports": {"greet": "https://cdn.test/npm/greet@1.0.0/index.js"},
		"integrity": {"https://cdn.test/npm/greet@1.0.0/index.js": "sha384-x"}
	}`, string(got))
}

func TestWrite(t *testing.T) {
	name := filepath.Join(t.TempDir(), "js.importmap.json")
	made := &importmap.Record{Lock: "lock-1", Imports: map[string]string{"greet": "greet@1.0.0/index.js"}}

	first, err := importmap.Write(name, made)
	require.NoError(t, err)
	second, err := importmap.Write(name, made)
	require.NoError(t, err)
	got, err := importmap.Read(name)
	require.NoError(t, err)

	assert.True(t, first)
	assert.False(t, second, "the same record must leave the file alone")
	assert.Equal(t, *made, got)
}

func TestMake_UnloadableRelativeImport(t *testing.T) {
	p, _ := npmtest.Package(t, "bare", "1.0.0", map[string]string{
		"package.json": `{"name":"bare","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export * from "./util";`, // no extension: a browser cannot load it
		"util.js":      `export const x = 1;`,
	})
	h := wasmtest.Helper(t)
	cache := t.TempDir()
	tree := filepath.Join(cache, "tree")
	client := npm.NewClient("", h, 0, slog.New(slog.DiscardHandler))
	require.NoError(t, client.Fetch(context.Background(), cache, tree, []npm.Package{p}))
	app := apptest.App(t, map[string]string{"src/main.tsx": `import { x } from "bare"; console.log(x);`})

	_, err := importmap.Make(context.Background(), h, app, tree, []npm.Package{p})

	assert.ErrorContains(t, err, "cannot load as written")
}

func TestPackageName(t *testing.T) {
	tests := map[string]struct {
		specifier string
		want      string
	}{
		"plain":           {specifier: "greet", want: "greet"},
		"subpath":         {specifier: "greet/a/b", want: "greet"},
		"scoped":          {specifier: "@scope/greet", want: "@scope/greet"},
		"scoped, subpath": {specifier: "@scope/greet/a", want: "@scope/greet"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, importmap.PackageName(tt.specifier))
		})
	}
}
