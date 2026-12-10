package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/foalk-inc/udone/internal/importmap"
)

// What a module or a declaration file imports. A match inside a comment or a
// string costs an entry in paths at most, so the source is not parsed.
var (
	imports    = regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*\(\s*|\bimport\s+|\brequire\s*\(\s*|\bdeclare\s+module\s+)["']([^"'\n]+)["']`)
	references = regexp.MustCompile(`///\s*<reference\s+(types|path)\s*=\s*["']([^"']+)["']`)
)

// typePaths maps each package specifier TypeScript will meet to its
// declaration file: those src imports, those the declarations found import in
// turn, the JSX runtime, and every declared package, so that an editor
// completes it before its first import.
func typePaths(appDir string, c Config) (map[string][]string, error) {
	var queue []string
	err := filepath.WalkDir(filepath.Join(appDir, "src"), func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		switch filepath.Ext(name) {
		case ".ts", ".tsx", ".mts", ".js", ".jsx", ".mjs":
			queue = append(queue, name)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	paths := map[string][]string{}
	asked := map[string]bool{}
	need := func(specifier string) {
		// Not a package: a relative path, a URL, "node:fs", or a pattern.
		if asked[specifier] || strings.HasPrefix(specifier, ".") || strings.HasPrefix(specifier, "/") || strings.ContainsAny(specifier, ":*") {
			return
		}
		asked[specifier] = true
		resolved := specifier
		if c.Alias != nil {
			resolved = c.Alias(specifier)
		}
		if file := typesOf(c.PkgDir, resolved); file != "" {
			paths[specifier] = []string{filepath.ToSlash(file)}
			queue = append(queue, file)
		}
	}
	if c.JSXImportSource != "" {
		need(c.JSXImportSource)
		need(c.JSXImportSource + "/jsx-runtime")
	}
	for _, name := range c.Dependencies {
		if !strings.HasPrefix(name, "@types/") { // imported by the name it types
			need(name)
		}
	}

	read := map[string]bool{}
	for len(queue) > 0 {
		file := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		if read[file] {
			continue
		}
		read[file] = true
		source, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		relative := func(name string) {
			if found := declaration(filepath.Join(filepath.Dir(file), filepath.FromSlash(name))); found != "" {
				queue = append(queue, found)
			}
		}
		for _, m := range references.FindAllSubmatch(source, -1) {
			if string(m[1]) == "path" {
				relative(string(m[2]))
			} else {
				need(string(m[2]))
			}
		}
		for _, m := range imports.FindAllSubmatch(source, -1) {
			if specifier := string(m[1]); strings.HasPrefix(specifier, ".") {
				relative(specifier)
			} else {
				need(specifier)
			}
		}
	}
	return paths, nil
}

// typesOf is the declaration file of specifier among the packages in pkgDir,
// its own or else its @types package's, or "" when there is none.
func typesOf(pkgDir, specifier string) string {
	name := importmap.PackageName(specifier)
	subpath := strings.TrimPrefix(strings.TrimPrefix(specifier, name), "/")
	if file := inPackage(filepath.Join(pkgDir, filepath.FromSlash(name)), subpath); file != "" {
		return file
	}
	// DefinitelyTyped names the types of "@scope/name" "@types/scope__name".
	mangled := strings.Replace(strings.TrimPrefix(name, "@"), "/", "__", 1)
	return inPackage(filepath.Join(pkgDir, "@types", mangled), subpath)
}

type manifest struct {
	Exports json.RawMessage `json:"exports"`
	Types   string          `json:"types"`
	Typings string          `json:"typings"`
	Main    string          `json:"main"`
}

// readManifest reads dir/package.json. One that is missing or unreadable
// declares nothing: the editor goes without those types.
func readManifest(dir string) manifest {
	var m manifest
	content, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil || json.Unmarshal(content, &m) != nil {
		return manifest{}
	}
	return m
}

// inPackage resolves subpath, "" for the package itself, in the package at dir
// as TypeScript does with moduleResolution "bundler".
func inPackage(dir, subpath string) string {
	m := readManifest(dir)
	in := func(name string) string { return declaration(filepath.Join(dir, filepath.FromSlash(name))) }
	if len(m.Exports) == 0 || string(m.Exports) == "null" {
		switch {
		case subpath != "":
			return in(subpath)
		case m.Types != "":
			return in(m.Types)
		case m.Typings != "":
			return in(m.Typings)
		case m.Main != "":
			return in(m.Main)
		}
		return in("index")
	}
	key := path.Join(".", subpath)
	if subpath != "" {
		key = "./" + subpath
	}
	value, star := exported(m.Exports, key)
	for _, target := range targets(value) {
		if file := in(strings.ReplaceAll(target, "*", star)); file != "" {
			return file
		}
	}
	return ""
}

// exported is the value of key in exports, and what a "*" in it stands for.
func exported(exports json.RawMessage, key string) (value json.RawMessage, star string) {
	entries := members(exports)
	// Without keys of paths, exports is the value of the package itself.
	if len(entries) == 0 || !strings.HasPrefix(entries[0].key, ".") {
		entries = []member{{".", exports}}
	}
	longest := -1
	for _, e := range entries {
		if e.key == key {
			return e.value, ""
		}
		head, tail, found := strings.Cut(e.key, "*")
		if found && len(head) > longest && len(key) >= len(head)+len(tail) &&
			strings.HasPrefix(key, head) && strings.HasSuffix(key, tail) {
			longest, value, star = len(head), e.value, key[len(head):len(key)-len(tail)]
		}
	}
	return value, star
}

// targets lists the files a value of exports offers TypeScript, in the order
// it tries them: that in which the conditions are written.
func targets(value json.RawMessage) []string {
	var one string
	if json.Unmarshal(value, &one) == nil {
		return []string{one}
	}
	var all []string
	var list []json.RawMessage
	if json.Unmarshal(value, &list) == nil {
		for _, v := range list {
			all = append(all, targets(v)...)
		}
		return all
	}
	for _, m := range members(value) {
		switch m.key {
		case "types", "import", "browser", "default":
			all = append(all, targets(m.value)...)
		}
	}
	return all
}

type member struct {
	key   string
	value json.RawMessage
}

// members lists those of a JSON object in the order written, which a map
// would lose. Anything else has none.
func members(object json.RawMessage) []member {
	d := json.NewDecoder(bytes.NewReader(object))
	if open, err := d.Token(); err != nil || open != json.Delim('{') {
		return nil
	}
	var all []member
	for d.More() {
		token, err := d.Token()
		key, ok := token.(string)
		var value json.RawMessage
		if err != nil || !ok || d.Decode(&value) != nil {
			return nil
		}
		all = append(all, member{key, value})
	}
	return all
}

// declaration is the file TypeScript reads for an import of name, a path with
// or without an extension, or "" when there is none.
func declaration(name string) string {
	if file := declarationFile(name); file != "" {
		return file
	}
	// A directory: where its package.json points, or else its index.
	m := readManifest(name)
	for _, target := range []string{m.Types, m.Typings, m.Main, "index"} {
		if target == "" {
			continue
		}
		if file := declarationFile(filepath.Join(name, filepath.FromSlash(target))); file != "" {
			return file
		}
	}
	return ""
}

// declarationFile is declaration for a name that is not a directory.
func declarationFile(name string) string {
	var candidates []string
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	switch ext {
	case ".ts", ".tsx", ".mts", ".cts":
		candidates = []string{name}
	case ".js", ".jsx":
		candidates = []string{stem + ".d.ts", stem + ".ts", stem + ".tsx"}
	case ".mjs":
		candidates = []string{stem + ".d.mts"}
	case ".cjs":
		candidates = []string{stem + ".d.cts"}
	}
	for _, kind := range []string{".d.ts", ".d.mts", ".d.cts", ".ts", ".tsx"} {
		candidates = append(candidates, name+kind)
	}
	for _, file := range candidates {
		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			return file
		}
	}
	return ""
}
