package main

import (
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
			assert.Equal(t, tt.want, heading.ReplaceAllString(tt.src, "<h1>{props.title} mark1</h1>"))
		})
	}
}

func TestReport_String(t *testing.T) {
	r := report{Machine: "linux/amd64, 4 cpus", Browser: "Chrome/1", Date: "2026-12-10",
		Results: []result{{Tool: "udone", Edit: "component", Runs: 20, Ms: lab.Stats{Median: 175, P25: 133, P75: 185, Max: 220}, Kept: 0}}}

	out := r.String()
	assert.Contains(t, out, "udone  component     20        175 [133 185] 220     0/20")
}
