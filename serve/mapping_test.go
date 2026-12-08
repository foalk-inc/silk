package main

import (
	"crypto/sha512"
	"encoding/base64"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testMapping is an app that declares one package, "greet", with main.tsx as
// given and no cache.
func testMapping(tb testing.TB, main string) (*mapping, *atomic.Int32) {
	tb.Helper()
	greet, downloads := testPackage(tb, "greet", "1.0.0", map[string]string{
		"package.json": `{"name":"greet","version":"1.0.0","type":"module","exports":{
			".":{"development":"./dev.js","default":"./index.js"},
			"./extra":"./extra.js"}}`,
		"index.js": `export const hello = () => "production";`,
		"dev.js":   `export { hello } from "./util.js";`,
		"util.js":  `export const hello = () => "development";`,
		"extra.js": `export const extra = 1;`,
	})
	app := tb.TempDir()
	testWrite(tb, filepath.Join(app, "src", "main.tsx"), main)
	return &mapping{
		h: testHelper(tb), appDir: app, lockID: "lock-1",
		packages: []pkg{greet}, declared: manifest{Dependencies: map[string]string{"greet": "^1.0.0"}},
	}, downloads
}

const importsGreet = `import { hello } from "greet"; document.title = hello();`

func testHash(content string) string {
	sum := sha512.Sum384([]byte(content))
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

func TestMapping_Refresh(t *testing.T) {
	m, _ := testMapping(t, importsGreet)

	updated, err := m.refresh()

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
	m, downloads := testMapping(t, importsGreet)
	_, err := m.refresh()
	require.NoError(t, err)

	updated, err := m.refresh()

	require.NoError(t, err)
	assert.False(t, updated)
	assert.EqualValues(t, 1, downloads.Load(), "a covered app needs no packages")
}

func TestMapping_Refresh_NewImport(t *testing.T) {
	m, _ := testMapping(t, importsGreet)
	_, err := m.refresh()
	require.NoError(t, err)
	testWrite(t, filepath.Join(m.appDir, "src", "main.tsx"),
		importsGreet+`import { extra } from "greet/extra"; console.log(extra);`)

	updated, err := m.refresh()

	require.NoError(t, err)
	assert.True(t, updated)
	assert.Equal(t, "greet@1.0.0/extra.js", m.made.Imports["greet/extra"])
}

func TestMapping_Refresh_Undeclared(t *testing.T) {
	m, downloads := testMapping(t, `import "nope";`)

	updated, err := m.refresh()

	assert.ErrorContains(t, err, "nope is not in package.json")
	assert.False(t, updated)
	assert.NoFileExists(t, m.path())
	assert.Zero(t, downloads.Load())
}

func TestMapping_Refresh_LeavesNoTemporaryFiles(t *testing.T) {
	m, _ := testMapping(t, importsGreet)
	temp := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, temp)
	}

	_, err := m.refresh()

	require.NoError(t, err)
	left, err := os.ReadDir(temp)
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestMapping_Load(t *testing.T) {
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
			_, err := m.refresh()
			require.NoError(t, err)
			reopened := &mapping{appDir: m.appDir, lockID: tt.lockID}

			require.NoError(t, reopened.load())

			assert.Len(t, reopened.made.Imports, tt.want)
		})
	}
}

func TestImportMap_UnloadableRelativeImport(t *testing.T) {
	p, _ := testPackage(t, "bare", "1.0.0", map[string]string{
		"package.json": `{"name":"bare","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export * from "./util";`, // no extension: a browser cannot load it
		"util.js":      `export const x = 1;`,
	})
	cache, app := t.TempDir(), t.TempDir()
	tree := filepath.Join(cache, "tree")
	require.NoError(t, fetch(cache, tree, []pkg{p}))
	testWrite(t, filepath.Join(app, "src", "main.tsx"), `import { x } from "bare"; console.log(x);`)

	_, err := importMap(testHelper(t), app, tree, []pkg{p})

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
			assert.Equal(t, tt.want, packageName(tt.specifier))
		})
	}
}
