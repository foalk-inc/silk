package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplace(t *testing.T) {
	tests := map[string]struct {
		existing    *string
		content     string
		wantChanged bool
	}{
		"new file":          {existing: nil, content: "a", wantChanged: true},
		"same content":      {existing: new("a"), content: "a", wantChanged: false},
		"different content": {existing: new("a"), content: "b", wantChanged: true},
		"emptied":           {existing: new("a"), content: "", wantChanged: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "js.lock")
			if tt.existing != nil {
				require.NoError(t, os.WriteFile(file, []byte(*tt.existing), 0o644))
			}

			changed, err := Replace(file, []byte(tt.content))

			require.NoError(t, err)
			assert.Equal(t, tt.wantChanged, changed)
			got, err := os.ReadFile(file)
			require.NoError(t, err)
			assert.Equal(t, tt.content, string(got))
			left, err := os.ReadDir(dir)
			require.NoError(t, err)
			assert.Len(t, left, 1, "no temporary file may be left")
		})
	}
}

func TestReplace_MissingDirectory(t *testing.T) {
	_, err := Replace(filepath.Join(t.TempDir(), "nope", "js.lock"), []byte("a"))

	assert.Error(t, err)
}
