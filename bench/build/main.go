// Command build compares production builds of the same React counter by udone
// and by Vite: how long the build takes, what it writes, and how fast the
// result loads in headless Chrome over an emulated network.
//
// The udone app is examples/react, the Vite app bench/worktree/vite-react,
// installed with npm before anything is timed. udone's output loads its
// packages from a CDN; here they come from the local tree the cache holds,
// served by the same server as the pages, so neither side has a CDN's latency
// the other lacks.
//
//	go build -o udone ./cmd/udone
//	go run ./bench/build -udone ./udone -wasm udone-solid.wasm
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/foalk-inc/udone/bench/internal/browser"
	"github.com/foalk-inc/udone/bench/internal/lab"
)

func main() {
	bin := flag.String("udone", "", "the udone command (go build ./cmd/udone)")
	wasm := flag.String("wasm", "", "udone-solid.wasm")
	chrome := flag.String("chrome", browser.DefaultPath(), "Chrome or Edge")
	port := flag.Int("port", 8443, "port of the server for the page loads")
	builds := flag.Int("builds", 10, "builds per tool")
	loads := flag.Int("n", 20, "page loads per tool and network")
	commit := flag.String("commit", "", "revision of udone, for the report")
	jsonPath := flag.String("json", "", "write the report here as JSON")
	flag.Parse()
	if *bin == "" || *wasm == "" || *chrome == "" {
		flag.Usage()
		os.Exit(2)
	}
	ctx := context.Background()
	root, err := output(ctx, ".", "git", "rev-parse", "--show-toplevel")
	if err != nil {
		log.Fatal(err)
	}
	cfg := config{root: root, bin: *bin, wasm: *wasm, chrome: *chrome, port: *port, builds: *builds, loads: *loads}
	rep, err := run(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	rep.Commit = *commit
	fmt.Print(rep)
	if *jsonPath == "" {
		return
	}
	data, err := json.MarshalIndent(rep, "", "\t")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*jsonPath, append(data, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}

type config struct {
	root, bin, wasm, chrome string
	port, builds, loads     int
}

// build is what one tool's production build costs and writes.
type build struct {
	Tool     string  `json:"tool"`
	Runs     int     `json:"runs"`
	MedianMs float64 `json:"medianMs"`
	CV       float64 `json:"cv"` // percent
	Files    int     `json:"files"`
	Bytes    int64   `json:"bytes"` // of the output; udone's packages are not in it
}

type report struct {
	Date      string       `json:"date"`
	Commit    string       `json:"commit,omitempty"`
	Machine   string       `json:"machine"`
	Builds    []build      `json:"builds"`
	PageLoads []lab.Report `json:"pageLoads"` // a is vite, b is udone
	Versions  []string     `json:"versions"`
}

func run(ctx context.Context, cfg config) (report, error) {
	rep := report{Date: time.Now().UTC().Format(time.DateOnly), Machine: machine()}
	work, err := os.MkdirTemp("", "udone-build-*")
	if err != nil {
		return rep, err
	}
	defer func() { _ = os.RemoveAll(work) }() // not actionable: a temporary directory

	// The apps, copied as git would check them out, and readied: Vite's
	// packages installed, udone's fetched into its cache.
	udoneApp := filepath.Join(work, "udone-app")
	viteApp := filepath.Join(work, "vite-app")
	if err := os.CopyFS(udoneApp, os.DirFS(filepath.Join(cfg.root, "examples", "react"))); err != nil {
		return rep, err
	}
	if err := os.CopyFS(viteApp, os.DirFS(filepath.Join(cfg.root, "bench", "worktree", "vite-react"))); err != nil {
		return rep, err
	}
	cache := filepath.Join(work, "cache")
	if _, err := output(ctx, cfg.root, cfg.bin, "tidy", "-wasm", cfg.wasm, "-cache", cache, udoneApp); err != nil {
		return rep, err
	}
	if _, err := output(ctx, viteApp, "npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund"); err != nil {
		return rep, err
	}
	trees, err := filepath.Glob(filepath.Join(cache, "trees", "*"))
	if err != nil || len(trees) != 1 {
		return rep, fmt.Errorf("want one package tree in %s, have %v (%v)", cache, trees, err)
	}

	site := filepath.Join(work, "site")
	cdn := fmt.Sprintf("https://127.0.0.1:%d/npm/", cfg.port)
	tools := []struct {
		name string
		cmd  func(out string) *exec.Cmd
	}{
		{"vite", func(out string) *exec.Cmd {
			cmd := exec.CommandContext(ctx, "node", filepath.Join("node_modules", "vite", "bin", "vite.js"), "build", "--base", "./", "--outDir", out, "--emptyOutDir", "--logLevel", "warn")
			cmd.Dir = viteApp
			return cmd
		}},
		{"udone", func(out string) *exec.Cmd {
			return exec.CommandContext(ctx, cfg.bin, "build", "-wasm", cfg.wasm, "-cache", cache, "-cdn", cdn, "-out", out, udoneApp)
		}},
	}
	for _, t := range tools {
		out := filepath.Join(site, t.name)
		var times []float64
		// One build first, not counted: it warms the disk cache and, for Vite, Node's.
		for i := range cfg.builds + 1 {
			cmd := t.cmd(out)
			begin := time.Now()
			if b, err := cmd.CombinedOutput(); err != nil {
				return rep, fmt.Errorf("%s build: %w\n%s", t.name, err, b)
			}
			if i > 0 {
				times = append(times, float64(time.Since(begin))/float64(time.Millisecond))
			}
		}
		files, bytes, err := size(out)
		if err != nil {
			return rep, err
		}
		rep.Builds = append(rep.Builds, build{Tool: t.name, Runs: len(times), MedianMs: median(times), CV: cv(times), Files: files, Bytes: bytes})
	}

	b, err := browser.Launch(ctx, cfg.chrome)
	if err != nil {
		return rep, err
	}
	defer b.Close()
	url := func(name string) lab.Variant {
		return lab.Variant{Name: name, URL: fmt.Sprintf("https://127.0.0.1:%d/%s/index.html", cfg.port, name)}
	}
	// The connections the outputs load over.
	networks := []lab.Network{
		{RTT: 50, Mbps: 20},
		{RTT: 100, Mbps: 20},
		{RTT: 100, Mbps: 20, HTTP1: true},
		{RTT: 0, Mbps: 0},
	}
	for _, n := range networks {
		// The protocol is the server's, so each network has its own.
		srv, err := lab.Serve(site, trees[0], cfg.port, n.HTTP1)
		if err != nil {
			return rep, err
		}
		r, err := lab.Compare(ctx, b, url("vite"), url("udone"), cfg.loads, n)
		_ = srv.Close() // not actionable: the next network starts its own server
		if err != nil {
			return rep, err
		}
		rep.PageLoads = append(rep.PageLoads, r)
	}
	rep.Versions = versions(ctx, viteApp)
	return rep, nil
}

// size is the files below dir and their bytes.
func size(dir string) (files int, bytes int64, err error) {
	err = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files++
		bytes += info.Size()
		return nil
	})
	return files, bytes, err
}

