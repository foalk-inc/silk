package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

var sharedHelper = sync.OnceValues(func() (*helper, error) {
	wasm := os.Getenv("SILK_WASM")
	if wasm == "" {
		wasm = filepath.Join("..", "target", "wasm32-wasip1", "release", "silk-solid.wasm")
	}
	return newHelper(context.Background(), wasm, "")
})

// testHelper is the compiled WASM. Loading it takes seconds, so it is shared.
func testHelper(tb testing.TB) *helper {
	tb.Helper()
	h, err := sharedHelper()
	require.NoError(tb, err, "build the WASM first (see README), or set SILK_WASM")
	return h
}

// testArchive is an npm style tarball: every file below "package/".
func testArchive(tb testing.TB, files map[string]string) []byte {
	tb.Helper()
	var out bytes.Buffer
	zw := gzip.NewWriter(&out)
	tw := tar.NewWriter(zw)
	for name, content := range files {
		require.NoError(tb, tw.WriteHeader(&tar.Header{
			Name: "package/" + name, Mode: 0o644, Size: int64(len(content)), Typeflag: tar.TypeReg,
		}))
		_, err := tw.Write([]byte(content))
		require.NoError(tb, err)
	}
	require.NoError(tb, tw.Close())
	require.NoError(tb, zw.Close())
	return out.Bytes()
}

// testPackage serves files as a package and reports how often it was downloaded.
func testPackage(tb testing.TB, name, version string, files map[string]string) (pkg, *atomic.Int32) {
	tb.Helper()
	body := testArchive(tb, files)
	var downloads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		downloads.Add(1)
		w.Write(body)
	}))
	tb.Cleanup(server.Close)
	sum := sha512.Sum512(body)
	p := pkg{ID: name + "@" + version, Name: name, Version: version}
	p.Dist.Tarball = server.URL
	p.Dist.Integrity = "sha512-" + base64.StdEncoding.EncodeToString(sum[:])
	return p, &downloads
}

func testWrite(tb testing.TB, name, content string) {
	tb.Helper()
	require.NoError(tb, os.MkdirAll(filepath.Dir(name), 0o755))
	require.NoError(tb, os.WriteFile(name, []byte(content), 0o644))
}
