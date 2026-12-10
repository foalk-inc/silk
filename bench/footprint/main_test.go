package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNPMPackages(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "package-lock.json")
	require.NoError(t, os.WriteFile(lock, []byte(`{"packages": {
		"": {"name": "app"},
		"node_modules/vite": {},
		"node_modules/esbuild": {"hasInstallScript": true},
		"node_modules/vite/node_modules/fsevents": {"hasInstallScript": true}
	}}`), 0o644))

	packages, scripts, err := npmPackages(lock)
	require.NoError(t, err)
	assert.Equal(t, 3, packages, "the app itself is not a package")
	assert.Equal(t, []string{"esbuild", "fsevents"}, scripts, "named by package, not by path")
}

func TestNPMPackages_None(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "package-lock.json")
	require.NoError(t, os.WriteFile(lock, []byte(`{"packages": {"": {}, "node_modules/react": {}}}`), 0o644))

	_, scripts, err := npmPackages(lock)
	require.NoError(t, err)
	assert.Equal(t, []string{}, scripts, "an empty list, not null, in the JSON")
}

func TestUdonePackages(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "js.lock")
	require.NoError(t, os.WriteFile(lock, []byte(`{"version": "5", "npm": {"react@19.3.1": {}, "scheduler@0.28.0": {}}}`), 0o644))

	n, err := udonePackages(lock)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
}

func TestSize(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "a"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a", "x.js"), make([]byte, 300), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "y.js"), make([]byte, 700), 0o644))

	files, bytes, err := size(dir)
	require.NoError(t, err)
	assert.Equal(t, 2, files)
	assert.Equal(t, int64(1000), bytes)
}
