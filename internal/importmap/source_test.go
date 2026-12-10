package importmap_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntry(t *testing.T) {
	tests := map[string]struct {
		files   map[string]string
		want    string
		wantErr string
	}{
		"tsx":     {files: map[string]string{"src/main.tsx": ""}, want: "main.tsx"},
		"ts":      {files: map[string]string{"src/main.ts": ""}, want: "main.ts"},
		"jsx":     {files: map[string]string{"src/main.jsx": ""}, want: "main.jsx"},
		"js":      {files: map[string]string{"src/main.js": ""}, want: "main.js"},
		"none":    {files: map[string]string{"src/app.tsx": ""}, wantErr: "is missing"},
		"two":     {files: map[string]string{"src/main.ts": "", "src/main.js": ""}, wantErr: "more than one entry: main.ts, main.js"},
		"not src": {files: map[string]string{"main.tsx": ""}, wantErr: "is missing"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, tt.files)

			got, err := importmap.Entry(app)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, filepath.Join(app, "src", tt.want), got)
		})
	}
}

func TestExtensionless(t *testing.T) {
	app := os.DirFS(apptest.App(t, map[string]string{
		"src/a.tsx": "", "src/b.ts": "", "src/c.jsx": "", "src/d.js": "",
		"src/e.ts": "", "src/e.tsx": "", "src/f/index.ts": "",
	}))
	tests := map[string]struct {
		name    string
		want    string
		wantErr string
	}{
		"tsx":       {name: "src/a", want: "src/a.tsx"},
		"ts":        {name: "src/b", want: "src/b.ts"},
		"jsx":       {name: "src/c", want: "src/c.jsx"},
		"js":        {name: "src/d", wantErr: fs.ErrNotExist.Error()}, // a plain .js needs its extension
		"ambiguous": {name: "src/e", wantErr: "src/e is ambiguous: src/e.tsx, src/e.ts"},
		"directory": {name: "src/f", wantErr: fs.ErrNotExist.Error()},
		"missing":   {name: "src/g", wantErr: fs.ErrNotExist.Error()},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := importmap.Extensionless(app, tt.name)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCompiled(t *testing.T) {
	for ext, want := range map[string]bool{".tsx": true, ".ts": true, ".jsx": true, ".js": false, ".css": false, "": false} {
		assert.Equal(t, want, importmap.Compiled(ext), ext)
	}
}