func median(v []float64) float64 {
	s := slices.Clone(v)
	slices.Sort(s)
	return s[len(s)/2]
}

// cv is the standard deviation of v over its mean, in percent.
func cv(v []float64) float64 {
	if len(v) < 2 {
		return 0
	}
	mean := 0.0
	for _, x := range v {
		mean += x
	}
	mean /= float64(len(v))
	variance := 0.0
	for _, x := range v {
		variance += (x - mean) * (x - mean)
	}
	return 100 * math.Sqrt(variance/float64(len(v)-1)) / mean
}

// String is the table the command prints.
func (r report) String() string {
	var w strings.Builder
	fmt.Fprintf(&w, "\n%s, %s\n\n%-6s %5s %10s %6s %6s %9s\n", r.Machine, r.Date, "build", "runs", "median", "cv", "files", "kB")
	for _, b := range r.Builds {
		fmt.Fprintf(&w, "%-6s %5d %8.0fms %5.1f%% %6d %9.1f\n", b.Tool, b.Runs, b.MedianMs, b.CV, b.Files, float64(b.Bytes)/1000)
	}
	for _, p := range r.PageLoads {
		fmt.Fprintf(&w, "\n%s", p)
	}
	fmt.Fprintf(&w, "\n%s\n", strings.Join(r.Versions, "\n"))
	return w.String()
}

func output(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

func versions(ctx context.Context, viteApp string) []string {
	var out []string
	for _, c := range []struct {
		name string
		args []string
	}{
		{"node", []string{"--version"}},
		{"vite", []string{filepath.Join("node_modules", "vite", "bin", "vite.js"), "--version"}},
	} {
		v, err := output(ctx, viteApp, "node", c.args...)
		if err != nil {
			v = "unknown" // a label in the report; the benchmark itself has run
		}
		out = append(out, c.name+" "+v)
	}
	return out
}

func machine() string {
	return fmt.Sprintf("%s/%s, %d cpus", runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
}
