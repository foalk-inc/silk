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
//	udone -app site -cache C -cdn https://127.0.0.1:8443/npm/ -out /tmp/dist build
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
	"io"
	"log"
	"math"
	"math/big"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func main() {
	dist := flag.String("dist", "", "output of build, made with -cdn https://127.0.0.1:<port>/npm/")
	tree := flag.String("tree", "", "the unpacked packages, <cache>/trees/<lock id>")
	port := flag.Int("port", 8443, "port of the server")
	chrome := flag.String("chrome", defaultChrome(), "Chrome or Edge")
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

func defaultChrome() string {
	for _, name := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		"/usr/bin/google-chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if _, err := os.Stat(name); err == nil {
			return name
		}
	}
	return ""
}

var preloadLink = regexp.MustCompile(`<link rel="modulepreload"[^>]*>`)

func run(ctx context.Context, dist, tree string, port int, chrome string, runs, rtt int, mbps float64, http1 bool, commit, jsonPath string) error {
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

	browser, err := launch(ctx, chrome)
	if err != nil {
		return err
	}
	defer browser.close()

	fmt.Printf("rtt %d ms, %.0f Mbit/s, %d runs per variant, %s\n", rtt, mbps, runs, browser.version)
	url := func(variant string) string {
		return fmt.Sprintf("https://127.0.0.1:%d/%s/index.html", port, variant)
	}
	emulation := network{latency: rtt, bytesPerSecond: mbps * 1e6 / 8}
	if mbps == 0 {
		emulation.bytesPerSecond = -1 // the protocol's "no limit"
	}
	// One run of each, thrown away: the first start of Chrome is slow.
	for _, variant := range []string{"plain", "preload"} {
		if _, err := browser.measure(ctx, url(variant), emulation); err != nil {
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
			s, err := browser.measure(ctx, url(variant), emulation)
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
		Date: time.Now().UTC().Format(time.DateOnly), Commit: commit, Browser: browser.version, Protocol: "h2",
		RTT: rtt, Mbps: mbps, Runs: runs, Stalled: stuck, Metrics: compare(results),
	}
	if http1 {
		r.Protocol = "http/1.1"
	}
	fmt.Print(r)
	if jsonPath == "" {
		return nil
	}
	data, err := json.MarshalIndent(r, "", "	")
	if err != nil {
		return err
	}
	return os.WriteFile(jsonPath, append(data, '\n'), 0o644)
}

// sample is one load.
type sample struct {
	Ready    float64  `json:"ready"` // ms from navigation to the first content in #root
	LCP      float64  `json:"lcp"`   // ms to the largest contentful paint
	Requests int      `json:"requests"`
	Bytes    float64  `json:"bytes"` // transferred
	Waves    int      `json:"waves"` // round trips in a row, by when requests start
	Slow     []string `json:"slow"`  // requests that took over 1.5 s
}

// stalled is how long a load may take before it counts as stuck, not slow.
const stalled = 10 * time.Second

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
			Change: 100 * (median(b) - base) / base, Low: 100 * low / base, High: 100 * high / base,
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
		CV: 100 * math.Sqrt(variance/float64(len(s)-1)) / mean, Max: s[len(s)-1],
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

// browser is a headless Chrome, driven over the DevTools protocol.
type browser struct {
	cmd     *exec.Cmd
	conn    *websocket.Conn
	version string
	dir     string

	next    atomic.Int64
	mu      sync.Mutex
	waiting map[int64]chan json.RawMessage
}

func launch(ctx context.Context, chrome string) (*browser, error) {
	dir, err := os.MkdirTemp("", "udone-chrome-*")
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(chrome, "--headless=new", "--remote-debugging-port=0", "--user-data-dir="+dir,
		"--ignore-certificate-errors", // the throwaway certificate; this profile is used for nothing else
		"--no-first-run", "--no-default-browser-check", "--disable-extensions", "--disable-background-networking",
		"--disable-component-update", "--disable-sync", "--mute-audio", "--window-size=1280,800", "about:blank")
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	endpoint := make(chan string, 1)
	go func() {
		buf := make([]byte, 0, 4096)
		chunk := make([]byte, 1024)
		for {
			n, err := stderr.Read(chunk)
			buf = append(buf, chunk[:n]...)
			if i := strings.Index(string(buf), "ws://"); i >= 0 {
				if j := strings.IndexAny(string(buf[i:]), "\r\n"); j > 0 {
					endpoint <- string(buf[i : i+j])
					break
				}
			}
			if err != nil {
				break
			}
		}
		go func() { _, _ = io.Copy(io.Discard, stderr) }() // not actionable: keeps Chrome from blocking on a full pipe
	}()
	b := &browser{cmd: cmd, dir: dir, waiting: map[int64]chan json.RawMessage{}}
	var url string
	select {
	case url = <-endpoint:
	case <-time.After(30 * time.Second):
		b.close()
		return nil, errors.New("the browser did not start")
	}
	b.conn, _, err = websocket.Dial(ctx, url, nil)
	if err != nil {
		b.close()
		return nil, err
	}
	b.conn.SetReadLimit(64 << 20)
	go b.read()
	var v struct {
		Product string `json:"product"`
	}
	if err := b.call(ctx, "", "Browser.getVersion", nil, &v); err != nil {
		b.close()
		return nil, err
	}
	b.version = v.Product
	return b, nil
}

func (b *browser) close() {
	if b.conn != nil {
		_ = b.conn.CloseNow() // not actionable: closing
	}
	if b.cmd.Process != nil {
		_ = b.cmd.Process.Kill() // not actionable: it may have exited already
		_ = b.cmd.Wait()         // not actionable: reports the kill
	}
	_ = os.RemoveAll(b.dir) // not actionable: a temporary directory
}

// read hands each answer to the call that waits for it; events are ignored.
func (b *browser) read() {
	for {
		var m struct {
			ID     int64           `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := wsjson.Read(context.Background(), b.conn, &m); err != nil {
			return
		}
		if m.ID == 0 {
			continue
		}
		b.mu.Lock()
		ch := b.waiting[m.ID]
		delete(b.waiting, m.ID)
		b.mu.Unlock()
		if ch == nil {
			continue
		}
		if m.Error != nil {
			ch <- json.RawMessage(`{"error":` + fmt.Sprintf("%q", m.Error.Message) + `}`)
			continue
		}
		ch <- m.Result
	}
}

func (b *browser) call(ctx context.Context, session, method string, params, result any) error {
	id := b.next.Add(1)
	ch := make(chan json.RawMessage, 1)
	b.mu.Lock()
	b.waiting[id] = ch
	b.mu.Unlock()
	msg := map[string]any{"id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	if session != "" {
		msg["sessionId"] = session
	}
	if err := wsjson.Write(ctx, b.conn, msg); err != nil {
		return err
	}
	select {
	case raw := <-ch:
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error != "" {
			return fmt.Errorf("%s: %s", method, e.Error)
		}
		if result != nil {
			return json.Unmarshal(raw, result)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type network struct {
	latency        int
	bytesPerSecond float64
}

// Records, from the start of the page, when #root first has content.
const readyScript = `
window.__ready = null;
new MutationObserver((_, o) => {
  const r = document.querySelector('#root');
  if (r && r.childElementCount > 0) { window.__ready = performance.now(); o.disconnect(); }
}).observe(document, {childList: true, subtree: true});
window.__lcp = 0;
new PerformanceObserver(l => { for (const e of l.getEntries()) window.__lcp = e.startTime; })
  .observe({type: 'largest-contentful-paint', buffered: true});
`

const collectScript = `(() => {
  const res = performance.getEntriesByType('resource');
  const starts = res.map(e => e.startTime).sort((a, b) => a - b);
  let waves = 0, last = -1e9;
  for (const s of starts) { if (s - last > 0.6 * ` + "%d" + `) waves++; last = s; }
  const nav = performance.getEntriesByType('navigation')[0];
  return JSON.stringify({
    ready: window.__ready, lcp: window.__lcp, waves,
    requests: res.length + 1,
    bytes: res.reduce((n, e) => n + e.transferSize, nav.transferSize),
    slow: res.filter(e => e.responseEnd - e.startTime > 1500)
      .map(e => e.name.split('/').slice(-2).join('/') + ' start ' + Math.round(e.startTime) + ' end ' + Math.round(e.responseEnd)
        + ' (wait ' + Math.round(e.requestStart - e.startTime) + ', response ' + Math.round(e.responseStart - e.requestStart) + ')'),
  });
})()`

// measure loads url in a new context with an empty cache.
func (b *browser) measure(ctx context.Context, url string, n network) (sample, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var created struct {
		ID string `json:"browserContextId"`
	}
	if err := b.call(ctx, "", "Target.createBrowserContext", nil, &created); err != nil {
		return sample{}, err
	}
	defer func() {
		// not actionable: the context only holds this load, and the browser ends with the run
		_ = b.call(context.WithoutCancel(ctx), "", "Target.disposeBrowserContext", map[string]any{"browserContextId": created.ID}, nil)
	}()
	var target struct {
		ID string `json:"targetId"`
	}
	if err := b.call(ctx, "", "Target.createTarget", map[string]any{"url": "about:blank", "browserContextId": created.ID}, &target); err != nil {
		return sample{}, err
	}
	var attached struct {
		Session string `json:"sessionId"`
	}
	if err := b.call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": target.ID, "flatten": true}, &attached); err != nil {
		return sample{}, err
	}
	s := attached.Session
	for _, step := range []struct {
		method string
		params any
	}{
		{"Page.enable", nil},
		{"Network.enable", nil},
		{"Network.setCacheDisabled", map[string]any{"cacheDisabled": true}},
		{"Network.emulateNetworkConditions", map[string]any{
			"offline": false, "latency": n.latency, "downloadThroughput": n.bytesPerSecond, "uploadThroughput": n.bytesPerSecond,
		}},
		{"Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": readyScript}},
		{"Page.navigate", map[string]any{"url": url}},
	} {
		if err := b.call(ctx, s, step.method, step.params, nil); err != nil {
			return sample{}, err
		}
	}
	eval := func(expr string) (string, error) {
		var out struct {
			Result struct {
				Value string `json:"value"`
			} `json:"result"`
			Exception *struct{} `json:"exceptionDetails"`
		}
		err := b.call(ctx, s, "Runtime.evaluate", map[string]any{"expression": expr, "returnByValue": true}, &out)
		return out.Result.Value, err
	}
	for {
		select {
		case <-ctx.Done():
			return sample{}, fmt.Errorf("%s never showed content: %w", url, ctx.Err())
		case <-time.After(25 * time.Millisecond):
		}
		if ready, err := eval(`String(window.__ready)`); err == nil && ready != "null" && ready != "undefined" && ready != "" {
			break
		}
	}
	// The largest paint may still come; the last requests too.
	time.Sleep(500 * time.Millisecond)
	raw, err := eval(fmt.Sprintf(collectScript, n.latency))
	if err != nil {
		return sample{}, err
	}
	var out sample
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return sample{}, fmt.Errorf("%s: %w", raw, err)
	}
	if out.Ready == 0 {
		return sample{}, errors.New("no content in #root")
	}
	return out, nil
}
