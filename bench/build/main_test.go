package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foalk-inc/udone/bench/internal/lab"
)

func TestSize(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "index.html"), make([]byte, 100), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "assets"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "assets", "index.js"), make([]byte, 2000), 0o644))

	files, bytes, err := size(dir)
	require.NoError(t, err)
	assert.Equal(t, 2, files, "directories are not files")
	assert.Equal(t, int64(2100), bytes)
}

func TestSize_Missing(t *testing.T) {
	_, _, err := size(filepath.Join(t.TempDir(), "dist"))
	assert.Error(t, err, "a build that wrote nothing is a failed build")
}

func TestCV(t *testing.T) {
	tests := map[string]struct {
		v    []float64
		want float64
	}{
		"one run has no spread": {v: []float64{300}, want: 0},
		"no spread":             {v: []float64{300, 300, 300}, want: 0},
		"spread":                {v: []float64{100, 200, 300}, want: 50}, // 100 over the mean 200
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.InDelta(t, tt.want, cv(tt.v), 1e-9)
		})
	}
}

func TestMedian(t *testing.T) {
	v := []float64{900, 300, 600}
	assert.Equal(t, 600.0, median(v))
	assert.Equal(t, []float64{900, 300, 600}, v, "the runs keep their order")
}

func TestReport_String(t *testing.T) {
	r := report{
		Machine: "linux/amd64, 4 cpus", Date: "2026-12-10",
		Builds: []build{
			{Tool: "vite", Runs: 10, MedianMs: 812, CV: 4.2, Files: 3, Bytes: 219700},
			{Tool: "udone", Runs: 10, MedianMs: 290, CV: 3.1, Files: 8, Bytes: 10700},
		},
		PageLoads: []lab.Report{{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Runs: 40, A: "vite", B: "udone"}},
		Versions:  []string{"node v22.14.0"},
	}

	out := r.String()
	assert.Contains(t, out, "vite      10      812ms   4.2%      3     219.7")
	assert.Contains(t, out, "udone     10      290ms   3.1%      8      10.7")
	assert.Contains(t, out, "h2, rtt 50 ms")
	assert.Contains(t, out, "node v22.14.0")
}
