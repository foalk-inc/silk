// Command pageload measures how fast a built app loads in headless Chrome,
// with and without the modulepreload links that build writes.
//
// It serves the build over HTTP/2 (a throwaway certificate, accepted only by
// the Chrome it starts), with the packages from the local tree that install
// unpacked, and has Chrome itself emulate the network: a round trip time and a
// bandwidth. Every run is a new browser context, so no cache survives, and the
// two variants alternate, so slow drifts of the machine hit both.
//
// Make the build with its packages below this server:
//
//	udone build -cache C -cdn https://127.0.0.1:8443/npm/ -out /tmp/dist site
//	go run ./bench/pageload -dist /tmp/dist -tree C/trees/<lock id>
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"math/big"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/foalk-inc/udone/bench/internal/browser"
)

func main() {
	dist := flag.String("dist", "", "output of build, made with -cdn https://127.0.0.1:<port>/npm/")
	tree := flag.String("tree", "", "the unpacked packages, <cache>/trees/<lock id>")
	port := flag.Int("port", 8443, "port of the server")
	chrome := flag.String("chrome", browser.DefaultPath(), "Chrome or Edge")
	runs := flag.Int("n", 20, "runs per variant")
	rtt := flag.Int("rtt", 50, "round trip time to emulate, in ms")
	mbps := flag.Float64("mbps", 20, "bandwidth to emulate, in megabit/s; with -rtt 0, no emulation")
	http1 := flag.Bool("http1", false, "serve HTTP/1.1 only, as an old host would")
	commit := flag.String("commit", "", "revision of udone that made the build, for the report")
	jsonPath := flag.String("json", "", "write the report here as JSON")
	flag.Parse()
	if *dist == "" || *tree == "" || *chrome == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(context.Background(), *dist, *tree, *port, *chrome, *runs, *rtt, *mbps, *http1, *commit, *jsonPath); err != nil {
		log.Fatal(err)
	}
}

var preloadLink = regexp.MustCompile(`<link rel="modulepreload"[^>]*>`)

