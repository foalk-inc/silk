package dev

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_Source_Compat(t *testing.T) {
	app := t.TempDir()
	for name, content := range map[string]string{
		"src/main.js":   `import "./other"; import "./style.css";`,
		"src/other.js":  ``,
		"src/plain.js":  `import "./other";`,
		"src/style.css": `p {}`,
		"src/icon.js":   `import logo from "./logo.svg"; console.log(logo);`,
		"src/logo.svg":  `<svg/>`,
	} {
		file := filepath.Join(app, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	both := compat.Imports{CSS: true}
	tests := map[string]struct {
		compat compat.Imports
		path   string
		status int
		body   []string
	}{
		"imports rewritten":         {compat: both, path: "/src/main.js", status: http.StatusOK, body: []string{`"./other.js"`, `"./style.css.js"`}},
		"the style sheet's module":  {compat: both, path: "/src/style.css.js", status: http.StatusOK, body: []string{`new URL("./style.css"`}},
		"no such sheet":             {compat: both, path: "/src/missing.css.js", status: http.StatusNotFound},
		"a link to the sheet":       {compat: both, path: "/src/style.css", status: http.StatusOK, body: []string{"p {}"}},
		"without plugins, as is":    {path: "/src/other.js", status: http.StatusOK},
		"an asset, without plugins": {path: "/src/icon.js", status: http.StatusOK, body: []string{`new URL("./logo.svg", import.meta.url).href`}},
		"the asset":                 {path: "/src/logo.svg", status: http.StatusOK, body: []string{"<svg/>"}},
		"without plugins, resolved": {path: "/src/plain.js", status: http.StatusOK, body: []string{`"./other.js"`}},
		"without plugins, refused":  {path: "/src/main.js", status: http.StatusInternalServerError, body: []string{compat.CSSPlugin}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{dir: app, app: os.DirFS(app), compat: tt.compat, log: slog.New(slog.DiscardHandler)}
			r := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()

			s.source(w, r)

			assert.Equal(t, tt.status, w.Code)
			for _, want := range tt.body {
				assert.Contains(t, w.Body.String(), want)
			}
		})
	}
}
