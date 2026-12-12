package dev

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

// fakeStyles stands in for Tailwind.
type fakeStyles struct{}

func (fakeStyles) Compile(_ context.Context, file string, _ bool) ([]byte, error) {
	return []byte("/* tailwind of " + file + " */"), nil
}

func TestServer_Source_Tailwind(t *testing.T) {
	app := fstest.MapFS{
		"src/app.css":   {Data: []byte(`@import "tailwindcss";`)},
		"src/index.css": {Data: []byte(`@import "./app.css";`)},
		"src/plain.css": {Data: []byte(`p { color: red }`)},
	}
	tests := map[string]struct {
		styles styleCompiler
		path   string
		status int
		body   string
	}{
		"compiled":           {styles: fakeStyles{}, path: "/src/app.css", status: http.StatusOK, body: "/* tailwind of src/app.css */"},
		"through an @import": {styles: fakeStyles{}, path: "/src/index.css", status: http.StatusOK, body: "/* tailwind of src/index.css */"},
		"plain CSS as it is": {styles: fakeStyles{}, path: "/src/plain.css", status: http.StatusOK, body: "p { color: red }"},
		"without the plugin": {path: "/src/app.css", status: http.StatusInternalServerError, body: `add "tailwind" to udone.plugins`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{styles: tt.styles, app: app, log: slog.New(slog.DiscardHandler)}
			w := httptest.NewRecorder()

			s.source(w, httptest.NewRequest(http.MethodGet, tt.path, nil))

			assert.Equal(t, tt.status, w.Code)
			assert.Contains(t, w.Body.String(), tt.body)
		})
	}
}

func TestServer_TailwindSheets(t *testing.T) {
	s := &server{app: fstest.MapFS{
		"src/app.css":        {Data: []byte(`@import "tailwindcss";`)},
		"src/parts/more.css": {Data: []byte(`@import "tailwindcss/utilities";`)},
		"src/plain.css":      {Data: []byte(`p {}`)},
		"src/theme.css":      {Data: []byte(`@import "./parts/more.css";`)},
	}, log: slog.New(slog.DiscardHandler)}

	assert.Equal(t, []string{"/src/app.css", "/src/parts/more.css", "/src/theme.css"}, s.tailwindSheets())
}
