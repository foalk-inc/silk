package main

import (
	"testing"

	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/wasm"
	"github.com/stretchr/testify/assert"
)

func TestCompilerFor(t *testing.T) {
	h := &wasm.Helper{}
	tests := map[string]struct {
		deps       map[string]string
		dev        map[string]string
		plugins    []string
		production bool
		want       compiler
		wantErr    string
	}{
		"solid":             {deps: map[string]string{"solid-js": "^2"}, want: h},
		"react":             {deps: map[string]string{"react": "^19", "react-dom": "^19"}, want: jsx.Compiler{ImportSource: "react"}},
		"preact":            {deps: map[string]string{"preact": "^11"}, want: jsx.Compiler{ImportSource: "preact"}},
		"dev only":          {dev: map[string]string{"preact": "^11"}, want: jsx.Compiler{ImportSource: "preact"}},
		"none":              {want: jsx.Compiler{}},
		"solid, production": {deps: map[string]string{"solid-js": "^2"}, production: true, want: h.Production()},
		"react, production": {
			deps: map[string]string{"react": "^19"}, production: true,
			want: jsx.Compiler{ImportSource: "react", Production: true},
		},
		"none, production": {production: true, want: jsx.Compiler{Production: true}},
		"two of them":      {deps: map[string]string{"solid-js": "^2", "react": "^19"}, wantErr: "react, solid-js"},
		"preact-compat, with react declared too": {
			deps: map[string]string{"preact": "^11", "react": "^19"}, plugins: []string{"preact-compat"},
			want: jsx.Compiler{ImportSource: "preact"},
		},
		"preact-compat with solid": {
			deps: map[string]string{"preact": "^11", "solid-js": "^2"}, plugins: []string{"preact-compat"}, wantErr: "declares solid-js",
		},
		"preact-compat without preact": {
			deps: map[string]string{"react": "^19"}, plugins: []string{"preact-compat"}, wantErr: "needs preact",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := npm.Manifest{Dependencies: tt.deps, DevDependencies: tt.dev}
			m.Udone.Plugins = tt.plugins
			got, err := compilerFor(m, h, tt.production)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
