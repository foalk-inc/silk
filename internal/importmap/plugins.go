package importmap

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/viteenv"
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
	{compat.TSPlugin, "import as TypeScript resolves: without extensions, of folders, and through the aliases in package.json"},
	{viteenv.Plugin, "read import.meta.env as Vite defines it: the VITE_ variables of .env files, MODE, DEV and PROD"},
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
