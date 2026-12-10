// Package lab compares how two builds of a page load in headless Chrome, over
// an emulated network, for the benchmarks.
package lab

import (
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/foalk-inc/udone/bench/internal/browser"
)

// Serve serves the directories below root at /<name>/ and the packages of
// tree at /npm/<name>@<version>/, over HTTP/2 (or only HTTP/1.1), with no
// delay of its own. It caches as a static host and a CDN commonly do: the
// pages' files are revalidated on every use, but a file whose name carries
// its hash (see hashed) and a package, whose URL names its version, are kept
// for a year. Text is gzipped when the browser accepts it. It answers over TLS with cert, which the browser must trust: see
// Certificate.
func Serve(root, tree string, port int, http1 bool, cert tls.Certificate) (*http.Server, error) {
	mux := http.NewServeMux()
	files := http.FileServer(http.Dir(root))
	packages := regexp.MustCompile(`^/npm/((?:@[^/]+/)?[^/@]+)@[^/]+/(.*)$`)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if m := packages.FindStringSubmatch(r.URL.Path); m != nil && tree != "" {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			http.ServeFile(w, r, filepath.Join(tree, filepath.FromSlash(path.Join(m[1], m[2]))))
			return
		}
		if hashed.MatchString(r.URL.Path) {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if path.Ext(r.URL.Path) == ".js" {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		}
		files.ServeHTTP(w, r)
	})
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	protocols := []string{"h2", "http/1.1"}
	if http1 {
		protocols = []string{"http/1.1"}
	}
	srv := &http.Server{
		Handler:           gzipped(mux),
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: protocols},
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		// ServeTLS returns http.ErrServerClosed once srv.Close ends it; there is no other caller to tell.
		_ = srv.ServeTLS(ln, "", "") // not actionable: the server only ends with srv.Close
	}()
	return srv, nil
}

// hashed matches the paths of files named by their content, which a host can
// keep for good: udone's modules (Counter.1a2b3c4d.js) and whatever Vite
// writes below assets/, whose names all carry a hash.
var hashed = regexp.MustCompile(`(/assets/[^/]+|\.[0-9a-f]{8}\.js)$`)

// gzipped compresses every answer of next for a browser that accepts gzip.
// Pages, scripts and styles are all text here, and nothing else is served.
func gzipped(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		zw := gzip.NewWriter(w)
		defer func() { _ = zw.Close() }() // not actionable: the client sees a cut body
		next.ServeHTTP(gzipWriter{ResponseWriter: w, w: zw}, r)
	})
}

// gzipWriter sends what is written through w, and drops the length the
// file server sets, which is that of the uncompressed file.
type gzipWriter struct {
	http.ResponseWriter
	w io.Writer
}

func (g gzipWriter) WriteHeader(code int) {
	g.Header().Del("Content-Length")
	g.ResponseWriter.WriteHeader(code)
}

func (g gzipWriter) Write(b []byte) (int, error) {
	g.Header().Del("Content-Length")
	return g.w.Write(b)
}

// Certificate makes a certificate for 127.0.0.1 for one run, and the flag
// that has Chrome trust it by its key. Chrome caches nothing from a host it
// does not trust, so --ignore-certificate-errors would spoil a returning
// visit; trusted by its key, the host is cached like any other.
func Certificate() (cert tls.Certificate, chromeFlag string, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "udone bench"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	sum := sha256.Sum256(spki)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key},
		"--ignore-certificate-errors-spki-list=" + base64.StdEncoding.EncodeToString(sum[:]), nil
}

// stalled is how long a load may take before it counts as stuck, not slow.
const stalled = 10 * time.Second

// Variant is one of the two pages compared.
type Variant struct {
	Name string
	URL  string
}

