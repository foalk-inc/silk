package importmap

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMetaName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "trees", "abc")
	tests := map[string]struct {
		file string
		want string
	}{
		"inside":  {file: filepath.Join(dir, "solid-js", "dist", "solid.js"), want: "solid-js/dist/solid.js"},
		"outside": {file: filepath.Join(filepath.Dir(filepath.Dir(dir)), "app", "src", "main.tsx"), want: "../../app/src/main.tsx"},
	}
	if runtime.GOOS == "windows" {
		tests["another volume"] = struct {
			file string
			want string
		}{file: `\\server\share\app\src\main.tsx`, want: "//server/share/app/src/main.tsx"}
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, metaName(dir, tt.file))
		})
	}
}
