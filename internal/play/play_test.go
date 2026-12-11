package play_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/play"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuild_React(t *testing.T) {
	resp := play.Build(t.Context(), play.Request{
		Framework: "react",
		Files: map[string]string{
			"main.tsx": `import { createRoot } from "react-dom/client";
import { Hello } from "./Hello.tsx";
createRoot(document.getElementById("root")!).render(<Hello name="udone" />);`,
			"Hello.tsx": `export function Hello(props: { name: string }) { return <h1>{props.name}</h1>; }`,
			"style.css": `h1 { color: #111; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["main.tsx"], `"@play/Hello.tsx"`)
	assert.Contains(t, resp.Compiled["main.tsx"], `jsxDEV`)
	assert.Contains(t, resp.HTML, `<script type="importmap">`)
	assert.Contains(t, resp.HTML, `"@udone/cjs.js":"data:text/javascript;base64,`)
	assert.Contains(t, resp.HTML, `"react":"data:text/javascript;base64,`)
	assert.Contains(t, resp.HTML, `sha384-`)
	assert.Contains(t, resp.HTML, `<style data-file="style.css">h1 { color: #111; }</style>`)
	assert.Contains(t, resp.ImportMap, `"/@udone/cjs/react.js"`)
}

func TestBuild_Preact(t *testing.T) {
	resp := play.Build(t.Context(), play.Request{
		Framework: "preact",
		Files: map[string]string{
			"main.tsx": `import { render } from "preact";
import { Msg } from "./Msg";
render(<Msg />, document.getElementById("root")!);`,
			"Msg.tsx": `export function Msg() { return <p>hi</p>; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["main.tsx"], `"@play/Msg.tsx"`)
	assert.Contains(t, resp.Compiled["main.tsx"], `preact/jsx-dev-runtime`)
	assert.NotContains(t, resp.HTML, `"@udone/cjs.js"`)
	assert.Contains(t, resp.HTML, `"preact":"https://cdn.jsdelivr.net/npm/preact@`)
}

func TestBuild_Solid(t *testing.T) {
	resp := play.Build(t.Context(), play.Request{
		Framework: "solid",
		Files: map[string]string{
			"main.tsx":  `// raw tsx ignored when precompiled is supplied`,
			"helper.ts": `export const label: string = "Solid 2.0";`,
		},
		Precompiled: map[string]string{
			"main.tsx": `import { render } from "@solidjs/web";
import { label } from "./helper.ts";
const msg: string = label;
render(() => msg, document.getElementById("root")!);`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["main.tsx"], `"@play/helper.ts"`)
	assert.NotContains(t, resp.Compiled["main.tsx"], `: string`)
	assert.NotContains(t, resp.Compiled["main.tsx"], `import.meta.hot`)
	assert.Contains(t, resp.Compiled["helper.ts"], `export const label = "Solid 2.0";`)
	assert.Contains(t, resp.HTML, `<link rel="modulepreload" href="https://cdn.jsdelivr.net/npm/solid-js@`)
	assert.Contains(t, resp.HTML, `integrity="sha384-`)
}

func TestBuild_Errors(t *testing.T) {
	t.Run("resolves .js import to .tsx source", func(t *testing.T) {
		resp := play.Build(t.Context(), play.Request{
			Framework: "react",
			Files: map[string]string{
				"main.tsx":     `import { TaskItem } from "./TaskItem.js"; export default TaskItem;`,
				"TaskItem.tsx": `export function TaskItem() { return <li />; }`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/TaskItem.tsx"`)
	})

	t.Run("syntax error", func(t *testing.T) {
		resp := play.Build(t.Context(), play.Request{
			Framework: "react",
			Files:     map[string]string{"main.tsx": `export const x = <;`},
		})
		assert.False(t, resp.OK)
		assert.NotEmpty(t, resp.Error)
	})

	t.Run("missing relative import", func(t *testing.T) {
		resp := play.Build(t.Context(), play.Request{
			Framework: "preact",
			Files:     map[string]string{"main.tsx": `import "./missing.tsx";`},
		})
		assert.False(t, resp.OK)
		assert.Contains(t, resp.Error, "cannot find")
	})

	t.Run("missing entry", func(t *testing.T) {
		resp := play.Build(t.Context(), play.Request{
			Framework: "react",
			Files:     map[string]string{"other.tsx": `export const a = 1;`},
		})
		assert.False(t, resp.OK)
		assert.Contains(t, resp.Error, "entry file")
	})

	t.Run("invalid framework", func(t *testing.T) {
		resp := play.Build(t.Context(), play.Request{
			Framework: "vue",
			Files:     map[string]string{"main.tsx": `export const a = 1;`},
		})
		assert.False(t, resp.OK)
		assert.Contains(t, resp.Error, "unknown framework")
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		resp := play.Build(ctx, play.Request{
			Framework: "react",
			Files:     map[string]string{"main.tsx": `export const a = 1;`},
		})
		assert.False(t, resp.OK)
	})

	t.Run("ignores relative import text in comments and strings", func(t *testing.T) {
		resp := play.Build(t.Context(), play.Request{
			Framework: "react",
			Files: map[string]string{
				"main.tsx": `// copied from "./missing.tsx"
/* import "./also-missing.tsx" */
export const msg = 'Load from "./missing.json"';
export const tpl = ` + "`" + `import("./nope.js")` + "`" + `;`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.NotContains(t, resp.Compiled["main.tsx"], `"@play/`)
		assert.Contains(t, resp.Compiled["main.tsx"], `./missing.json`)
	})

	t.Run("rejects importing non-mappable package.json or index.html", func(t *testing.T) {
		for _, target := range []string{"./package.json", "./index.html"} {
			resp := play.Build(t.Context(), play.Request{
				Framework: "react",
				Files: map[string]string{
					"index.html":   `<!doctype html><html><body><div id="root"></div><script type="module" src="/main.tsx"></script></body></html>`,
					"package.json": `{"private":true}`,
					"main.tsx":     `import x from "` + target + `"; console.log(x);`,
				},
			})
			assert.False(t, resp.OK)
			assert.Contains(t, resp.Error, "cannot find")
		}
	})
}

func TestBuild_EscapesClosingTags(t *testing.T) {
	resp := play.Build(t.Context(), play.Request{
		Framework: "preact",
		Files: map[string]string{
			"main.tsx":        `export const s = "</script>";`,
			"a</script>b.tsx": `export const x = 1;`,
			"style.css":       `/* </style> */ body { margin: 0; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.HTML, `\u003c/script\u003e`)
	assert.NotContains(t, resp.HTML, `"@play/a</script>b.tsx"`)
	assert.NotContains(t, resp.HTML, `/* </style> */`)
	assert.Contains(t, resp.HTML, `<\/style>`)
}

func TestBuild_NestedProjectWithIndexHTML(t *testing.T) {
	resp := play.Build(t.Context(), play.Request{
		Framework: "react",
		Files: map[string]string{
			"index.html": `<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <title>Custom Play Title</title>
    <link rel="stylesheet" href="/src/style.css" />
    <!-- importmap -->
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>`,
			"package.json": `{"private":true,"dependencies":{"react":"^19.3.1"}}`,
			"src/main.tsx": `import { createRoot } from "react-dom/client";
import App from "./App.tsx";
createRoot(document.getElementById("root")!).render(<App />);`,
			"src/App.tsx": `import { TaskItem } from "./components/TaskItem.tsx";
import type { Task } from "./types.ts";
export default function App() {
  const t: Task = { id: 1, text: "nested", done: false };
  return <ul><TaskItem task={t} /></ul>;
}`,
			"src/types.ts": `export type Task = { id: number; text: string; done: boolean };`,
			"src/components/TaskItem.tsx": `import type { Task } from "../types.ts";
export function TaskItem({ task }: { task: Task }) { return <li>{task.text}</li>; }`,
			"src/style.css": `body { margin: 0; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["src/main.tsx"], `"@play/src/App.tsx"`)
	assert.Contains(t, resp.Compiled["src/App.tsx"], `"@play/src/components/TaskItem.tsx"`)
	assert.Contains(t, resp.HTML, `<title>Custom Play Title</title>`)
	assert.Contains(t, resp.HTML, `<style data-file="src/style.css">body { margin: 0; }</style>`)
	assert.NotContains(t, resp.HTML, `<link rel="stylesheet" href="/src/style.css"`)
	assert.NotContains(t, resp.HTML, `<!-- importmap -->`)
	assert.Contains(t, resp.HTML, `import("@play/src/main.tsx")`)
}

func TestImportMapsMatchDemos(t *testing.T) {
	for _, fw := range []string{"react", "preact", "solid"} {
		t.Run(fw, func(t *testing.T) {
			embedded, err := os.ReadFile(filepath.Join("importmaps", fw+".json"))
			require.NoError(t, err)
			demo, err := os.ReadFile(filepath.Join("..", "..", "demos", fw, "js.importmap.json"))
			require.NoError(t, err)
			assert.Equal(t, demo, embedded, "internal/play/importmaps/%s.json must match demos/%s/js.importmap.json", fw, fw)
		})
	}
}
