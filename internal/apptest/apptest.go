// Package apptest writes apps for tests.
package apptest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// App is a temporary app directory holding files, keyed by slash-separated
// paths relative to it.
func App(tb testing.TB, files map[string]string) string {
	tb.Helper()
	app := tb.TempDir()
	for name, content := range files {
		Write(tb, filepath.Join(app, filepath.FromSlash(name)), content)
	}
	return app
}

// Write writes content to name, creating its directory.
func Write(tb testing.TB, name, content string) {
	tb.Helper()
	require.NoError(tb, os.MkdirAll(filepath.Dir(name), 0o755))
	require.NoError(tb, os.WriteFile(name, []byte(content), 0o644))
}
