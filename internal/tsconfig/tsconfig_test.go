package tsconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStandard(t *testing.T) {
	tests := map[string]struct {
		in   string
		want string
	}{
		"line comment":              {in: "{\"a\": 1 // one\n}", want: "{\"a\": 1 \n}"},
		"block comment":             {in: `{/* x */"a": 1}`, want: `{ "a": 1}`},
		"trailing commas":           {in: "{\"a\": [1, 2,\n],\n}", want: "{\"a\": [1, 2\n]\n}"},
		"comment marks in a string": {in: `{"a": "//b/*c*/,]"}`, want: `{"a": "//b/*c*/,]"}`},
		"an escaped quote":          {in: `{"a": "x\"//"}`, want: `{"a": "x\"//"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(standard([]byte(tt.in))))
		})
	}
}

func TestAliases(t *testing.T) {
	app := t.TempDir()
	write := func(name, content string) {
		file := filepath.Join(app, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	write("tsconfig.json", `{"extends": ["./a.json", "./b/base"]}`)
	write("a.json", `{"compilerOptions": {"paths": {"x": ["./ax"]}}}`)
	write("b/base.json", `{"compilerOptions": {"paths": {"y": ["./by"]}}}`)

	got := Aliases(app)

	assert.Equal(t, map[string][]string{"y": {filepath.ToSlash(filepath.Join(app, "b", "by"))}}, got)
}

// The tsconfig.json udone 0.4.0 wrote maps each import to types in the cache:
// no aliases of the app.
func TestAliases_WrittenByUdone(t *testing.T) {
	app := t.TempDir()
	content := "// Written by udone from package.json: set compilerOptions in \"udone\" there.\n" +
		`{"compilerOptions":{"paths":{"react":["C:/cache/trees/abc/@types/react/index.d.ts"]}}}`
	require.NoError(t, os.WriteFile(filepath.Join(app, "tsconfig.json"), []byte(content), 0o644))

	assert.True(t, WrittenByUdone(app))
	assert.Nil(t, Aliases(app))
}

func TestAliases_AbsoluteAndDiamondExtends(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.json")
	write := func(name, body string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
		require.NoError(t, os.WriteFile(name, []byte(body), 0o644))
	}
	q := func(s string) string {
		b, _ := json.Marshal(s)
		return string(b)
	}
	write(base, `{"compilerOptions":{"baseUrl":`+q(dir)+`,"paths":{"@/*":["src/*"]}}}`)
	write(filepath.Join(dir, "left.json"), `{"extends":`+q(base)+`}`)
	write(filepath.Join(dir, "right.json"), `{"extends":`+q(base)+`}`)
	write(filepath.Join(dir, "tsconfig.json"), `{"extends":["./left.json","./right.json"]}`)

	assert.Equal(t, map[string][]string{"@/*": {filepath.ToSlash(filepath.Join(dir, "src")) + "/*"}}, Aliases(dir))
}

func TestRead_UnterminatedBlockComment(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "tsconfig.json")
	require.NoError(t, os.WriteFile(p, []byte(`{"compilerOptions":{}} /* unterminated`), 0o644))

	_, err := Read(p)

	assert.Error(t, err)
}
