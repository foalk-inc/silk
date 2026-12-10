package importmap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// The commonjs plugin runs CommonJS package files in the browser as they are
// published: a loader fetches them with their integrity and runs them with
// module, exports, require and process. Each CommonJS specifier gets a small
// ES module, its wrapper, that waits for the loader and re-exports the result.

//go:embed loader.js
var loaderJS string

// LoaderPath is where the loader is, below udone's own files.
const LoaderPath = "cjs.js"

// WrapperPath is where the wrapper of specifier is, below udone's own files.
func WrapperPath(specifier string) string {
	return "cjs/" + specifier + ".js"
}

// Loader is the loader for the map, fetching package files below prefix. The
// packages it runs see nodeEnv as process.env.NODE_ENV.
func (r *Map) Loader(prefix, nodeEnv string) (string, error) {
	integrity := map[string]string{}
	for file := range r.Requires {
		integrity[file] = r.Integrity[file]
	}
	config, err := json.Marshal(map[string]any{"prefix": prefix, "nodeEnv": nodeEnv, "requires": r.Requires, "integrity": integrity})
	if err != nil {
		return "", err
	}
	return "const config = " + string(config) + ";\n" + loaderJS, nil
}

// Wrapper is the ES module for a CommonJS specifier of the record. Its
// default export is module.exports, or its default when the file was compiled
// from an ES module, as bundlers do; each name in Exports is a named export.
func (r *Map) Wrapper(specifier string) (string, bool) {
	if !slices.Contains(r.CommonJS, specifier) {
		return "", false
	}
	file := r.Imports[specifier]
	loader := strings.Repeat("../", strings.Count(WrapperPath(specifier), "/")) + LoaderPath
	var b strings.Builder
	fmt.Fprintf(&b, "import { load } from %q;\n", loader)
	fmt.Fprintf(&b, "const m = await load(%q);\n", file)
	b.WriteString("export default m !== null && typeof m === \"object\" && m.__esModule && \"default\" in m ? m.default : m;\n")
	// Through a local, since a name may be a reserved word, which only
	// export { x as name } allows.
	var names []string
	for i, name := range r.Exports[file] {
		fmt.Fprintf(&b, "const _%d = m.%s;\n", i, name)
		names = append(names, fmt.Sprintf("_%d as %s", i, name))
	}
	if len(names) > 0 {
		b.WriteString("export { " + strings.Join(names, ", ") + " };\n")
	}
	return b.String(), true
}

var (
	// exports.name = and module.exports.name =
	assigned = regexp.MustCompile(`(?:^|[^.\w$])(?:module\.)?exports\.([A-Za-z_$][\w$]*)\s*=[^=]`)
	// Object.defineProperty(exports, "name"
	defined = regexp.MustCompile(`Object\.defineProperty\(\s*(?:module\.)?exports\s*,\s*["']([A-Za-z_$][\w$]*)["']`)
	// module.exports = { a, b: x }
	literal = regexp.MustCompile(`module\.exports\s*=\s*\{([^{}]*)\}`)
	// module.exports = require("./x")
	reexport = regexp.MustCompile(`module\.exports\s*=\s*require\(\s*["']([^"']+)["']\s*\)`)
	key      = regexp.MustCompile(`^\s*([A-Za-z_$][\w$]*)\s*(?::|$)`)
)

// exportNames finds, without running anything, the names the CommonJS file
// sets on its exports, the way Node's cjs-module-lexer does, sorted. A file
// that replaces its exports with another file's gives that file's names, so
// both builds of a package that picks one by NODE_ENV count.
func exportNames(pkgDir string, requires map[string]map[string]string, file string, seen map[string]bool) ([]string, error) {
	if seen[file] {
		return nil, nil
	}
	seen[file] = true
	if _, ok := requires[file]; !ok {
		return nil, nil // an ES module; its names are its own business
	}
	source, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(unversioned(file))))
	if err != nil {
		return nil, err
	}
	text := string(source)
	found := map[string]bool{}
	for _, m := range assigned.FindAllStringSubmatch(text, -1) {
		found[m[1]] = true
	}
	for _, m := range defined.FindAllStringSubmatch(text, -1) {
		found[m[1]] = true
	}
	for _, m := range literal.FindAllStringSubmatch(text, -1) {
		for _, field := range strings.Split(m[1], ",") {
			if k := key.FindStringSubmatch(field); k != nil {
				found[k[1]] = true
			}
		}
	}
	for _, m := range reexport.FindAllStringSubmatch(text, -1) {
		target, ok := requires[file][m[1]]
		if !ok {
			continue
		}
		names, err := exportNames(pkgDir, requires, target, seen)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			found[name] = true
		}
	}
	delete(found, "default")
	delete(found, "__esModule")
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

// forwarding matches a CommonJS file, minified, that does nothing but hand on
// the exports of the one file it requires.
var forwarding = regexp.MustCompile(`^(?:"use strict";)?module\.exports=require\("([^"\\]+)"\);?\n?$`)

// skipForwarders has whatever loads a CommonJS file that only forwards to
// another, with define applied, load that other file instead, and drops the
// forwarder from made. React's entries are such files once NODE_ENV is
// settled: if (process.env.NODE_ENV === "production") module.exports =
// require("./cjs/react.production.js"). The exports are the same object
// either way, and the page fetches and runs one file less for each. entries,
// the CommonJS files that specifiers load, follows. It returns the files
// skipped, each with the file loaded in its place.
func skipForwarders(pkgDir string, define map[string]string, made *Map, entries map[string]bool) (map[string]string, error) {
	next := map[string]string{} // forwarder → the CommonJS file it requires
	for file, requires := range made.Requires {
		if len(requires) != 1 {
			continue
		}
		source, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(unversioned(file))))
		if err != nil {
			return nil, err
		}
		out := api.Transform(string(source), api.TransformOptions{Define: define, MinifySyntax: true, MinifyWhitespace: true})
		m := forwarding.FindStringSubmatch(string(out.Code))
		if len(out.Errors) > 0 || m == nil {
			continue
		}
		if target, ok := requires[m[1]]; ok {
			if _, commonJS := made.Requires[target]; commonJS {
				next[file] = target
			}
		}
	}
	// end is where file's forwarding ends, or false for a ring of them, which
	// is left as published.
	end := func(file string) (string, bool) {
		seen := map[string]bool{}
		for {
			to, ok := next[file]
			if !ok {
				return file, true
			}
			if seen[file] {
				return "", false
			}
			seen[file] = true
			file = to
		}
	}
	skipped := map[string]string{}
	for file := range next {
		if to, ok := end(file); ok {
			skipped[file] = to
		}
	}
	for _, specifier := range made.CommonJS {
		if to, ok := skipped[made.Imports[specifier]]; ok {
			made.Imports[specifier] = to
		}
	}
	for file := range entries {
		if to, ok := skipped[file]; ok {
			delete(entries, file)
			entries[to] = true
		}
	}
	for _, requires := range made.Requires {
		for specifier, target := range requires {
			if to, ok := skipped[target]; ok {
				requires[specifier] = to
			}
		}
	}
	for file := range skipped {
		delete(made.Requires, file)
		delete(made.Integrity, file)
	}
	return skipped, nil
}

// unversioned is the path in the unpacked tree of a file written as
// "name@version/path".
func unversioned(file string) string {
	at := strings.Index(file[1:], "@") + 1 // a scope starts with @ too
	slash := strings.Index(file[at:], "/") + at
	return file[:at] + file[slash:]
}
