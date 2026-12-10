package dev

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSources_Run(t *testing.T) {
	tests := map[string]struct {
		edit func(tb testing.TB, src string)
		want string
	}{
		"edited style sheet": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(src, "a.css"), "p { color: blue }")
			},
			want: "src/a.css",
		},
		"saved through a temporary file and renamed": {
			edit: func(tb testing.TB, src string) {
				tmp := filepath.Join(src, "a.css.tmp")
				write(tb, tmp, "p { color: blue }")
				require.NoError(tb, os.Rename(tmp, filepath.Join(src, "a.css")))
			},
			want: "src/a.css",
		},
		"new component": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(src, "B.tsx"), "export default function B() {}")
			},
			want: "src/B.tsx",
		},
		"new component in a new directory": {
			edit: func(tb testing.TB, src string) {
				require.NoError(tb, os.Mkdir(filepath.Join(src, "lib"), 0o755))
				write(tb, filepath.Join(src, "lib", "c.ts"), "export const c = 1;")
			},
			want: "src/lib/c.ts",
		},
		"edited module in a directory": {
			edit: func(tb testing.TB, src string) {
				write(tb, filepath.Join(src, "deep", "d.js"), "export const d = 2;")
			},
			want: "src/deep/d.js",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := testApp(t)

			got, took := watchFor(t, dir, func() { tt.edit(t, filepath.Join(dir, "src")) })

			assert.Equal(t, tt.want, got)
			// Well before the slow poll: a notification brought it.
			assert.Less(t, took, pollSlow/2)
		})
	}
}

func TestSources_Run_IgnoredFiles(t *testing.T) {
	dir := testApp(t)
	src := filepath.Join(dir, "src")

	got, _ := watchFor(t, dir, func() {
		write(t, filepath.Join(src, "a.css~"), "backup")
		write(t, filepath.Join(src, ".a.css.swp"), "swap")
		write(t, filepath.Join(src, "notes.txt"), "notes")
		write(t, filepath.Join(src, "4913"), "") // vim's write test
		// Then one source, so that something is reported.
		write(t, filepath.Join(src, "z.css"), "p {}")
	})

	assert.Equal(t, "src/z.css", got)
}

func TestSources_Run_Polling(t *testing.T) {
	dir := testApp(t)
	// No notifications, as when the system has none.
	s := &sources{dir: dir, fsys: os.DirFS(dir), log: slog.New(slog.DiscardHandler), modified: map[string]time.Time{}, watched: map[string]bool{}}
	s.scan(nil)

	got, _ := runFor(t, s, func() {
		write(t, filepath.Join(dir, "src", "a.css"), "p { color: blue }")
	})

	assert.Equal(t, "src/a.css", got)
}

// testApp makes an app whose sources were last modified an hour ago, so that
// an edit always gives a new modification time.
func testApp(tb testing.TB) string {
	tb.Helper()
	dir := tb.TempDir()
	old := time.Now().Add(-time.Hour)
	for _, name := range []string{"src/a.css", "src/A.tsx", "src/deep/d.js"} {
		file := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(tb, os.MkdirAll(filepath.Dir(file), 0o755))
		write(tb, file, "old")
		require.NoError(tb, os.Chtimes(file, old, old))
	}
	return dir
}

func write(tb testing.TB, file, content string) {
	tb.Helper()
	require.NoError(tb, os.WriteFile(file, []byte(content), 0o644))
}

// watchFor watches the app in dir with notifications, makes the edit, and
// returns the first source reported and how long after the edit it was.
func watchFor(tb testing.TB, dir string, edit func()) (string, time.Duration) {
	tb.Helper()
	s := newSources(dir, os.DirFS(dir), slog.New(slog.DiscardHandler))
	require.NotNil(tb, s.notify)
	defer func() { assert.NoError(tb, s.Close()) }()
	return runFor(tb, s, edit)
}

// runFor runs s, makes the edit, and returns the first source reported and
// how long after the edit it was.
func runFor(tb testing.TB, s *sources, edit func()) (string, time.Duration) {
	tb.Helper()
	ctx, cancel := context.WithTimeout(tb.Context(), 10*time.Second)
	defer cancel()
	changed := make(chan string, 100)
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.run(ctx, func(name string) { changed <- name })
	}()
	defer func() { cancel(); <-done }()

	edit()
	edited := time.Now()

	select {
	case name := <-changed:
		return name, time.Since(edited)
	case <-ctx.Done():
		tb.Fatal("no change reported")
		return "", 0
	}
}
