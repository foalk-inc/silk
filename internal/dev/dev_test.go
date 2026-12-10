package dev

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testServe runs Serve on a free port for an app that imports "greet", with
// no cache. It returns the base URL, a way to stop it, and Serve's result.
func testServe(tb testing.TB, ctx context.Context) (string, context.CancelFunc, <-chan error) {
	tb.Helper()
	greet, _ := npmtest.Package(tb, "greet", "1.0.0", map[string]string{
		"package.json": `{"name":"greet","version":"1.0.0","type":"module","main":"index.js"}`,
		"index.js":     `export const hello = () => "hi";`,
	})
	app := apptest.App(tb, map[string]string{
		"index.html":   `<html><!-- importmap --><script type="module" src="/src/main.tsx"></script></html>`,
		"src/main.tsx": importsGreet,
		"src/a.css":    `p { color: red }`,
		"src/util.ts":  `export const double = (n: number): number => n * 2;`,
		"src/plain.js": `export const plain = 1;`,
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(tb, err)
	ctx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, ln, Options{
			Compiler: wasmtest.Helper(tb), Production: wasmtest.Helper(tb).Production(), Fetcher: npmtest.Client(tb, ""), AppDir: app, LockID: "lock-1",
			Packages: []npm.Package{greet}, Declared: npm.Manifest{Dependencies: map[string]string{"greet": "^1.0.0"}},
			CDN: "https://cdn.test/npm/", Log: slog.New(slog.DiscardHandler),
		})
	}()
	return "http://" + ln.Addr().String(), stop, done
}

func testGet(tb testing.TB, ctx context.Context, url string) (int, string, string) {
	tb.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	require.NoError(tb, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(tb, err)
	defer func() { assert.NoError(tb, res.Body.Close()) }()
	body, err := io.ReadAll(res.Body)
	require.NoError(tb, err)
	return res.StatusCode, res.Header.Get("Content-Type"), string(body)
}

func TestLocalHost(t *testing.T) {
	tests := map[string]struct {
		host string
		want bool
	}{
		"localhost with a port":    {host: "localhost:5199", want: true},
		"localhost upper case":     {host: "LOCALHOST", want: true},
		"name under .localhost":    {host: "app.localhost:5199", want: true},
		"IPv4 loopback":            {host: "127.0.0.1:5199", want: true},
		"IPv4 on the LAN":          {host: "192.168.1.20:5199", want: true},
		"IPv6 loopback":            {host: "[::1]:5199", want: true},
		"DNS name":                 {host: "attacker.example:5199", want: false},
		"name ending in localhost": {host: "evillocalhost:5199", want: false},
		"empty":                    {host: "", want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, localHost(tt.host))
		})
	}
}

func TestServe_RefusesOtherHosts(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	base, stop, _ := testServe(t, ctx)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/src/main.tsx", nil)
	require.NoError(t, err)
	req.Host = "attacker.example" // as after DNS rebinding

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { assert.NoError(t, res.Body.Close()) }()
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	assert.Equal(t, http.StatusForbidden, res.StatusCode)
	assert.NotContains(t, string(body), "greet")
}

func TestServe(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	base, stop, done := testServe(t, ctx)
	defer stop()

	tests := map[string]struct {
		path       string
		wantStatus int
		wantType   string
		wantBody   string
	}{
		"page has the import map and the client": {
			path: "/", wantStatus: http.StatusOK, wantType: "text/html",
			wantBody: `"greet":"https://cdn.test/npm/greet@1.0.0/index.js"`,
		},
		"module is compiled with its hot context": {
			path: "/src/main.tsx", wantStatus: http.StatusOK, wantType: "text/javascript", wantBody: `from "greet"`,
		},
		"ts module": {
			path: "/src/util.ts", wantStatus: http.StatusOK, wantType: "text/javascript", wantBody: `double = (n) => n * 2`,
		},
		"import without its extension": {path: "/src/util", wantStatus: http.StatusNotFound, wantType: "text/plain", wantBody: "extension included"},
		"plain js as it is": {
			path: "/src/plain.js", wantStatus: http.StatusOK, wantType: "text/javascript", wantBody: `export const plain = 1;`,
		},
		"style sheet as it is": {
			path: "/src/a.css", wantStatus: http.StatusOK, wantType: "text/css", wantBody: `color: red`,
		},
		"missing module": {path: "/src/nope.tsx", wantStatus: http.StatusNotFound},
		"client":         {path: "/@udone/client", wantStatus: http.StatusOK, wantType: "text/javascript"},
		"outside src":    {path: "/package.json", wantStatus: http.StatusNotFound},
		"route of the app is the page": {
			path: "/docs/commands", wantStatus: http.StatusOK, wantType: "text/html", wantBody: `"greet":`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, contentType, body := testGet(t, ctx, base+tt.path)

			assert.Equal(t, tt.wantStatus, status)
			assert.True(t, strings.HasPrefix(contentType, tt.wantType), contentType)
			assert.Contains(t, body, tt.wantBody)
		})
	}

	stop()
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-ctx.Done():
		t.Fatal("Serve did not return")
	}
}

func TestServer_Page_Refresh(t *testing.T) {
	tests := map[string]struct {
		refresh bool
		want    bool
	}{
		"with the react-refresh plugin": {refresh: true, want: true},
		"without it":                    {refresh: false, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := &server{
				app:     fstest.MapFS{"index.html": {Data: []byte(`<head><!-- importmap --></head>`)}},
				imports: &mapping{}, refresh: tt.refresh,
			}
			w := httptest.NewRecorder()

			s.page("/@udone/npm/")(w, httptest.NewRequest(http.MethodGet, "/", nil))

			body := w.Body.String()
			hook := strings.Index(body, "__REACT_DEVTOOLS_GLOBAL_HOOK__")
			if !tt.want {
				assert.Equal(t, -1, hook)
				return
			}
			// The hook must be in place before any module runs.
			assert.Less(t, hook, strings.Index(body, `<script type="module"`))
			assert.NotEqual(t, -1, hook)
		})
	}
}

func TestServe_StopsWithOpenHMRConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	base, stop, done := testServe(t, ctx)
	defer stop()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(base, "http")+"/@udone/ws", nil)
	require.NoError(t, err)
	defer func() { _ = conn.CloseNow() }() // not actionable: the server has closed it

	stop()

	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-ctx.Done():
		t.Fatal("Serve waited for the HMR connection")
	}
}

// Requests made while the types are being written come to one more write, and
// a failure is reported once until it changes.
func TestServer_WriteTypes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var logged strings.Builder
		s := &server{types: make(chan struct{}, 1), log: slog.New(slog.NewTextHandler(&logged, nil))}
		calls := 0
		release := make(chan struct{})
		write := func(ctx context.Context) error {
			calls++
			if calls == 1 {
				<-release
			}
			return errors.New("boom")
		}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			s.writeTypes(ctx, write)
			close(done)
		}()

		s.askTypes()
		synctest.Wait() // the first write is under way
		s.askTypes()
		s.askTypes()
		close(release)
		synctest.Wait()

		assert.Equal(t, 2, calls, "two requests during a write make one more")
		assert.Equal(t, 1, strings.Count(logged.String(), "boom"), "the same failure is reported once")
		cancel()
		<-done
	})
}
