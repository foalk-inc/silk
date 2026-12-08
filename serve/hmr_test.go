package main

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func TestChange(t *testing.T) {
	h := testHelper(t)

	tests := map[string]struct {
		file    string
		content string
		want    string
	}{
		"component is swapped":              {file: "src/A.tsx", content: `export default function A() { return <p>a</p>; }`, want: "update"},
		"module without components reloads": {file: "src/a.tsx", content: `export const a = 1;`, want: "reload"},
		"syntax error is shown":             {file: "src/A.tsx", content: `export default function A() { return <p></q>; }`, want: "error"},
		"style sheet is swapped":            {file: "src/a.css", content: `p { color: red }`, want: "css"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := fstest.MapFS{tt.file: {Data: []byte(tt.content)}}

			got := change(app, h, tt.file)

			assert.Equal(t, tt.want, got.Type, got.Message)
		})
	}
}

func TestWithHotContext(t *testing.T) {
	plain := `export const a = 1;`
	assert.Equal(t, plain, withHotContext("/src/a.tsx", plain))

	hot := withHotContext("/src/a.tsx", `import.meta.hot.accept();`)
	assert.Contains(t, hot, `__silkHot("/src/a.tsx")`)
}
