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
