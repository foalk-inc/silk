package jsx_test

import (
	"testing"

	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompiler_Compile(t *testing.T) {
	tests := map[string]struct {
		importSource string
		want         string
	}{
		"react":   {importSource: "react", want: `from "react/jsx-dev-runtime"`},
		"preact":  {importSource: "preact", want: `from "preact/jsx-dev-runtime"`},
		"classic": {want: `React.createElement("p"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			c := jsx.Compiler{ImportSource: tt.importSource}

			got, err := c.Compile(t.Context(), "App.tsx", []byte(`const n: number = 1; export const App = () => <p>{n}</p>;`))

			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
			assert.NotContains(t, got, "number", "types must be stripped")
		})
	}
}

func TestCompiler_Compile_Language(t *testing.T) {
	tests := map[string]struct {
		name    string
		source  string
		want    string
		wantErr bool
	}{
		"ts has no jsx":    {name: "util.ts", source: `export const f = <T,>(x: T): T => x; export const n = <number>3;`, want: "export const f = (x) => x;"},
		"ts rejects jsx":   {name: "util.ts", source: `export const a = <p>a</p>;`, wantErr: true},
		"jsx":              {name: "App.jsx", source: `export const App = (props) => <p>{props.n}</p>;`, want: `from "react/jsx-dev-runtime"`},
		"jsx has no types": {name: "App.jsx", source: `export const n: number = 1;`, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := jsx.Compiler{ImportSource: "react"}.Compile(t.Context(), tt.name, []byte(tt.source))

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
		})
	}
}

func TestCompiler_Compile_Production(t *testing.T) {
	c := jsx.Compiler{ImportSource: "react", Production: true}

	got, err := c.Compile(t.Context(), "App.tsx", []byte(`export const App = (props: { label: string }) => <p>{props.label}</p>;`))

	require.NoError(t, err)
	assert.Contains(t, got, `from"react/jsx-runtime"`, "the production runtime, minified")
	assert.NotContains(t, got, "props", "the output must be minified")
}

func TestCompiler_Compile_Error(t *testing.T) {
	_, err := jsx.Compiler{ImportSource: "react"}.Compile(t.Context(), "App.tsx", []byte(`<p>`))

	assert.Error(t, err)
}
