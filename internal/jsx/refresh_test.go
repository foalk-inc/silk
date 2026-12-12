package jsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const module = `import { useState, memo, forwardRef } from "react";
import * as React from "react";
export default function Counter(props: { title: string }) {
  const [count, setCount] = useState(0);
  return <p>{props.title}{count}</p>;
}
export const Arrow = (p: { a: string }) => <b>{p.a}</b>;
const Block = () => {
  const r = React.useRef(null);
  return <i ref={r} />;
};
export const Memo = memo(function Inner() { return <Block />; });
const Ref = forwardRef<HTMLParagraphElement>((p, ref) => <p ref={ref} />);
const MAX = 5;
const Ctx = React.createContext(null);
function helper() { return MAX; }
export function useThing() { return useState(1); }
export { Ref };
`

func TestComponents(t *testing.T) {
	code, err := Compiler{ImportSource: "react"}.Compile(t.Context(), "Counter.tsx", []byte(module))
	require.NoError(t, err)

	names, _ := components(code)
	assert.Equal(t, []string{"Counter", "Arrow", "Block", "Memo", "Ref"}, names)
}

func TestSignature(t *testing.T) {
	code, err := Compiler{ImportSource: "react"}.Compile(t.Context(), "Counter.tsx", []byte(module))
	require.NoError(t, err)

	assert.Equal(t, "useState,useRef,useThing,useState", signature(code))
}

func TestCompiler_Compile_Refresh(t *testing.T) {
	tests := map[string]struct {
		source  string
		want    []string
		wantNot []string
	}{
		"components": {
			source: `export default function App() { return <p />; }`,
			want: []string{
				`import __udoneRuntime from "react-refresh/runtime";`,
				`globalThis.__udoneRefresh(__udoneRuntime, import.meta.url, "")`,
				`__udoneRefresh.register(App, "App");`,
				`if (import.meta.hot) __udoneRefresh.accept(import.meta.hot);`,
			},
		},
		"no components": {
			source:  `import { createRoot } from "react-dom/client"; createRoot(document.body).render(<p />);`,
			wantNot: []string{"react-refresh", "import.meta.hot"},
		},
		"a string that looks like a declaration": {
			source: "export const App = () => <p>{`\nfunction Fake() {}\n`}</p>;",
			want:   []string{`if (typeof Fake !== "undefined") __udoneRefresh.register(Fake, "Fake");`},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Compiler{ImportSource: "react", Refresh: true}.Compile(t.Context(), "App.tsx", []byte(tt.source))

			require.NoError(t, err)
			for _, want := range tt.want {
				assert.Contains(t, got, want)
			}
			for _, not := range tt.wantNot {
				assert.NotContains(t, got, not)
			}
		})
	}
}

func TestCompiler_Compile_RefreshOff(t *testing.T) {
	got, err := Compiler{ImportSource: "react"}.Compile(t.Context(), "App.tsx", []byte(`export default function App() { return <p />; }`))

	require.NoError(t, err)
	assert.NotContains(t, got, "react-refresh")
}
