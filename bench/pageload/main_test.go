package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuantile(t *testing.T) {
	tests := map[string]struct {
		sorted []float64
		q      float64
		want   float64
	}{
		"one value":      {sorted: []float64{7}, q: 0.5, want: 7},
		"min":            {sorted: []float64{1, 2, 3, 4}, q: 0, want: 1},
		"max":            {sorted: []float64{1, 2, 3, 4}, q: 1, want: 4},
		"median of even": {sorted: []float64{1, 2, 3, 4}, q: 0.5, want: 2.5},
		"first quartile": {sorted: []float64{10, 20, 30, 40, 50}, q: 0.25, want: 20},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.InDelta(t, tt.want, quantile(tt.sorted, tt.q), 1e-9)
		})
	}
}

func TestMedian_DoesNotSort(t *testing.T) {
	v := []float64{3, 1, 2}
	assert.Equal(t, 2.0, median(v))
	assert.Equal(t, []float64{3, 1, 2}, v)
}

func TestSummarize(t *testing.T) {
	got := summarize([]float64{100, 100, 100, 100})
	assert.Equal(t, stats{Median: 100, P25: 100, P75: 100, CV: 0, Max: 100}, got)

	got = summarize([]float64{2, 4, 4, 4, 5, 5, 7, 9})
	assert.Equal(t, 9.0, got.Max)
	assert.InDelta(t, 4.5, got.Median, 1e-9)
	assert.InDelta(t, 42.76, got.CV, 0.01) // sample standard deviation 2.138 over the mean 5
}

func TestBootstrapDifference(t *testing.T) {
	slow := []float64{100, 101, 99, 100, 102, 98, 100, 101, 99, 100}
	fast := []float64{50, 51, 49, 50, 52, 48, 50, 51, 49, 50}

	low, high := bootstrapDifference(slow, fast)
	assert.Less(t, high, 0.0, "the interval of a clear gain excludes 0")
	assert.Less(t, low, high)

	low, high = bootstrapDifference(slow, slow)
	assert.LessOrEqual(t, low, 0.0, "the same runs against themselves include 0")
	assert.GreaterOrEqual(t, high, 0.0)
}

func TestCompare(t *testing.T) {
	results := map[string][]sample{
		"plain":   {{Ready: 1000, LCP: 1200, Requests: 65, Bytes: 845000, Waves: 10}, {Ready: 1000, LCP: 1200, Requests: 65, Bytes: 845000, Waves: 10}},
		"preload": {{Ready: 500, LCP: 600, Requests: 65, Bytes: 854000, Waves: 1}, {Ready: 500, LCP: 600, Requests: 65, Bytes: 854000, Waves: 1}},
	}
	metrics := compare(results)

	byName := map[string]metric{}
	for _, m := range metrics {
		byName[m.Name] = m
	}
	require.Len(t, byName, 5)
	assert.InDelta(t, -50, byName["ready"].Change, 1e-9)
	assert.InDelta(t, -50, byName["lcp"].Change, 1e-9)
	assert.InDelta(t, 0, byName["requests"].Change, 1e-9)
	assert.InDelta(t, 1.065, byName["transferred"].Change, 0.001)
	assert.InDelta(t, -90, byName["roundTrips"].Change, 1e-9)
	assert.Equal(t, "ms", byName["ready"].Unit)
}

func TestReport_JSON(t *testing.T) {
	r := report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Runs: 3, Stalled: map[string]int{"preload": 1},
		Metrics: []metric{{Name: "ready", Unit: "ms", Plain: stats{Median: 2}, Preload: stats{Median: 1}, Change: -50}}}

	data, err := json.Marshal(r)
	require.NoError(t, err)
	// The site reads these names.
	assert.JSONEq(t, `{"date":"","browser":"Chrome/1","protocol":"h2","rttMs":50,"mbps":20,"runs":3,"stalled":{"preload":1},
		"metrics":[{"name":"ready","unit":"ms","plain":{"median":2,"p25":0,"p75":0,"cv":0,"max":0},
		"preload":{"median":1,"p25":0,"p75":0,"cv":0,"max":0},"change":-50,"low":0,"high":0}]}`, string(data))
}

func TestReport_Write(t *testing.T) {
	r := report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Runs: 3, Stalled: map[string]int{},
		Metrics: []metric{{Name: "ready", Plain: stats{Median: 886}, Preload: stats{Median: 604}, Change: -31.9, Low: -32.8, High: -30.9}}}

	var out bytes.Buffer
	r.write(&out)
	assert.Contains(t, out.String(), "h2, rtt 50 ms, 20 Mbit/s, 3 runs per variant")
	assert.Contains(t, out.String(), "-31.9% [-32.8%, -30.9%]")
}

func TestPreloadLink(t *testing.T) {
	tests := map[string]struct {
		html string
		want string
	}{
		"links go, the rest stays": {
			html: `<head><link rel="modulepreload" href="./a.js"><link rel="modulepreload" href="https://x/b.js" integrity="sha384-1" crossorigin="anonymous"><script type="module" src="./main.js"></script></head>`,
			want: `<head><script type="module" src="./main.js"></script></head>`,
		},
		"no links": {html: `<head></head>`, want: `<head></head>`},
		"a stylesheet is not one": {
			html: `<link rel="stylesheet" href="./a.css">`,
			want: `<link rel="stylesheet" href="./a.css">`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(preloadLink.ReplaceAll([]byte(tt.html), nil)))
		})
	}
}
