package importmap

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/tailwind"
)

// builtInPlugin is a plugin udone has, with what it lets an app do.
type builtInPlugin struct{ name, does string }

// builtIn are the plugins udone has.
var builtIn = []builtInPlugin{
	{CommonJSPlugin, "run CommonJS packages, React among them"},
	{compat.CSSPlugin, `import a style sheet from a module: import "./index.css"`},
	{PreactCompatPlugin, "load preact/compat where an import names React"},
	{ReactRefreshPlugin, "keep React components' state across edits in dev"},
	{tailwind.Plugin, "compile Tailwind CSS 4"},
	{compat.TSPlugin, "import as TypeScript resolves: without extensions, of folders, and through tsconfig.json paths"},
}

// unknownPlugin is the error for a plugin udone does not have.
func unknownPlugin(name string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "package.json: unknown plugin %q in udone.plugins; the plugins are:", name)
	for _, p := range builtIn {
		fmt.Fprintf(&b, "\n  %-14s %s", p.name, p.does)
	}
	return fmt.Errorf("%s", b.String())
}

// needPlugins is the error for an app that needs plugins it does not have
// on. needed gives, for each, what in the app needs it. The error says all
// of them at once, and the plugins field that turns them on.
func needPlugins(plugins []string, needed map[string]string) error {
	var b strings.Builder
	b.WriteString("the app needs plugins it does not have on:")
	for _, p := range builtIn {
		if why, ok := needed[p.name]; ok {
			fmt.Fprintf(&b, "\n  %-14s %s, to %s", p.name, why, p.does)
		}
	}
	all := append(slices.Collect(maps.Keys(needed)), plugins...)
	slices.Sort(all)
	all = slices.Compact(all) // package.json may name a plugin twice
	quoted := make([]string, len(all))
	for i, name := range all {
		quoted[i] = fmt.Sprintf("%q", name)
	}
	fmt.Fprintf(&b, "\nTurn them on in package.json:\n  \"udone\": { \"plugins\": [%s] }", strings.Join(quoted, ", "))
	b.WriteString("\nWhat each one does: https://docs.udone.dev/plugins")
	return fmt.Errorf("%s", b.String())
}

// tailwindSheet names the first style sheet under src that Tailwind has to
// compile, or "". Like build, it looks at them all, since the page may link
// one that no module imports.
func tailwindSheet(appDir string) (string, error) {
	var found string
	err := fs.WalkDir(os.DirFS(appDir), "src", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(name) != ".css" {
			return err
		}
		content, err := fs.ReadFile(os.DirFS(appDir), name)
		if err != nil {
			return err
		}
		if tailwind.Uses(content) {
			found = name
			return fs.SkipAll
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil // an app without src has no style sheets there
	}
	return found, err
}
