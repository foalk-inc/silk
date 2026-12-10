package dev

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testMapping is an app that declares one package, "greet", with main.tsx as
// given and no cache.
func testMapping(tb testing.TB, main string) (*mapping, *atomic.Int32) {
	tb.Helper()
	greet, downloads := npmtest.Package(tb, "greet", "1.0.0", map[string]string{
		"package.json": `{"name":"greet","version":"1.0.0","type":"module","exports":{
			".":{"development":"./dev.js","default":"./index.js"},
			"./extra":"./extra.js"}}`,
		"index.js": `export const hello = () => "production";`,
		"dev.js":   `export { hello } from "./util.js";`,
		"util.js":  `export const hello = () => "development";`,
		"extra.js": `export const extra = 1;`,
	})
	return &mapping{
		c: wasmtest.Helper(tb), production: wasmtest.Helper(tb).Production(), fetcher: npmtest.Client(tb, ""), log: slog.New(slog.DiscardHandler),
		appDir: apptest.App(tb, map[string]string{"index.html": `<script type="module" src="/src/main.tsx"></script>`, "src/main.tsx": main}), lockID: "lock-1",
		packages: []npm.Package{greet}, declared: npm.Manifest{Dependencies: map[string]string{"greet": "^1.0.0"}},
	}, downloads
}

const importsGreet = `import { hello } from "greet"; document.title = hello();`

func testHash(content string) string {
	sum := sha512.Sum384([]byte(content))
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

func TestMapping_Refresh(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m, _ := testMapping(t, importsGreet)

	updated, err := m.refresh(ctx)

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Equal(t, map[string]string{"greet": "greet@1.0.0/dev.js"}, m.made.Imports,
		"the development condition must win")
	assert.Equal(t, map[string]string{
		"greet@1.0.0/dev.js":  testHash(`export { hello } from "./util.js";`),
		"greet@1.0.0/util.js": testHash(`export const hello = () => "development";`),
	}, m.made.Integrity, "every reached file needs a hash, and only those")
	assert.FileExists(t, m.path())
}

func TestMapping_Refresh_Covered(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m, downloads := testMapping(t, importsGreet)
	_, err := m.refresh(ctx)
	require.NoError(t, err)

	updated, err := m.refresh(ctx)

	require.NoError(t, err)
	assert.False(t, updated)
	assert.EqualValues(t, 1, downloads.Load(), "a covered app needs no packages")
}

func TestMapping_Refresh_NewImport(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m, _ := testMapping(t, importsGreet)
	_, err := m.refresh(ctx)
	require.NoError(t, err)
	apptest.Write(t, filepath.Join(m.appDir, "src", "main.tsx"),
		importsGreet+`import { extra } from "greet/extra"; console.log(extra);`)

	updated, err := m.refresh(ctx)

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Equal(t, "greet@1.0.0/extra.js", m.made.Imports["greet/extra"])
}

func TestMapping_Refresh_Undeclared(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m, downloads := testMapping(t, `import "nope";`)

	updated, err := m.refresh(ctx)

	assert.ErrorContains(t, err, "nope is not in package.json")
	assert.False(t, updated)
	assert.NoFileExists(t, m.path())
	assert.Zero(t, downloads.Load())
}

func TestMapping_Refresh_LeavesNoTemporaryFiles(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m, _ := testMapping(t, importsGreet)
	temp := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, temp)
	}

	_, err := m.refresh(ctx)

	require.NoError(t, err)
	left, err := os.ReadDir(temp)
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestMapping_Load(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	tests := map[string]struct {
		lockID string
		want   int
	}{
		"made from this lock":    {lockID: "lock-1", want: 1},
		"made from another lock": {lockID: "lock-2", want: 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m, _ := testMapping(t, importsGreet)
			_, err := m.refresh(ctx)
			require.NoError(t, err)
			reopened := &mapping{appDir: m.appDir, lockID: tt.lockID}

			require.NoError(t, reopened.load())

			assert.Len(t, reopened.made.Imports, tt.want)
		})
	}
}

func TestMapping_Load_BeforeProductionMap(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	m, _ := testMapping(t, importsGreet)
	_, err := m.refresh(ctx)
	require.NoError(t, err)
	record, err := importmap.Read(m.path())
	require.NoError(t, err)
	record.Production = importmap.Map{}
	_, err = importmap.Write(m.path(), &record)
	require.NoError(t, err)
	reopened := &mapping{appDir: m.appDir, lockID: "lock-1"}

	require.NoError(t, reopened.load())

	assert.Empty(t, reopened.made.Imports, "build would fail on it, so dev must make the record again")
}

func TestMapping_Refresh_CommonJS(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	old, downloads := npmtest.Package(t, "old", "1.0.0", map[string]string{
		"package.json": `{"name":"old","version":"1.0.0","main":"index.js"}`,
		"index.js":     `exports.hello = () => "hi";`,
	})
	m := &mapping{
		c: wasmtest.Helper(t), production: wasmtest.Helper(t).Production(), fetcher: npmtest.Client(t, ""), log: slog.New(slog.DiscardHandler),
		appDir:   apptest.App(t, map[string]string{"index.html": `<script type="module" src="/src/main.tsx"></script>`, "src/main.tsx": `import { hello } from "old"; document.title = hello();`}),
		lockID:   "lock-1",
		packages: []npm.Package{old}, declared: npm.Manifest{Dependencies: map[string]string{"old": "^1.0.0"}},
		esmRoot: t.TempDir(),
	}
	_, err := m.refresh(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"old"}, m.made.CommonJS)
	assert.FileExists(t, filepath.Join(m.converted(), "old.js"))

	// Another server starts with the record but without the converted modules.
	require.NoError(t, os.RemoveAll(m.converted()))
	updated, err := m.refresh(ctx)

	require.NoError(t, err)
	assert.False(t, updated, "the record already covers the app")
	assert.FileExists(t, filepath.Join(m.converted(), "old.js"), "missing modules must be made again")
	assert.EqualValues(t, 2, downloads.Load())
}
