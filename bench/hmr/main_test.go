package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/foalk-inc/udone/bench/internal/lab"
)

func TestHeading(t *testing.T) {
	tests := map[string]struct {
		src  string
		want string
	}{
		"first edit": {
			src:  `<section><h1>{props.title}</h1></section>`,
			want: `<section><h1>{props.title} mark1</h1></section>`,
		},
		"a later edit replaces the last mark": {
			src:  `<section><h1>{props.title} mark0</h1></section>`,
			want: `<section><h1>{props.title} mark1</h1></section>`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(counter.edit([]byte(tt.src), "mark1")))
		})
	}
}

func TestGenerated_Edit(t *testing.T) {
	tests := map[string]struct {
		src  string
		want string
	}{
		"first edit": {
			src:  `{props.label ?? "C99"}: {count}`,
			want: `{props.label ?? "C99 mark1"}: {count}`,
		},
		"a later edit replaces the last mark": {
			src:  `{props.label ?? "C99 mark0"}: {count}`,
			want: `{props.label ?? "C99 mark1"}: {count}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(generated(100).edit([]byte(tt.src), "mark1")))
		})
	}
}

func TestGenerated(t *testing.T) {
	g := generated(1000)

	assert.Equal(t, "C999.tsx", filepath.Base(g.file))
	assert.Equal(t, ": 1000", g.clicked, "the leaf starts at 999")
	assert.Contains(t, g.button, `/^C999\b/`)
}

func TestReport_String(t *testing.T) {
	tests := map[string]struct {
		modules int
		app     string
	}{
		"the counter":     {modules: 0, app: "the counter;"},
		"a generated app": {modules: 1000, app: "1000 components;"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := report{Machine: "linux/amd64, 4 cpus", Browser: "Chrome/1", Date: "2026-12-10", Modules: tt.modules,
				Results: []result{{Tool: "udone", Edit: "component", Runs: 20, Ms: lab.Stats{Median: 175, P25: 133, P75: 185, Max: 220}, Kept: 0}}}

			out := r.String()
			assert.Contains(t, out, tt.app)
			assert.Contains(t, out, "udone  component     20        175 [133 185] 220     0/20")
		})
	}
}
