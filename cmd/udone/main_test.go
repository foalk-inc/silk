package main

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/wasm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		"react-refresh": {
			deps: map[string]string{"react": "^19"}, plugins: []string{"commonjs", "react-refresh"},
			want: jsx.Compiler{ImportSource: "react", Refresh: true},
		},
		"react-refresh, production": {
			deps: map[string]string{"react": "^19"}, plugins: []string{"commonjs", "react-refresh"}, production: true,
			want: jsx.Compiler{ImportSource: "react", Production: true},
		},
		"react-refresh before tidy declares react": {
			plugins: []string{"commonjs", "react-refresh"},
			want:    jsx.Compiler{ImportSource: "react", Refresh: true},
		},
		"react-refresh with preact": {
			deps: map[string]string{"preact": "^11"}, plugins: []string{"react-refresh"}, wantErr: "declares preact",
		},
		"react-refresh with solid": {
			deps: map[string]string{"solid-js": "^2", "react": "^19"}, plugins: []string{"react-refresh"}, wantErr: "declares solid-js",
		},
		"react-refresh with preact-compat": {
			deps: map[string]string{"preact": "^11", "react": "^19"}, plugins: []string{"preact-compat", "react-refresh"}, wantErr: "not Preact",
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

func TestParse(t *testing.T) {
	t.Setenv("UDONE_CACHE", "/cache")
	t.Setenv("UDONE_WASM", "")
	tests := map[string]struct {
		args    []string
		want    config
		wantErr string
	}{
		"no command":   {args: nil, wantErr: "Usage:"},
		"help":         {args: []string{"--help"}, want: config{command: "help"}},
		"version":      {args: []string{"version"}, want: config{command: "version"}},
		"upgrade":      {args: []string{"upgrade"}, want: config{command: "upgrade"}},
		"version flag": {args: []string{"-version"}, want: config{command: "version"}},
		"unknown":      {args: []string{"install"}, wantErr: `unknown command "install"`},
		"dev here": {
			args: []string{"dev"},
			want: config{command: "dev", app: ".", cache: "/cache", cdn: "https://cdn.jsdelivr.net/npm/", addr: "127.0.0.1:5199", minAge: 24 * time.Hour, check: true},
		},
		"dev with flags and a directory": {
			args: []string{"dev", "-addr", ":3000", "-cache", "/c", "my-app"},
			want: config{command: "dev", app: "my-app", cache: "/c", cdn: "https://cdn.jsdelivr.net/npm/", addr: ":3000", minAge: 24 * time.Hour, check: true},
		},
		"dev without checking": {
			args: []string{"dev", "-check=false"},
			want: config{command: "dev", app: ".", cache: "/cache", cdn: "https://cdn.jsdelivr.net/npm/", addr: "127.0.0.1:5199", minAge: 24 * time.Hour},
		},
		"new": {
			args: []string{"new", "-template", "solid", "my-app"},
			want: config{command: "new", app: "my-app", cache: "/cache", template: "solid", minAge: 24 * time.Hour},
		},
		"check": {
			args: []string{"check", "my-app"},
			want: config{command: "check", app: "my-app", cache: "/cache", minAge: 24 * time.Hour},
		},
		"new without a directory":  {args: []string{"new"}, wantErr: "usage: udone new"},
		"flag after the directory": {args: []string{"build", "my-app", "-out", "x"}, wantErr: "flags before it"},
		"flag of another command":  {args: []string{"build", "-addr", ":1"}, wantErr: "-addr"},
		"cdn, which only dev uses": {args: []string{"build", "-cdn", "https://cdn.test/"}, wantErr: "-cdn"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parse(tt.args, io.Discard)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSolidCompiler_Flag(t *testing.T) {
	path := t.TempDir() + "/udone-solid.wasm"
	assert.NoError(t, os.WriteFile(path, []byte("wasm"), 0o644))

	got, err := solidCompiler(path)

	assert.NoError(t, err)
	assert.Equal(t, []byte("wasm"), got)
}

func TestParse_TidyUpdate(t *testing.T) {
	cfg, err := parse([]string{"tidy", "-u"}, io.Discard)

	require.NoError(t, err)
	assert.True(t, cfg.update)
}

// update may mean udone or the app's packages: it points at both.
func TestParse_Update(t *testing.T) {
	_, err := parse([]string{"update"}, io.Discard)

	assert.ErrorContains(t, err, "udone upgrade")
	assert.ErrorContains(t, err, "udone tidy -u")
}

func TestPrintRequirements(t *testing.T) {
	transition := baseline.Use{File: "src/main.ts", Line: 8, Col: 12, Status: baseline.Status{
		Key: "api.Document.startViewTransition", Features: []baseline.Feature{{Name: "View transitions"}},
	}}
	reqs := []baseline.Requirement{
		{Browser: baseline.Browser{ID: "chrome", Name: "Chrome"}, Version: "111", By: &transition},
		{Browser: baseline.Browser{ID: "safari", Name: "Safari"}, By: &transition},
		{Browser: baseline.Browser{ID: "edge", Name: "Edge"}},
	}
	var out strings.Builder

	require.NoError(t, printRequirements(&out, reqs))

	assert.Equal(t, `Chrome  111   Document.startViewTransition (View transitions)  src/main.ts:8:12
Safari  none  Document.startViewTransition (View transitions)  src/main.ts:8:12
Edge    any
`, out.String())
}
