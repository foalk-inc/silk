package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testRegistry serves registry documents: name -> published versions, oldest
// first. deps lists the dependencies of a "name@version".
func testRegistry(tb testing.TB, published map[string][]string, deps map[string]map[string]string) string {
	tb.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		versions, ok := published[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		all := map[string]any{}
		for _, version := range versions {
			all[version] = map[string]any{
				"version":      version,
				"dependencies": deps[name+"@"+version],
				"dist": map[string]any{
					"tarball":   "https://example.test/" + name + ".tgz",
					"integrity": "sha512-z4PhNX7vuL3xVChQ1m2AB9Yg5AULVxXcg/SpIdNs6c5H0NE8XYXysP+DGNKHfuwvY7kxvUdBeoGlODJ6+SfaPg==",
				},
			}
		}
		assert.NoError(tb, json.NewEncoder(w).Encode(map[string]any{
			"name": name, "versions": all,
			"dist-tags": map[string]string{"latest": versions[len(versions)-1]},
		}))
	}))
	tb.Cleanup(server.Close)
	return server.URL + "/"
}

func testApp(tb testing.TB, files map[string]string) string {
	tb.Helper()
	app := tb.TempDir()
	for name, content := range files {
		testWrite(tb, filepath.Join(app, "src", name), content)
	}
	return app
}

func TestTidy_Add(t *testing.T) {
	h := testHelper(t)
	deps := map[string]map[string]string{"parent@1.0.0": {"held": "^1.0.0"}}
	before := testRegistry(t, map[string][]string{"parent": {"1.0.0"}, "held": {"1.0.0"}}, deps)
	_, lock, err := resolveAll(context.Background(), h, before, []string{"parent@^1.0.0"}, nil, false, 0)
	require.NoError(t, err)
	// A newer "held" appears after the lock was written.
	after := testRegistry(t, map[string][]string{
		"parent": {"1.0.0"}, "held": {"1.0.0", "1.5.0"}, "fresh": {"2.0.0", "2.3.0"},
	}, deps)
	app := testApp(t, map[string]string{
		"main.tsx": `import "parent"; import "held"; import "fresh/sub";`,
	})
	content := []byte(`{"name":"app","dependencies":{"parent":"^1.0.0"},"private":true}`)

	got, newLock, err := tidy(context.Background(), h, after, app, content, lock, 0)

	require.NoError(t, err)
	m, err := parseManifest(got)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"parent": "^1.0.0", "held": "^1.0.0", "fresh": "^2.3.0"}, m.Dependencies,
		"a locked package keeps its version; another one takes the newest")
	packages, _, err := resolveAll(context.Background(), h, after, m.reqs(), newLock, false, 0)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"parent": "1.0.0", "held": "1.0.0", "fresh": "2.3.0"}, versionsByName(packages),
		"installing the result must give the declared versions")
}

func TestTidy_Remove(t *testing.T) {
	app := testApp(t, map[string]string{
		"main.tsx":  `import "used";`,
		"other.ts":  `import "elsewhere"; export const a = 1;`, // not reached from main.tsx
		"types.ts":  `import type { T } from "typed-only"; export type U = T;`,
		"style.css": `@import "styles/base.css";`, // relative in CSS, but named
	})
	content := []byte(`{"dependencies":{"used":"1","elsewhere":"1","typed-only":"1","styles":"1","unused":"1"},
		"devDependencies":{"tool":"1"}}`)

	got, _, err := tidy(context.Background(), testHelper(t), testRegistry(t, nil, nil), app, content, nil, 0)

	require.NoError(t, err)
	m, err := parseManifest(got)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"used": "1", "elsewhere": "1", "typed-only": "1", "styles": "1"}, m.Dependencies)
	assert.Equal(t, map[string]string{"tool": "1"}, m.DevDependencies)
}

func TestTidy_NothingToDo(t *testing.T) {
	// URLs, node: and paths in CSS are not packages.
	app := testApp(t, map[string]string{
		"main.tsx": `import "used"; import "https://example.test/x.js"; import "node:fs"; import "./a.css";`,
		"a.css":    `@import "b.css"; p { background: url(c.png) }`,
		"b.css":    ``,
		"c.png":    ``,
	})
	content := []byte(`{ "dependencies": { "used": "1" } }`)

	got, _, err := tidy(context.Background(), testHelper(t), testRegistry(t, nil, nil), app, content, nil, 0)

	require.NoError(t, err)
	assert.Equal(t, string(content), string(got), "an unchanged file must not be reformatted")
}

func TestTidy_UnknownPackage(t *testing.T) {
	app := testApp(t, map[string]string{"main.tsx": `import "nope";`})
	registry := testRegistry(t, nil, nil)

	_, _, err := tidy(context.Background(), testHelper(t), registry, app, []byte(`{}`), nil, 0)

	assert.ErrorContains(t, err, "nope")
}

func TestWithDependencies(t *testing.T) {
	tests := map[string]struct {
		content string
		want    string
	}{
		"keeps order": {
			content: "{\"name\":\"a\",\"dependencies\":{},\"private\":true}",
			want:    "{\n  \"name\": \"a\",\n  \"dependencies\": {\n    \"b\": \">=1 <2\"\n  },\n  \"private\": true\n}\n",
		},
		"adds the field": {
			content: "{}",
			want:    "{\n  \"dependencies\": {\n    \"b\": \">=1 <2\"\n  }\n}\n",
		},
		"keeps CRLF": {
			content: "{\r\n}\r\n",
			want:    "{\r\n  \"dependencies\": {\r\n    \"b\": \">=1 <2\"\r\n  }\r\n}\r\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := withDependencies([]byte(tt.content), map[string]string{"b": ">=1 <2"})

			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}
