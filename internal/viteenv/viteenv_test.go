package viteenv

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnv_Module(t *testing.T) {
	app := t.TempDir()
	write := func(name, content string) {
		require.NoError(t, os.WriteFile(filepath.Join(app, name), []byte(content), 0o644))
	}
	write(".env", "# settings\nVITE_API=https://a.example\nVITE_NAME='Ada # not a comment'\nSECRET=hidden\nexport VITE_LOCAL=no\n")
	write(".env.local", "VITE_LOCAL=yes\n")
	write(".env.production", `VITE_API="https://b.example"`+"\n")
	write(".env.development", "VITE_API=https://dev.example # a comment\n")
	t.Setenv("VITE_FROM_ENV", "set")
	tests := map[string]struct {
		mode string
		code string
		want string
	}{
		"a file's value":             {mode: "development", code: `f(import.meta.env.VITE_API);`, want: `f("https://dev.example");`},
		"the mode's file wins":       {mode: "production", code: `f(import.meta.env.VITE_API);`, want: `f("https://b.example");`},
		"a local file wins":          {mode: "development", code: `f(import.meta.env.VITE_LOCAL);`, want: `f("yes");`},
		"quoted as written":          {mode: "development", code: `f(import.meta.env.VITE_NAME);`, want: `f("Ada # not a comment");`},
		"from the environment":       {mode: "development", code: `f(import.meta.env.VITE_FROM_ENV);`, want: `f("set");`},
		"the mode":                   {mode: "production", code: `f(import.meta.env.MODE, import.meta.env.DEV, import.meta.env.PROD);`, want: `f("production", false, true);`},
		"no VITE_ prefix, not there": {mode: "development", code: `f(import.meta.env.SECRET);`, want: "SECRET"},
		"in a string, left as it is": {mode: "development", code: `f("import.meta.env");`, want: `f("import.meta.env");`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			env, err := New([]string{Plugin}, app, tt.mode)
			require.NoError(t, err)

			got, err := env.Module("src/main.ts", tt.code)

			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
			assert.NotContains(t, got, "hidden", "a variable without the prefix never reaches the page")
		})
	}
}

func TestEnv_Module_NoPlugin(t *testing.T) {
	tests := map[string]struct {
		code    string
		wantErr bool
	}{
		"reads it":            {code: `f(import.meta.env.VITE_API);`, wantErr: true},
		"reads it whole":      {code: `const env = import.meta.env;`, wantErr: true},
		"in a string":         {code: `f("import.meta.env.VITE_API");`},
		"in a comment":        {code: "// import.meta.env.VITE_API\nf();"},
		"does not mention it": {code: `f(import.meta.url);`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			env, err := New(nil, t.TempDir(), "development")
			require.NoError(t, err)

			got, err := env.Module("src/main.ts", tt.code)

			if tt.wantErr {
				assert.ErrorContains(t, err, `src/main.ts reads import.meta.env, which a browser does not have; add "vite-env"`)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.code, got)
		})
	}
}

func TestReads(t *testing.T) {
	tests := map[string]struct {
		file   string
		source string
		want   bool
	}{
		"TSX":          {file: "src/App.tsx", source: `const u: string = import.meta.env.VITE_API; export default () => <p>{u}</p>;`, want: true},
		"a comment":    {file: "src/App.tsx", source: `// import.meta.env` + "\nexport default () => <p />;"},
		"not a module": {file: "src/data.json", source: `{"a": "import.meta.env"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Reads(tt.file, []byte(tt.source))

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNew_BadFile(t *testing.T) {
	app := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(app, ".env"), []byte("VITE_A=1\nnot a line\n"), 0o644))

	_, err := New([]string{Plugin}, app, "development")

	assert.ErrorContains(t, err, ".env: line 2 is not NAME=value")
}

// Notepad may save a .env file with a byte order mark, which is not part of
// the first name.
func TestNew_ByteOrderMark(t *testing.T) {
	app := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(app, ".env"), append([]byte{0xEF, 0xBB, 0xBF}, "VITE_A=1\r\nVITE_B=2\r\n"...), 0o644))
	env, err := New([]string{Plugin}, app, "development")
	require.NoError(t, err)

	got, err := env.Module("src/main.ts", `f(import.meta.env.VITE_A, import.meta.env.VITE_B);`)

	require.NoError(t, err)
	assert.Contains(t, got, `f("1", "2");`)
}

func TestNew_NonIdentAndEscapes(t *testing.T) {
	app := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(app, ".env"), []byte(
		"VITE_FOO-BAR=ignored-as-ident\n"+
			"VITE_QUOTED=\"hello # not comment\" # trailing\n"+
			"VITE_PATH=\"C:\\\\new\\\\dir\"\n",
	), 0o644))
	env, err := New([]string{Plugin}, app, "development")
	require.NoError(t, err)

	got, err := env.Module("src/main.ts", `f(import.meta.env.VITE_QUOTED, import.meta.env.VITE_PATH);`)

	require.NoError(t, err)
	assert.Contains(t, got, `"hello # not comment"`)
	assert.Contains(t, got, `C:\\new\\dir`)
}