// Report is what a comparison found, and what the benchmarks write as JSON.
type Report struct {
	Date     string         `json:"date"`
	Commit   string         `json:"commit,omitempty"`
	Browser  string         `json:"browser"`
	Protocol string         `json:"protocol"`
	RTT      int            `json:"rttMs"`
	Mbps     float64        `json:"mbps"`             // 0: unlimited
	Repeat   bool           `json:"repeat,omitempty"` // a returning visit
	Runs     int            `json:"runs"`             // per variant, stalled ones included
	A        string         `json:"a"`                // the variant the changes are against
	B        string         `json:"b"`
	Stalled  map[string]int `json:"stalled"`
	Metrics  []Metric       `json:"metrics"`
}

// Metric compares one measure of the two variants. Change is that of the
// median of B against A, in percent, and Low and High bound it at 95%.
type Metric struct {
	Name   string  `json:"name"`
	Unit   string  `json:"unit"`
	A      Stats   `json:"a"`
	B      Stats   `json:"b"`
	Change float64 `json:"change"`
	Low    float64 `json:"low"`
	High   float64 `json:"high"`
}

// Stats summarizes the runs of one variant.
type Stats struct {
	Median float64 `json:"median"`
	P25    float64 `json:"p25"`
	P75    float64 `json:"p75"`
	CV     float64 `json:"cv"` // percent
	Max    float64 `json:"max"`
}

// Network is the emulated connection, and the protocol the server offers.
type Network struct {
	RTT    int     // ms; 0 with Mbps 0: no emulation
	Mbps   float64 // 0: unlimited
	HTTP1  bool
	Repeat bool // measure a returning visit, with the cache of a first one
}

// Compare loads a and b runs times each, in fresh contexts and in an order
// that alternates at random, so slow drifts of the machine hit both. A load
// that takes longer than stalled, or never ends, is counted and left out.
func Compare(ctx context.Context, b *browser.Browser, a, other Variant, runs int, n Network) (Report, error) {
	emulation := browser.Network{Latency: n.RTT, BytesPerSecond: n.Mbps * 1e6 / 8}
	if n.Mbps == 0 {
		emulation.BytesPerSecond = -1 // the protocol's "no limit"
	}
	load := b.Load
	if n.Repeat {
		load = b.Revisit
	}
	variants := []Variant{a, other}
	// One load of each, thrown away: the first start of Chrome is slow.
	for _, v := range variants {
		if _, err := load(ctx, v.URL, emulation); err != nil {
			return Report{}, fmt.Errorf("%s: %w", v.Name, err)
		}
	}
	results := map[string][]browser.Sample{}
	stuck := map[string]int{}
	for range runs {
		order := slices.Clone(variants)
		if mathrand.IntN(2) == 0 {
			slices.Reverse(order)
		}
		for _, v := range order {
			s, err := load(ctx, v.URL, emulation)
			if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
				stuck[v.Name]++ // never finished within Load's own limit
				continue
			}
			if err != nil {
				return Report{}, fmt.Errorf("%s: %w", v.Name, err)
			}
			if time.Duration(s.Ready*float64(time.Millisecond)) > stalled {
				stuck[v.Name]++
				continue
			}
			results[v.Name] = append(results[v.Name], s)
		}
	}
	r := Report{
		Date: time.Now().UTC().Format(time.DateOnly), Browser: b.Version, Protocol: "h2",
		RTT: n.RTT, Mbps: n.Mbps, Repeat: n.Repeat, Runs: runs, A: a.Name, B: other.Name, Stalled: stuck,
		Metrics: metrics(results[a.Name], results[other.Name]),
	}
	if n.HTTP1 {
		r.Protocol = "http/1.1"
	}
	return r, nil
}

