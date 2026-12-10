package compat_test

import (
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The aliases are those of package.json, wherever a tsconfig.json says
// otherwise: udone reads no tsconfig.json.
func TestTsconfig_Aliases(t *testing.T) {
	manifest := `{"udone":{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}}`
	tests := map[string]map[string]string{
		"package.json": {"package.json": manifest},
		"beside a tsconfig.json": {
			"package.json":  manifest,
			"tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./elsewhere/*"],"greet":["./src/util.ts"]}}}`,
		},
		"relative to a baseUrl": {
			"package.json": `{"udone":{"compilerOptions":{"baseUrl":"./src","paths":{"@/*":["*"]}}}}`,
		},
	}
	for name, files := range tests {
		t.Run(name, func(t *testing.T) {
			files["src/util.ts"] = `export const x = 1;`
			app := apptest.App(t, files)

			got, err := compat.Imports{TS: true}.Rewrite(app, "src/main.ts", `import { x } from "@/util"; import "greet"; console.log(x);`, false)

			require.NoError(t, err)
			assert.Contains(t, got, `"./util.ts"`)
			assert.Contains(t, got, `"greet"`, "a tsconfig.json's own aliases are not followed")
		})
	}
}

// An alias only a tsconfig.json declares is not one.
func TestTsconfig_Ignored(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"tsconfig.json": `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		"src/util.ts":   `export const x = 1;`,
	})

	got, err := compat.Imports{TS: true}.Rewrite(app, "src/main.ts", `import { x } from "@/util"; console.log(x);`, false)

	require.NoError(t, err)
	assert.Contains(t, got, `"@/util"`)
}
