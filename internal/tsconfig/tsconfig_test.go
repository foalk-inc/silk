package tsconfig

import (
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

func TestExtendsGenerated(t *testing.T) {
	tests := map[string]struct {
		file              string
		has, wantExtended bool
	}{
		"none":            {},
		"extends it":      {file: `{"extends": "./.udone/tsconfig.json"}`, has: true, wantExtended: true},
		"among others":    {file: `{"extends": ["@tsconfig/strictest", ".udone/tsconfig.json"]}`, has: true, wantExtended: true},
		"its own options": {file: `{"compilerOptions": {"strict": true}}`, has: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := t.TempDir()
			if tt.file != "" {
				require.NoError(t, os.WriteFile(filepath.Join(app, "tsconfig.json"), []byte(tt.file), 0o644))
			}

			has, extended := ExtendsGenerated(app)

			assert.Equal(t, tt.has, has)
			assert.Equal(t, tt.wantExtended, extended)
		})
	}
}

// What a file extends is overridden by it, and the paths of a file without a
// baseUrl are relative to that file.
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
