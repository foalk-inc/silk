package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrict(t *testing.T) {
	tests := map[string]struct {
		source string
		want   bool
	}{
		"directive":              {source: `"use strict"; exports.a = 1;`, want: true},
		"single quotes":          {source: `'use strict'`, want: true},
		"after a license header": {source: "/**\n * @license x\n */\n\"use strict\";", want: true},
		"after line comments":    {source: "// a\n// b\n\"use strict\";", want: true},
		"after a hashbang":       {source: "#!/usr/bin/env node\n'use strict';", want: true},
		"none":                   {source: `exports.a = 1; "use strict";`, want: false},
		"empty":                  {source: ``, want: false},
		"unclosed comment":       {source: `/* "use strict"`, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, strict([]byte(tt.source)))
		})
	}
}

func TestMinifier_Minify(t *testing.T) {
	m := minifier{dir: t.TempDir(), esbuild: "v1"}
	source := []byte(`"use strict"; if (process.env.NODE_ENV !== "production") { exports.debug = true; } exports.answer = 42;`)
	uncached, err := minifier{}.minify("a@1.0.0/index.js", source, api.FormatCommonJS)
	require.NoError(t, err)

	first, err := m.minify("a@1.0.0/index.js", source, api.FormatCommonJS)

	require.NoError(t, err)
	assert.Equal(t, string(uncached), string(first), "keeping it changes nothing")
	kept, err := filepath.Glob(filepath.Join(m.dir, "*.js"))
	require.NoError(t, err)
	require.Len(t, kept, 1)
	require.NoError(t, os.WriteFile(kept[0], []byte("from the cache"), 0o644))
	again, err := m.minify("a@1.0.0/index.js", source, api.FormatCommonJS)
	require.NoError(t, err)
	assert.Equal(t, "from the cache", string(again), "the same source is read, not minified")
	tests := map[string]struct {
		m      minifier
		source []byte
		format api.Format
	}{
		"another source":  {m: m, source: append(source, ' '), format: api.FormatCommonJS},
		"other options":   {m: m, source: source, format: api.FormatESModule},
		"another esbuild": {m: minifier{dir: m.dir, esbuild: "v2"}, source: source, format: api.FormatCommonJS},
		"no esbuild":      {m: minifier{dir: m.dir}, source: source, format: api.FormatCommonJS},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code, err := tt.m.minify("a@1.0.0/index.js", tt.source, tt.format)

			require.NoError(t, err)
			assert.NotEqual(t, "from the cache", string(code))
		})
	}
}