func run(ctx context.Context, dist, tree string, port int, chromePath string, runs, rtt int, mbps float64, http1 bool, commit, jsonPath string) error {
	// The same files twice; only the page differs.
	root, err := os.MkdirTemp("", "udone-pageload-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(root) }() // not actionable: a temporary directory
	for _, variant := range []string{"preload", "plain"} {
		if err := os.CopyFS(filepath.Join(root, variant), os.DirFS(dist)); err != nil {
			return err
		}
	}
	page := filepath.Join(root, "plain", "index.html")
	html, err := os.ReadFile(page)
	if err != nil {
		return err
	}
	stripped := preloadLink.ReplaceAll(html, nil)
	if len(stripped) == len(html) {
		return errors.New("the build has no modulepreload links; build with a udone that writes them")
	}
	if err := os.WriteFile(page, stripped, 0o644); err != nil {
		return err
	}

	srv, err := serve(root, tree, port, http1)
	if err != nil {
		return err
	}
	defer func() { _ = srv.Close() }() // not actionable: the run is over

	chrome, err := browser.Launch(ctx, chromePath)
	if err != nil {
		return err
	}
	defer chrome.Close()

	url := func(variant string) string {
		return fmt.Sprintf("https://127.0.0.1:%d/%s/index.html", port, variant)
	}
	emulation := browser.Network{Latency: rtt, BytesPerSecond: mbps * 1e6 / 8}
	if mbps == 0 {
		emulation.BytesPerSecond = -1 // the protocol's "no limit"
	}
	// One run of each, thrown away: the first start of Chrome is slow.
	for _, variant := range []string{"plain", "preload"} {
		if _, err := chrome.Load(ctx, url(variant), emulation); err != nil {
			return err
		}
	}
	results := map[string][]sample{}
	stuck := map[string]int{}
	for range runs {
		order := []string{"plain", "preload"}
		if mathrand.IntN(2) == 0 {
			order = []string{"preload", "plain"}
		}
		for _, variant := range order {
			s, err := chrome.Load(ctx, url(variant), emulation)
			if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
				// The page never finished within Load's own limit: stuck too.
				stuck[variant]++
				continue
			}
			if err != nil {
				return err
			}
			if time.Duration(s.Ready*float64(time.Millisecond)) > stalled {
				stuck[variant]++ // counted and reported, not averaged in
				continue
			}
			results[variant] = append(results[variant], s)
		}
	}
	r := report{
		Date: time.Now().UTC().Format(time.DateOnly), Commit: commit, Browser: chrome.Version, Protocol: "h2",
		RTT: rtt, Mbps: mbps, Runs: runs, Stalled: stuck, Metrics: compare(results),
	}
	if http1 {
		r.Protocol = "http/1.1"
	}
	fmt.Print(r)
	if jsonPath == "" {
		return nil
	}
	data, err := json.MarshalIndent(r, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(jsonPath, append(data, '\n'), 0o644)
}

// stalled is how long a load may take before it counts as stuck, not slow.
const stalled = 10 * time.Second

// sample is one load.
type sample = browser.Sample

// report is what a run found, and the file -json writes.
type report struct {
	Date     string         `json:"date"`
	Commit   string         `json:"commit,omitempty"`
	Browser  string         `json:"browser"`
	Protocol string         `json:"protocol"`
	RTT      int            `json:"rttMs"`
	Mbps     float64        `json:"mbps"` // 0: unlimited
	Runs     int            `json:"runs"` // per variant, stalled ones included
	Stalled  map[string]int `json:"stalled"`
	Metrics  []metric       `json:"metrics"`
}

// metric compares one measure of the two variants. Change is that of the
// median, in percent, and Low and High bound it at 95%.
type metric struct {
	Name    string  `json:"name"`
	Unit    string  `json:"unit"`
	Plain   stats   `json:"plain"`
	Preload stats   `json:"preload"`
	Change  float64 `json:"change"`
	Low     float64 `json:"low"`
	High    float64 `json:"high"`
}

// stats summarizes the runs of one variant.
type stats struct {
	Median float64 `json:"median"`
	P25    float64 `json:"p25"`
	P75    float64 `json:"p75"`
	CV     float64 `json:"cv"` // percent
	Max    float64 `json:"max"`
}

func compare(results map[string][]sample) []metric {
	column := func(variant string, f func(sample) float64) []float64 {
		var out []float64
		for _, s := range results[variant] {
			out = append(out, f(s))
		}
		return out
	}
	measures := []struct {
		name, unit string
		f          func(sample) float64
	}{
		{"ready", "ms", func(s sample) float64 { return s.Ready }},
		{"lcp", "ms", func(s sample) float64 { return s.LCP }},
		{"requests", "", func(s sample) float64 { return float64(s.Requests) }},
		{"transferred", "kB", func(s sample) float64 { return s.Bytes / 1000 }},
		{"roundTrips", "", func(s sample) float64 { return float64(s.Waves) }},
	}
	var metrics []metric
	for _, m := range measures {
		a, b := column("plain", m.f), column("preload", m.f)
		low, high := bootstrapDifference(a, b)
		base := median(a)
		metrics = append(metrics, metric{
			Name: m.name, Unit: m.unit, Plain: summarize(a), Preload: summarize(b),
			Change: percentOf(median(b)-base, base), Low: percentOf(low, base), High: percentOf(high, base),
		})
	}
	return metrics
}

// String is the table the command prints.
func (r report) String() string {
	var w strings.Builder
	fmt.Fprintf(&w, "%s, %s, rtt %d ms, %.0f Mbit/s, %d runs per variant, stalled %v\n", r.Browser, r.Protocol, r.RTT, r.Mbps, r.Runs, r.Stalled)
	fmt.Fprintf(&w, "\n%-12s %36s %36s  %s\n", "", "plain (median [p25 p75] cv max)", "preload (median [p25 p75] cv max)", "change of the median, 95% interval")
	cell := func(s stats) string {
		return fmt.Sprintf("%.0f [%.0f %.0f] %.1f%% %.0f", s.Median, s.P25, s.P75, s.CV, s.Max)
	}
	for _, m := range r.Metrics {
		fmt.Fprintf(&w, "%-12s %36s %36s  %+.1f%% [%+.1f%%, %+.1f%%]\n", m.Name, cell(m.Plain), cell(m.Preload), m.Change, m.Low, m.High)
	}
	fmt.Fprintln(&w, "\nThe change is real only if its interval excludes 0; a cv above 5% means the machine was not quiet.")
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

func summarize(v []float64) stats {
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
	return stats{
		Median: median(s), P25: quantile(s, 0.25), P75: quantile(s, 0.75),
		CV: percentOf(math.Sqrt(variance/float64(len(s)-1)), mean), Max: s[len(s)-1],
	}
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

// serve serves the variants below /<variant>/ and the packages below /npm/,
// over HTTP/2, never cacheable and without any delay of its own.
func serve(root, tree string, port int, http1 bool) (*http.Server, error) {
	cert, err := certificate()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	files := http.FileServer(http.Dir(root))
	packages := regexp.MustCompile(`^/npm/((?:@[^/]+/)?[^/@]+)@[^/]+/(.*)$`)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if m := packages.FindStringSubmatch(r.URL.Path); m != nil {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			http.ServeFile(w, r, filepath.Join(tree, filepath.FromSlash(path.Join(m[1], m[2]))))
			return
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
		Handler:           mux,
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: protocols},
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		// ServeTLS returns http.ErrServerClosed once srv.Close ends it; there is no other caller to tell.
		_ = srv.ServeTLS(ln, "", "") // not actionable: the server only ends with srv.Close
	}()
	return srv, nil
}

func certificate() (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "udone pageload"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}
