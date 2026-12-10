package lab

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foalk-inc/udone/bench/internal/browser"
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
	assert.Equal(t, Stats{Median: 100, P25: 100, P75: 100, CV: 0, Max: 100}, Summarize([]float64{100, 100, 100, 100}))
	assert.Equal(t, Stats{Median: 5, P25: 5, P75: 5, CV: 0, Max: 5}, Summarize([]float64{5}), "one run has no spread")

	got := Summarize([]float64{2, 4, 4, 4, 5, 5, 7, 9})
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

func TestMetrics(t *testing.T) {
	a := []browser.Sample{{Ready: 1000, LCP: 1200, Requests: 65, Bytes: 845000, Waves: 10}, {Ready: 1000, LCP: 1200, Requests: 65, Bytes: 845000, Waves: 10}}
	b := []browser.Sample{{Ready: 500, LCP: 600, Requests: 65, Bytes: 854000, Waves: 1}, {Ready: 500, LCP: 600, Requests: 65, Bytes: 854000, Waves: 1}}

	byName := map[string]Metric{}
	for _, m := range metrics(a, b) {
		byName[m.Name] = m
	}
	require.Len(t, byName, 5)
	assert.InDelta(t, -50, byName["ready"].Change, 1e-9)
	assert.InDelta(t, -50, byName["lcp"].Change, 1e-9)
	assert.InDelta(t, 0, byName["requests"].Change, 1e-9)
	assert.InDelta(t, 1.065, byName["transferred"].Change, 0.001)
	assert.InDelta(t, -90, byName["roundTrips"].Change, 1e-9)
	assert.Equal(t, "ms", byName["ready"].Unit)

	assert.Empty(t, metrics(a, nil), "a variant whose every load stalled has nothing to compare")
}

func TestPercentOf(t *testing.T) {
	assert.Equal(t, 50.0, percentOf(1, 2))
	assert.Equal(t, 0.0, percentOf(1, 0), "JSON has no infinity")
}

func TestReport_JSON(t *testing.T) {
	r := Report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Runs: 3, A: "plain", B: "preload", Stalled: map[string]int{"preload": 1},
		Metrics: []Metric{{Name: "ready", Unit: "ms", A: Stats{Median: 2}, B: Stats{Median: 1}, Change: -50}}}

	data, err := json.Marshal(r)
	require.NoError(t, err)
	// The site reads these names.
	assert.JSONEq(t, `{"date":"","browser":"Chrome/1","protocol":"h2","rttMs":50,"mbps":20,"runs":3,"a":"plain","b":"preload","stalled":{"preload":1},
		"metrics":[{"name":"ready","unit":"ms","a":{"median":2,"p25":0,"p75":0,"cv":0,"max":0},
		"b":{"median":1,"p25":0,"p75":0,"cv":0,"max":0},"change":-50,"low":0,"high":0}]}`, string(data))
}

func TestReport_String(t *testing.T) {
	r := Report{Browser: "Chrome/1", Protocol: "h2", RTT: 50, Mbps: 20, Runs: 3, A: "plain", B: "preload", Stalled: map[string]int{},
		Metrics: []Metric{{Name: "ready", A: Stats{Median: 886}, B: Stats{Median: 604}, Change: -31.9, Low: -32.8, High: -30.9}}}

	out := r.String()
	assert.Contains(t, out, "h2, rtt 50 ms, 20 Mbit/s, first visit, 3 runs per variant")
	assert.Contains(t, out, "preload (median")
	assert.Contains(t, out, "-31.9% [-32.8%, -30.9%]")
}

func TestGzipped(t *testing.T) {
	body := strings.Repeat("export const x = 1;\n", 100)
	h := gzipped(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = io.WriteString(w, body) // not actionable: a recorder
	}))

	req := httptest.NewRequest(http.MethodGet, "/a.js", nil)
	req.Header.Set("Accept-Encoding", "gzip, br")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
	assert.Empty(t, rec.Header().Get("Content-Length"), "the uncompressed length would cut the body")
	zr, err := gzip.NewReader(rec.Body)
	require.NoError(t, err)
	got, err := io.ReadAll(zr)
	require.NoError(t, err)
	assert.Equal(t, body, string(got))

	plain := httptest.NewRecorder()
	h.ServeHTTP(plain, httptest.NewRequest(http.MethodGet, "/a.js", nil))
	assert.Empty(t, plain.Header().Get("Content-Encoding"))
	assert.Equal(t, body, plain.Body.String())
}

func TestHashed(t *testing.T) {
	tests := map[string]struct {
		path string
		want bool
	}{
		"udone module":         {path: "/udone/src/parts/Counter.1a2b3c4d.js", want: true},
		"vite asset":           {path: "/vite/assets/index-B4xY_9zQ.js", want: true},
		"vite stylesheet":      {path: "/vite/assets/index-Cq1w2e3r.css", want: true},
		"unhashed module":      {path: "/udone/src/parts/Counter.js"},
		"page":                 {path: "/udone/index.html"},
		"name with a short id": {path: "/udone/src/C.1a2b.js"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, hashed.MatchString(tt.path))
		})
	}
}
