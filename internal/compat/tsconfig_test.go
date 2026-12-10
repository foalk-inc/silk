package compat_test

import (
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Aliases kept in package.json work with the tsconfig.json udone writes, and
// before it has written one, as after a clone. What udone's file maps for the
// editor is never followed.
func TestTsconfig_Aliases(t *testing.T) {
	manifest := `{"udone":{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}}`
	tests := map[string]map[string]string{
		"udone's tsconfig.json": {
			"package.json":  manifest,
			"tsconfig.json": compat.Header + `{"compilerOptions":{"paths":{"@/*":["./src/*"],"greet":["./src/util.ts"]}}}`,
		},
		"none yet": {"package.json": manifest},
		"relative to a baseUrl": {
			"package.json": `{"udone":{"compilerOptions":{"baseUrl":"./src","paths":{"@/*":["*"]}}}}`,
		},
		"the app's own": {
			"tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		},
	}
	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			files["src/util.ts"] = `export const x = 1;`
			app := apptest.App(t, files)

			got, err := compat.Imports{TS: true}.Rewrite(app, "src/main.ts", `import { x } from "@/util"; import "greet"; console.log(x);`, false)

			require.NoError(t, err)
			assert.Contains(t, got, `"./util.ts"`)
			assert.Contains(t, got, `"greet"`)
		})
	}
}
