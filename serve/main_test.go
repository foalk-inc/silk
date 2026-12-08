package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTarball(t *testing.T) {
	p, downloads := testPackage(t, "greet", "1.0.0", map[string]string{"index.js": "export {};"})
	cache := t.TempDir()

	first, err := tarball(cache, p)
	require.NoError(t, err)
	second, err := tarball(cache, p)
	require.NoError(t, err)

	assert.Equal(t, first, second)
	assert.EqualValues(t, 1, downloads.Load(), "the second call must come from the cache")
}

func TestTarball_Integrity(t *testing.T) {
	other, _ := testPackage(t, "other", "1.0.0", map[string]string{"index.js": "tampered"})

	tests := map[string]struct {
		integrity string
	}{
		"hash of other content": {integrity: other.Dist.Integrity},
		"weaker algorithm":      {integrity: "sha1-2jmj7l5rSw0yVb/vlWAYkK/YBwk="},
		"empty":                 {integrity: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p, _ := testPackage(t, "greet", "1.0.0", map[string]string{"index.js": "export {};"})
			p.Dist.Integrity = tt.integrity
			cache := t.TempDir()

			_, err := tarball(cache, p)

			assert.Error(t, err)
			entries, err := os.ReadDir(cache)
			require.NoError(t, err)
			assert.Empty(t, entries, "a rejected archive must not be cached")
		})
	}
}

func TestUnpack(t *testing.T) {
	dir := t.TempDir()
	p := pkg{ID: "@scope/greet@1.0.0", Name: "@scope/greet", Version: "1.0.0"}

	require.NoError(t, unpack(dir, p, testArchive(t, map[string]string{"lib/index.js": "export {};"})))

	content, err := os.ReadFile(filepath.Join(dir, "@scope", "greet", "lib", "index.js"))
	require.NoError(t, err)
	assert.Equal(t, "export {};", string(content))
}

func TestUnpack_UnsafePaths(t *testing.T) {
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
			p := pkg{ID: tt.name, Name: tt.name}
			err := unpack(t.TempDir(), p, testArchive(t, map[string]string{tt.file: "x"}))
			assert.Error(t, err)
		})
	}
}

func TestPackageFiles(t *testing.T) {
	tree := fstest.MapFS{"greet/index.js": {Data: []byte("export {};")}}
	handler := packageFiles(tree, []pkg{{Name: "greet", Version: "1.0.0"}})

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

func TestRecord_BrowserMap(t *testing.T) {
	made := record{
		Imports:   map[string]string{"greet": "greet@1.0.0/index.js"},
		Integrity: map[string]string{"greet@1.0.0/index.js": "sha384-x"},
	}

	got, err := made.browserMap("https://cdn.test/npm/")

	require.NoError(t, err)
	assert.JSONEq(t, `{
		"imports": {"greet": "https://cdn.test/npm/greet@1.0.0/index.js"},
		"integrity": {"https://cdn.test/npm/greet@1.0.0/index.js": "sha384-x"}
	}`, string(got))
}

// The resolver's rules are tested in Rust; this checks the way in and out.
func TestResolveAll_FrozenWithoutLock(t *testing.T) {
	_, _, err := resolveAll(context.Background(), testHelper(t), npmRegistry, nil, nil, true, 0)

	assert.ErrorContains(t, err, "js.lock is missing")
}
