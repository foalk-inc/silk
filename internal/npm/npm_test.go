package npm_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/foalk-inc/silk/internal/npm"
	"github.com/foalk-inc/silk/internal/npm/npmtest"
	"github.com/foalk-inc/silk/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testClient(tb testing.TB, registry string) *npm.Client {
	tb.Helper()
	return npm.NewClient(registry, wasmtest.Helper(tb), 0, slog.New(slog.DiscardHandler))
}

func TestClient_Fetch(t *testing.T) {
	p, downloads := npmtest.Package(t, "@scope/greet", "1.0.0", map[string]string{"lib/index.js": "export {};"})
	client := testClient(t, "")
	cache := t.TempDir()

	require.NoError(t, client.Fetch(context.Background(), cache, filepath.Join(cache, "a"), []npm.Package{p}))
	require.NoError(t, client.Fetch(context.Background(), cache, filepath.Join(cache, "b"), []npm.Package{p}))

	content, err := os.ReadFile(filepath.Join(cache, "b", "@scope", "greet", "lib", "index.js"))
	require.NoError(t, err)
	assert.Equal(t, "export {};", string(content))
	assert.EqualValues(t, 1, downloads.Load(), "the second tree must come from the cached archive")
}

func TestClient_Fetch_Integrity(t *testing.T) {
	other, _ := npmtest.Package(t, "other", "1.0.0", map[string]string{"index.js": "tampered"})

	tests := map[string]struct {
		integrity string
	}{
		"hash of other content": {integrity: other.Dist.Integrity},
		"weaker algorithm":      {integrity: "sha1-2jmj7l5rSw0yVb/vlWAYkK/YBwk="},
		"empty":                 {integrity: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p, _ := npmtest.Package(t, "greet", "1.0.0", map[string]string{"index.js": "export {};"})
			p.Dist.Integrity = tt.integrity
			cache := t.TempDir()

			err := testClient(t, "").Fetch(context.Background(), cache, filepath.Join(cache, "tree"), []npm.Package{p})

			assert.Error(t, err)
			assert.NoDirExists(t, filepath.Join(cache, "tree"))
			entries, err := os.ReadDir(filepath.Join(cache, "tarballs"))
			require.NoError(t, err)
			assert.Empty(t, entries, "a rejected archive must not be cached")
		})
	}
}

func TestClient_Fetch_UnsafePaths(t *testing.T) {
	tests := map[string]struct {
		name string
		file string
	}{
		"file climbs out":  {name: "greet", file: "../../escaped.js"},
		"name climbs out":  {name: "../escaped", file: "index.js"},
		"name is absolute": {name: "/escaped", file: "index.js"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p, _ := npmtest.Package(t, tt.name, "1.0.0", map[string]string{tt.file: "x"})
			cache := t.TempDir()

			err := testClient(t, "").Fetch(context.Background(), cache, filepath.Join(cache, "tree"), []npm.Package{p})

			assert.Error(t, err)
		})
	}
}

func TestFiles(t *testing.T) {
	tree := fstest.MapFS{"greet/index.js": {Data: []byte("export {};")}}
	handler := npm.Files(tree, []npm.Package{{Name: "greet", Version: "1.0.0"}})

	tests := map[string]struct {
		path string
		want int
	}{
		"locked version": {path: "greet@1.0.0/index.js", want: http.StatusOK},
		"other version":  {path: "greet@2.0.0/index.js", want: http.StatusNotFound},
		"no version":     {path: "greet/index.js", want: http.StatusNotFound},
		"missing file":   {path: "greet@1.0.0/nope.js", want: http.StatusNotFound},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "http://silk.test/", nil)
			r.URL.Path = tt.path // as left by http.StripPrefix
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, r)

			assert.Equal(t, tt.want, w.Code)
		})
	}
}

// The resolver's rules are tested in Rust; these check the way in and out.
func TestClient_Resolve(t *testing.T) {
	registry := npmtest.Registry(t, map[string][]string{"greet": {"1.0.0", "1.2.0"}}, nil)
	client := testClient(t, registry)

	packages, lock, err := client.Resolve(context.Background(), []string{"greet@^1.0.0"}, nil, false)
	require.NoError(t, err)
	require.Len(t, packages, 1)
	assert.Equal(t, "greet@1.2.0", packages[0].ID)

	again, sameLock, err := client.Resolve(context.Background(), []string{"greet@^1.0.0"}, lock, true)
	require.NoError(t, err)
	require.Len(t, again, 1)
	// The lock keeps no tarball URL: it names the default registry's.
	assert.Equal(t, packages[0].ID, again[0].ID, "a frozen resolve must reproduce the lock")
	assert.Equal(t, packages[0].Dist.Integrity, again[0].Dist.Integrity)
	assert.Equal(t, string(lock), string(sameLock))
}

func TestClient_Resolve_FrozenWithoutLock(t *testing.T) {
	_, _, err := testClient(t, npm.Registry).Resolve(context.Background(), nil, nil, true)

	assert.ErrorContains(t, err, "js.lock is missing")
}

func TestClient_Resolve_UnknownPackage(t *testing.T) {
	registry := npmtest.Registry(t, nil, nil)

	_, _, err := testClient(t, registry).Resolve(context.Background(), []string{"nope@1"}, nil, false)

	assert.ErrorContains(t, err, "404", "a client error must fail at once")
}

func TestManifest_Reqs(t *testing.T) {
	m, err := npm.ParseManifest([]byte(`{"dependencies":{"b":"^1"},"devDependencies":{"a":"~2"}}`))
	require.NoError(t, err)

	assert.Equal(t, []string{"a@~2", "b@^1"}, m.Reqs())
	assert.True(t, m.Declares("a"))
	assert.False(t, m.Declares("c"))
}
