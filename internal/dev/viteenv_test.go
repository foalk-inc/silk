package dev

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/viteenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer_Source_ViteEnv(t *testing.T) {
	app := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.js"), []byte(`f(import.meta.env.VITE_API, import.meta.env.DEV);`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, ".env"), []byte("VITE_API=https://a.example\n"), 0o644))
	tests := map[string]struct {
		plugins []string
		status  int
		body    string
	}{
		"with the plugin": {plugins: []string{viteenv.Plugin}, status: http.StatusOK, body: `f("https://a.example", true);`},
		"without it":      {status: http.StatusInternalServerError, body: `add "vite-env" to udone.plugins`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{dir: app, app: os.DirFS(app), plugins: tt.plugins, log: slog.New(slog.DiscardHandler)}
			w := httptest.NewRecorder()

			s.source(w, httptest.NewRequest(http.MethodGet, "/src/main.js", nil))

			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.body)
		})
	}
}
