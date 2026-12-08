// Package wasmtest gives tests the compiled helper.
package wasmtest

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/foalk-inc/silk/internal/wasm"
	"github.com/stretchr/testify/require"
)

var shared = sync.OnceValues(func() (*wasm.Helper, error) {
	root, err := moduleRoot()
	if err != nil {
		return nil, err
	}
	path := os.Getenv("SILK_WASM")
	if path == "" {
		path = filepath.Join(root, "target", "wasm32-wasip1", "release", "silk-solid.wasm")
	}
	// Every package's tests are a process of its own; the cache spares each
	// of them compiling the module again.
	cache := filepath.Join(root, "target", "wazero-test")
	return wasm.New(context.Background(), path, cache, slog.New(slog.NewTextHandler(io.Discard, nil)))
})

// Helper is the compiled WASM, shared by the tests of one package. It is left
// running until the process exits.
func Helper(tb testing.TB) *wasm.Helper {
	tb.Helper()
	h, err := shared()
	require.NoError(tb, err, "build the WASM first (see README), or set SILK_WASM")
	return h
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found")
		}
		dir = parent
	}
}
