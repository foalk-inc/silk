package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/foalk-inc/udone/bench/internal/lab"
)

func TestReport_String(t *testing.T) {
	r := report{Machine: "linux/amd64, 4 cpus", Browser: "Chrome/1", Date: "2026-12-10", Versions: []string{"node v22.14.0"},
		Results: []result{{Tool: "vite", Modules: 1000, Start: "first", Runs: 10,
			Server: lab.Stats{Median: 1056}, Page: lab.Stats{Median: 4938}, Total: lab.Stats{Median: 5963, P25: 5787, P75: 7122}}}}

	out := r.String()
	assert.Contains(t, out, "vite       1000 first     10     1056ms     4938ms       5963 [5787 7122]")
	assert.Contains(t, out, "node v22.14.0")
}