func metrics(a, b []browser.Sample) []Metric {
	column := func(samples []browser.Sample, f func(browser.Sample) float64) []float64 {
		out := make([]float64, len(samples))
		for i, s := range samples {
			out[i] = f(s)
		}
		return out
	}
	measures := []struct {
		name, unit string
		f          func(browser.Sample) float64
	}{
		{"ready", "ms", func(s browser.Sample) float64 { return s.Ready }},
		{"lcp", "ms", func(s browser.Sample) float64 { return s.LCP }},
		{"requests", "", func(s browser.Sample) float64 { return float64(s.Requests) }},
		{"transferred", "kB", func(s browser.Sample) float64 { return s.Bytes / 1000 }},
		{"roundTrips", "", func(s browser.Sample) float64 { return float64(s.Waves) }},
	}
	var out []Metric
	if len(a) == 0 || len(b) == 0 {
		return out // every load of one variant stalled: nothing to compare
	}
	for _, m := range measures {
		x, y := column(a, m.f), column(b, m.f)
		low, high := bootstrapDifference(x, y)
		base := median(x)
		out = append(out, Metric{
			Name: m.name, Unit: m.unit, A: Summarize(x), B: Summarize(y),
			Change: percentOf(median(y)-base, base), Low: percentOf(low, base), High: percentOf(high, base),
		})
	}
	return out
}

// String is the table the benchmarks print.
func (r Report) String() string {
	var w strings.Builder
	visit := "first visit"
	if r.Repeat {
		visit = "returning visit"
	}
	fmt.Fprintf(&w, "%s, %s, rtt %d ms, %.0f Mbit/s, %s, %d runs per variant, stalled %v\n", r.Browser, r.Protocol, r.RTT, r.Mbps, visit, r.Runs, r.Stalled)
	fmt.Fprintf(&w, "\n%-12s %36s %36s  %s\n", "", r.A+" (median [p25 p75] cv max)", r.B+" (median [p25 p75] cv max)", "change of the median, 95% interval")
	cell := func(s Stats) string {
		return fmt.Sprintf("%.0f [%.0f %.0f] %.1f%% %.0f", s.Median, s.P25, s.P75, s.CV, s.Max)
	}
	for _, m := range r.Metrics {
		fmt.Fprintf(&w, "%-12s %36s %36s  %+.1f%% [%+.1f%%, %+.1f%%]\n", m.Name, cell(m.A), cell(m.B), m.Change, m.Low, m.High)
	}
	fmt.Fprintln(&w, "\nA change is real only if its interval excludes 0.")
	return w.String()
}

// percentOf is part over whole in percent, and 0 when whole is: JSON has no
// infinity, and a measure that is 0 in every run has nothing to compare.
func percentOf(part, whole float64) float64 {
	if whole == 0 {
		return 0
	}
	return 100 * part / whole
}

// Summarize is the median, quartiles, spread and maximum of v, which must
// not be empty.
func Summarize(v []float64) Stats {
	s := slices.Clone(v)
	slices.Sort(s)
	mean := 0.0
	for _, x := range s {
		mean += x
	}
	mean /= float64(len(s))
	variance := 0.0
	for _, x := range s {
		variance += (x - mean) * (x - mean)
	}
	cv := 0.0
	if len(s) > 1 {
		cv = percentOf(math.Sqrt(variance/float64(len(s)-1)), mean)
	}
	return Stats{Median: median(s), P25: quantile(s, 0.25), P75: quantile(s, 0.75), CV: cv, Max: s[len(s)-1]}
}

func median(v []float64) float64 {
	s := slices.Clone(v)
	slices.Sort(s)
	return quantile(s, 0.5)
}

// quantile of a sorted slice, by interpolation.
func quantile(s []float64, q float64) float64 {
	pos := q * float64(len(s)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	return s[lo] + (s[hi]-s[lo])*(pos-float64(lo))
}

// bootstrapDifference is the 95% interval of the difference of the medians
// of b and a, from resamples with replacement.
func bootstrapDifference(a, b []float64) (low, high float64) {
	resample := func(v []float64) float64 {
		r := make([]float64, len(v))
		for i := range r {
			r[i] = v[mathrand.IntN(len(v))]
		}
		return median(r)
	}
	diffs := make([]float64, 4000)
	for i := range diffs {
		diffs[i] = resample(b) - resample(a)
	}
	slices.Sort(diffs)
	return quantile(diffs, 0.025), quantile(diffs, 0.975)
}
