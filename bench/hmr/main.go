// Command hmr measures how long an edit takes to show in the browser with
// udone's dev server and with Vite's, on the same React counter.
//
// Both servers run at once, each with its page open in headless Chrome. Each
// run edits the component (a new word in its heading) and then the
// stylesheet (a new color), alternating the tools, and times from the write
// until the page shows the change. Before each edit the counter has been
// clicked once; whether it still shows 1 afterwards tells if the edit kept
// the page's state or reloaded it.
//
//	go build -o udone ./cmd/udone
//	go run ./bench/hmr -udone ./udone -wasm udone-solid.wasm
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/foalk-inc/udone/bench/internal/browser"
	"github.com/foalk-inc/udone/bench/internal/lab"
)

func main() {
	bin := flag.String("udone", "", "the udone command (go build ./cmd/udone)")
	wasm := flag.String("wasm", "", "udone-solid.wasm")
	chrome := flag.String("chrome", browser.DefaultPath(), "Chrome or Edge")
	runs := flag.Int("n", 20, "edits of each kind per tool")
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
	rep, err := run(ctx, root, *bin, *wasm, *chrome, *runs)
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

// result is one kind of edit with one tool.
type result struct {
	Tool string    `json:"tool"`
	Edit string    `json:"edit"` // component or css
	Runs int       `json:"runs"`
	Ms   lab.Stats `json:"ms"`
	Kept int       `json:"kept"` // runs after which the counter still showed 1
}

type report struct {
	Date     string   `json:"date"`
	Commit   string   `json:"commit,omitempty"`
	Browser  string   `json:"browser"`
	Machine  string   `json:"machine"`
	Results  []result `json:"results"`
	Versions []string `json:"versions"`
}

// tool is a dev server with its app and its page.
type tool struct {
	name string
	dir  string // the app
	url  string
	cmd  *exec.Cmd
	page *browser.Page
}

var heading = regexp.MustCompile(`<h1>\{props\.title\}[^<]*</h1>`)

func run(ctx context.Context, root, bin, wasm, chrome string, runs int) (report, error) {
	rep := report{Date: time.Now().UTC().Format(time.DateOnly), Machine: machine()}
	work, err := os.MkdirTemp("", "udone-hmr-*")
	if err != nil {
		return rep, err
	}
	defer func() { _ = os.RemoveAll(work) }() // not actionable: a temporary directory

	udone := &tool{name: "udone", dir: filepath.Join(work, "udone-app")}
	vite := &tool{name: "vite", dir: filepath.Join(work, "vite-app")}
	if err := os.CopyFS(udone.dir, os.DirFS(filepath.Join(root, "examples", "react"))); err != nil {
		return rep, err
	}
	if err := os.CopyFS(vite.dir, os.DirFS(filepath.Join(root, "bench", "worktree", "vite-react"))); err != nil {
		return rep, err
	}
	cache := filepath.Join(work, "cache")
	if _, err := output(ctx, root, bin, "tidy", "-wasm", wasm, "-cache", cache, udone.dir); err != nil {
		return rep, err
	}
	if _, err := output(ctx, vite.dir, "npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund"); err != nil {
		return rep, err
	}

	ports, err := freePorts(2)
	if err != nil {
		return rep, err
	}
	udoneAddr := fmt.Sprintf("127.0.0.1:%d", ports[0])
	udone.url = "http://" + udoneAddr + "/"
	udone.cmd = exec.CommandContext(ctx, bin, "dev", "-wasm", wasm, "-cache", cache, "-addr", udoneAddr, udone.dir)
	vite.url = fmt.Sprintf("http://127.0.0.1:%d/", ports[1])
	vite.cmd = exec.CommandContext(ctx, "node", filepath.Join("node_modules", "vite", "bin", "vite.js"),
		"--host", "127.0.0.1", "--port", strconv.Itoa(ports[1]), "--strictPort")
	vite.cmd.Dir = vite.dir
	tools := []*tool{udone, vite}
	for _, t := range tools {
		if err := t.cmd.Start(); err != nil {
			return rep, err
		}
		defer func() { _ = t.cmd.Process.Kill(); _ = t.cmd.Wait() }() // not actionable: the run is over
		if err := up(ctx, t.url); err != nil {
			return rep, fmt.Errorf("%s: %w", t.name, err)
		}
	}

	b, err := browser.Launch(ctx, chrome)
	if err != nil {
		return rep, err
	}
	defer b.Close()
	rep.Browser = b.Version
	for _, t := range tools {
		if t.page, err = b.Open(ctx, t.url); err != nil {
			return rep, fmt.Errorf("%s: %w", t.name, err)
		}
		defer t.page.Close()
	}

	times := map[string][]float64{}
	kept := map[string]int{}
	// One edit of each kind first, not counted: the first compile is slow.
	for i := -1; i < runs; i++ {
		order := tools
		if i%2 != 0 {
			order = []*tool{vite, udone}
		}
		for _, t := range order {
			for _, edit := range []string{"component", "css"} {
				ms, still, err := t.edit(ctx, edit, i)
				if err != nil {
					return rep, fmt.Errorf("%s %s edit %d: %w", t.name, edit, i, err)
				}
				if i < 0 {
					continue
				}
				key := t.name + " " + edit
				times[key] = append(times[key], ms)
				if still {
					kept[key]++
				}
			}
		}
	}
	for _, t := range tools {
		for _, edit := range []string{"component", "css"} {
			key := t.name + " " + edit
			rep.Results = append(rep.Results, result{Tool: t.name, Edit: edit, Runs: len(times[key]), Ms: lab.Summarize(times[key]), Kept: kept[key]})
		}
	}
	rep.Versions = versions(ctx, vite.dir)
	return rep, nil
}

// edit makes edit number i of the kind given and waits until the page shows
// it. It returns the milliseconds that took, and whether the counter kept
// its count.
func (t *tool) edit(ctx context.Context, kind string, i int) (ms float64, kept bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// The count to keep: 1, after one click on a page that may have reloaded.
	if err := t.page.Wait(ctx, `document.querySelector('button')`); err != nil {
		return 0, false, err
	}
	if v, err := t.page.Eval(ctx, `document.querySelector('button').textContent`); err != nil {
		return 0, false, err
	} else if !strings.Contains(v, "count: 1") {
		if _, err := t.page.Eval(ctx, `document.querySelector('button').click()`); err != nil {
			return 0, false, err
		}
		if err := t.page.Wait(ctx, `document.querySelector('button').textContent.includes('count: 1')`); err != nil {
			return 0, false, err
		}
	}
	// A new mark each time, never one the page already shows.
	mark := fmt.Sprintf("mark%d", i+1000)
	var file, cond string
	var change func([]byte) []byte
	switch kind {
	case "component":
		file = filepath.Join(t.dir, "src", "Counter.tsx")
		cond = fmt.Sprintf(`document.querySelector('h1')?.textContent.includes(%q)`, mark)
		change = func(b []byte) []byte { return heading.ReplaceAll(b, []byte("<h1>{props.title} "+mark+"</h1>")) }
	case "css":
		file = filepath.Join(t.dir, "src", "style.css")
		color := fmt.Sprintf("rgb(%d, 59, 143)", (i+1000)%256)
		cond = fmt.Sprintf(`document.querySelector('.counter') && getComputedStyle(document.querySelector('.counter')).color === %q`, color)
		change = func([]byte) []byte { return []byte(".counter { font-family: system-ui; color: " + color + "; }\n") }
	default:
		return 0, false, errors.New("no edit " + kind)
	}
	src, err := os.ReadFile(file)
	if err != nil {
		return 0, false, err
	}
	next := change(src)
	if string(next) == string(src) {
		return 0, false, fmt.Errorf("the edit changes nothing in %s", file)
	}
	begin := time.Now()
	if err := os.WriteFile(file, next, 0o644); err != nil {
		return 0, false, err
	}
	if err := t.page.Wait(ctx, cond); err != nil {
		return 0, false, fmt.Errorf("the page never showed it: %w", err)
	}
	ms = float64(time.Since(begin)) / float64(time.Millisecond)
	v, err := t.page.Eval(ctx, `document.querySelector('button')?.textContent ?? ''`)
	if err != nil {
		return 0, false, err
	}
	// Let both servers settle, and the next write get a later mtime.
	time.Sleep(300 * time.Millisecond)
	return ms, strings.Contains(v, "count: 1"), nil
}

// up waits for url to answer.
func up(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close() // not actionable: only the answer counts
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s never answered: %w", url, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func freePorts(n int) ([]int, error) {
	var ports []int
	for range n {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		ports = append(ports, ln.Addr().(*net.TCPAddr).Port)
		defer func() { _ = ln.Close() }() // not actionable: frees the port for the server
	}
	return ports, nil
}

// String is the table the command prints.
func (r report) String() string {
	var w strings.Builder
	fmt.Fprintf(&w, "\n%s, %s, %s\n\n%-6s %-10s %5s %24s %8s\n", r.Machine, r.Browser, r.Date, "tool", "edit", "runs", "ms: median [p25 p75] max", "kept")
	for _, x := range r.Results {
		fmt.Fprintf(&w, "%-6s %-10s %5d %10.0f [%.0f %.0f] %.0f %5d/%d\n", x.Tool, x.Edit, x.Runs, x.Ms.Median, x.Ms.P25, x.Ms.P75, x.Ms.Max, x.Kept, x.Runs)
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
