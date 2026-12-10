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
		"src/style.css": `p {}`,
	} {
		file := filepath.Join(app, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	both := compat.Imports{TSResolution: true, CSSImport: true}
	tests := map[string]struct {
		compat compat.Imports
		path   string
		dest   string // Sec-Fetch-Dest: what the browser wants the file for
		status int
		body   []string
	}{
		"imports rewritten":                   {compat: both, path: "/src/main.js", status: http.StatusOK, body: []string{`"./other.js"`, `"./style.css.js"`}},
		"the style sheet's module":            {compat: both, path: "/src/style.css.js", status: http.StatusOK, body: []string{`new URL("./style.css"`}},
		"a link to the sheet":                 {compat: both, path: "/src/style.css", dest: "style", status: http.StatusOK, body: []string{"p {}"}},
		"without plugins, as is":              {path: "/src/main.js", status: http.StatusOK, body: []string{`import "./other";`}},
		"a sheet imported without the plugin": {path: "/src/style.css", dest: "script", status: http.StatusInternalServerError, body: []string{compat.CSSImportPlugin}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{appDir: app, app: os.DirFS(app), compat: tt.compat, log: slog.New(slog.DiscardHandler)}
			r := httptest.NewRequest(http.MethodGet, tt.path, nil)
			r.Header.Set("Sec-Fetch-Dest", tt.dest)
			w := httptest.NewRecorder()

			s.source(w, r)

			assert.Equal(t, tt.status, w.Code)
			for _, want := range tt.body {
				assert.Contains(t, w.Body.String(), want)
			}
		})
	}
}
