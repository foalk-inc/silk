package jsvm

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newVM(t *testing.T, src string) (*VM, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{
		Level:       slog.LevelDebug,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr { return dropTime(a) },
	}))
	v, err := New(log)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, v.Close()) })
	require.NoError(t, v.Load("test.js", src))
	return v, &logs
}

func dropTime(a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func TestCall(t *testing.T) {
	tests := []struct {
		name string
		src  string
		arg  string
		want string
	}{
		{
			name: "a string returned",
			src:  `function f(arg) { return "hello " + arg; }`,
			arg:  "world",
			want: "hello world",
		},
		{
			name: "a promise resolved after jobs",
			src:  `async function f(arg) { await null; await Promise.resolve(); return arg.toUpperCase(); }`,
			arg:  "world",
			want: "WORLD",
		},
		{
			name: "timers in the order they are due",
			src: `function f() {
				return new Promise(function (resolve) {
					var seen = [];
					setTimeout(function () { seen.push("late"); resolve(seen.join(",")); }, 50);
					setTimeout(function () { seen.push("soon"); }, 10);
					var cleared = setTimeout(function () { seen.push("cleared"); }, 20);
					clearTimeout(cleared);
					setTimeout(function () { seen.push("now"); });
				});
			}`,
			want: "now,soon,late",
		},
		{
			name: "messages through a MessageChannel",
			src: `function f(arg) {
				return new Promise(function (resolve) {
					var channel = new MessageChannel();
					channel.port1.onmessage = function (event) { resolve("got " + event.data); };
					channel.port2.postMessage(arg);
				});
			}`,
			arg:  "world",
			want: "got world",
		},
		{
			name: "a stream read to its end",
			src: `async function f(arg) {
				var stream = new ReadableStream({
					n: 0,
					start: function (c) { c.enqueue("a"); },
					pull: function (c) { this.n++; if (this.n < 3) c.enqueue(String(this.n)); else c.close(); },
				});
				var reader = stream.getReader(), out = "";
				for (;;) {
					var r = await reader.read();
					if (r.done) return out;
					out += r.value;
				}
			}`,
			want: "a12",
		},
		{
			name: "UTF-8 there and back",
			src: `function f(arg) {
				var bytes = new TextEncoder().encode(arg);
				var d = new TextDecoder(), out = "";
				for (var i = 0; i < bytes.length; i++) out += d.decode(bytes.subarray(i, i + 1), { stream: true });
				return bytes.length + " " + out + d.decode();
			}`,
			arg:  "é京😀",
			want: "9 é京😀",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, _ := newVM(t, tt.src)
			got, err := v.Call(t.Context(), "f", tt.arg)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCallErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{name: "a throw", src: `function f() { throw new Error("broken page"); }`, want: "broken page"},
		{name: "a rejection", src: `async function f() { await null; throw new Error("no data"); }`, want: "no data"},
		{name: "not a function", src: `var f = 1;`, want: "f is not a function"},
		{name: "not a string", src: `function f() { return 42; }`, want: "expected a string, got number"},
		{name: "a promise that never settles", src: `function f() { return new Promise(function () {}); }`, want: "never settled"},
		{name: "setInterval", src: `function f() { setInterval(function () {}, 10); return ""; }`, want: "setInterval is not available"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, _ := newVM(t, tt.src)
			_, err := v.Call(t.Context(), "f", "")
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestCallInterruptedByContext(t *testing.T) {
	v, _ := newVM(t, `function f() { for (;;) {} }`)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	_, err := v.Call(ctx, "f", "")

	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NoError(t, v.Load("after.js", `function g() { return "still usable"; }`))
	out, err := v.Call(t.Context(), "g", "")
	require.NoError(t, err)
	assert.Equal(t, "still usable", out)
}

func TestConsole(t *testing.T) {
	v, logs := newVM(t, `function f() {
		console.log("plain", 1, { a: [2] });
		console.warn("careful");
		console.error(new Error("bad"));
		return "";
	}`)

	_, err := v.Call(t.Context(), "f", "")

	require.NoError(t, err)
	assert.Contains(t, logs.String(), `level=INFO msg="plain 1 {\"a\":[2]}"`)
	assert.Contains(t, logs.String(), `level=WARN msg=careful`)
	assert.Contains(t, logs.String(), `level=ERROR msg="Error: bad`)
}

func TestLoadError(t *testing.T) {
	v, err := New(slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	defer func() { assert.NoError(t, v.Close()) }()

	err = v.Load("page.js", `function (`)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "page.js")
	assert.Contains(t, err.Error(), "SyntaxError")
}
