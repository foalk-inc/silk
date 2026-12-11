package check_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// features is web-features' data.json with the keys the tests look for, each
// a feature of its own, named after its key.
func features(t *testing.T, keys ...string) *baseline.Data {
	t.Helper()
	all := map[string]any{}
	for _, key := range keys {
		all[key] = map[string]any{"kind": "feature", "name": key, "status": map[string]any{"by_compat_key": map[string]any{
			key: map[string]any{"baseline": "high", "baseline_low_date": "2020-01-01", "support": map[string]string{"chrome": "1"}},
		}}}
	}
	browsers := map[string]any{}
	for _, id := range []string{"chrome", "chrome_android", "edge", "firefox", "firefox_android", "safari", "safari_ios"} {
		browsers[id] = map[string]string{"name": id}
	}
	content, err := json.Marshal(map[string]any{"browsers": browsers, "features": all})
	require.NoError(t, err)
	d, err := baseline.Parse(content)
	require.NoError(t, err)
	return d
}

var keys = []string{
	"api.fetch", "api.structuredClone", "api.console.log", "api.Document.startViewTransition", "api.Element.append",
	"api.ResizeObserver", "api.ResizeObserver.ResizeObserver", "api.ResizeObserver.observe",
	"javascript.builtins.Array.at", "javascript.builtins.TypedArray.at", "javascript.builtins.Object.groupBy",
}

func TestCheck_Features(t *testing.T) {
	tests := map[string]struct {
		main string
		want []string // "line:col key"
	}{
		"a global function": {
			main: `const c = structuredClone({});`,
			want: []string{"1:11 api.structuredClone"},
		},
		"a method of a global, put on the global": {
			main: `console.log(1);`,
			want: []string{"1:9 api.console.log"},
		},
		"a method of the DOM": {
			main: `document.startViewTransition();`,
			want: []string{"1:10 api.Document.startViewTransition"},
		},
		"a method of a mixin, put on the interface that includes it": {
			main: `declare const div: HTMLDivElement; div.append("x");`,
			want: []string{"1:40 api.Element.append"},
		},
		"a constructor and its method": {
			main: `new ResizeObserver(() => {}).observe(document.body);`,
			want: []string{"1:5 api.ResizeObserver.ResizeObserver", "1:30 api.ResizeObserver.observe"},
		},
		"a method of a JavaScript built-in": {
			main: `const n = [1, 2].at(-1);`,
			want: []string{"1:18 javascript.builtins.Array.at"},
		},
		"a method of a typed array, put on TypedArray": {
			main: `const n = new Uint8Array(2).at(0);`,
			want: []string{"1:29 javascript.builtins.TypedArray.at"},
		},
		"a static method": {
			main: `const g = Object.groupBy([1], (n) => String(n));`,
			want: []string{"1:18 javascript.builtins.Object.groupBy"},
		},
		"a type is no use": {
			main: `let o: ResizeObserver | undefined; let f: typeof fetch | undefined; console.info(o, f);`,
		},
		"what the app declares is not the platform's": {
			main: `function structuredClone(x: number) { return x; } const n = structuredClone(1);`,
		},
		"what a package declares is not the platform's": {
			main: `import { fetch } from "kit"; fetch();`,
		},
	}
	tree := apptest.App(t, map[string]string{
		"kit/package.json": `{"name":"kit","types":"./index.d.ts"}`,
		"kit/index.d.ts":   `export declare function fetch(): void;`,
	})
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main + "\nexport {};"})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, Features: features(t, keys...)})

			require.NoError(t, err)
			assert.Empty(t, got.Errors)
			var uses []string
			for _, u := range got.Uses {
				assert.Equal(t, "src/main.ts", u.File)
				uses = append(uses, fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestCheck_NoFeatures(t *testing.T) {
	app := apptest.App(t, map[string]string{"src/main.ts": `console.log(structuredClone(1));`})

	got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir()})

	require.NoError(t, err)
	assert.Nil(t, got.Uses, "without data, nothing is looked up")
}
