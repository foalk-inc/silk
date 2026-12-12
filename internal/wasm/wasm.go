// Package wasm runs udone-solid.wasm, the Rust helper that resolves npm
// packages and compiles Solid TSX, inside wazero.
package wasm

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// Helper is the compiled module. Resolve starts a short-lived instance per
// call; Compile talks to one long-lived instance, one file at a time.
type Helper struct {
	runtime wazero.Runtime
	cache   wazero.CompilationCache
	module  wazero.CompiledModule
	ctx     context.Context

	mu     sync.Mutex // guards the long-lived compile instance
	closed bool
	stdin  io.WriteCloser
	stdout *bufio.Reader
	done   chan struct{} // closed when the compile instance has exited
}

// New compiles the module binary, caching the machine code in cacheDir when
// it is not empty. The compile instance is started lazily on first Compile.
// Close releases it.
func New(ctx context.Context, binary []byte, cacheDir string, log *slog.Logger) (*Helper, error) {
	config := wazero.NewRuntimeConfig()
	var cache wazero.CompilationCache
	if cacheDir != "" {
		var err error
		cache, err = wazero.NewCompilationCacheWithDir(cacheDir)
		if err != nil {
			return nil, fmt.Errorf("wasm cache: %w", err)
		}
		config = config.WithCompilationCache(cache)
	}
	runtime := wazero.NewRuntimeWithConfig(ctx, config)
	start := time.Now()
	module, err := compile(ctx, runtime, binary)
	if err != nil {
		var cerr error
		if cache != nil {
			cerr = cache.Close(ctx)
		}
		return nil, errors.Join(fmt.Errorf("compile wasm: %w", err), runtime.Close(ctx), cerr)
	}
	log.Debug("wasm loaded", "took", time.Since(start).Round(time.Millisecond))
	return &Helper{runtime: runtime, cache: cache, module: module, ctx: ctx}, nil
}

func (h *Helper) startServe() {
	if h.stdin != nil {
		return
	}
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	done := make(chan struct{})
	h.stdin, h.stdout, h.done = stdinW, bufio.NewReader(stdoutR), done
	go func() {
		defer close(done)
		// The instance runs until its stdin closes, or the runtime does.
		_, err := h.runtime.InstantiateModule(h.ctx, h.module, wazero.NewModuleConfig().WithName("").
			WithArgs("udone-solid", "serve").WithStdin(stdinR).WithStdout(stdoutW).WithStderr(os.Stderr))
		exited := errors.New("compiler exited")
		if err != nil {
			exited = fmt.Errorf("compiler exited: %w", err)
		}
		stdoutW.CloseWithError(exited)
		stdinR.CloseWithError(exited)
	}()
}

func compile(ctx context.Context, runtime wazero.Runtime, binary []byte) (wazero.CompiledModule, error) {
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, runtime); err != nil {
		return nil, err
	}
	return runtime.CompileModule(ctx, binary)
}

// Close stops the compile instance and releases the runtime. The instance
// ends at the end of its input; it is only stopped by force when ctx is done
// first, since closing the runtime under a running instance races with it.
func (h *Helper) Close(ctx context.Context) error {
	h.mu.Lock()
	h.closed = true
	stdin, done := h.stdin, h.done
	h.mu.Unlock()
	var err error
	if stdin != nil {
		err = stdin.Close()
		select {
		case <-done:
		case <-ctx.Done():
		}
	}
	err = errors.Join(err, h.runtime.Close(context.WithoutCancel(ctx)))
	if done != nil {
		<-done
	}
	if h.cache != nil {
		err = errors.Join(err, h.cache.Close(context.WithoutCancel(ctx)))
	}
	return err
}

// Resolve runs the resolver on one JSON request and returns its JSON answer.
func (h *Helper) Resolve(ctx context.Context, request []byte) ([]byte, error) {
	var out, errOut bytes.Buffer
	mod, err := h.runtime.InstantiateModule(ctx, h.module, wazero.NewModuleConfig().WithName("").
		WithArgs("udone-solid", "resolve").WithStdin(bytes.NewReader(request)).
		WithStdout(&out).WithStderr(&errOut))
	if mod != nil {
		err = errors.Join(err, mod.Close(ctx))
	}
	if err != nil {
		return nil, fmt.Errorf("resolve: %w: %s", err, errOut.String())
	}
	return out.Bytes(), nil
}

// Compile turns Solid TSX into browser JavaScript for development: with dev
// checks and the code that hot module replacement needs.
func (h *Helper) Compile(ctx context.Context, name string, source []byte) (string, error) {
	return h.compileSource(ctx, name, source, false)
}

// Production compiles for production: no dev checks and no hot module code,
// and the output is minified.
type Production struct{ helper *Helper }

// Production returns the helper as a compiler for production.
func (h *Helper) Production() Production { return Production{h} }

// Compile turns Solid TSX into minified browser JavaScript.
func (p Production) Compile(ctx context.Context, name string, source []byte) (string, error) {
	return p.helper.compileSource(ctx, name, source, true)
}

// compileSource sends one file to the compiler. A file already sent is not
// abandoned on cancellation, since its answer must still be read before the
// next file.
func (h *Helper) compileSource(ctx context.Context, name string, source []byte, production bool) (string, error) {
	if strings.ContainsAny(name, "\t\n\r") {
		return "", fmt.Errorf("invalid source name %q", name)
	}
	if !utf8.Valid(source) {
		return "", fmt.Errorf("%s: invalid UTF-8", name)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return "", errors.New("compiler closed")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	h.startServe()
	mode := ""
	if production {
		mode = "\tproduction"
	}
	if _, err := fmt.Fprintf(h.stdin, "%s\t%d%s\n%s", name, len(source), mode, source); err != nil {
		return "", err
	}
	header, err := h.stdout.ReadString('\n')
	if err != nil {
		return "", err
	}
	status, size, _ := strings.Cut(strings.TrimSuffix(header, "\n"), "\t")
	n, err := strconv.Atoi(size)
	if err != nil {
		return "", err
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(h.stdout, body); err != nil {
		return "", err
	}
	if status != "ok" {
		return "", errors.New(string(body))
	}
	result := api.Transform(string(body), api.TransformOptions{
		Loader: api.LoaderTS, Format: api.FormatDefault, Sourcefile: name,
		MinifyWhitespace: production, MinifyIdentifiers: production, MinifySyntax: production,
	})
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	return string(result.Code), nil
}
