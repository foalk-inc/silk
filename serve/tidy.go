package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// manifest is the part of package.json that silk reads.
type manifest struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

func parseManifest(content []byte) (manifest, error) {
	var m manifest
	if err := json.Unmarshal(content, &m); err != nil {
		return m, fmt.Errorf("package.json: %w", err)
	}
	return m, nil
}

// reqs lists every dependency as "name@range".
func (m manifest) reqs() []string {
	var reqs []string
	for _, deps := range []map[string]string{m.Dependencies, m.DevDependencies} {
		for name, version := range deps {
			reqs = append(reqs, name+"@"+version)
		}
	}
	slices.Sort(reqs)
	return reqs
}

func (m manifest) declares(name string) bool {
	_, dependency := m.Dependencies[name]
	_, dev := m.DevDependencies[name]
	return dependency || dev
}

// Rejects what only looks like a package, such as the aliases "@/x" and "~/x".
var npmName = regexp.MustCompile(`^(@[a-z0-9-][a-z0-9._-]*/)?[a-z0-9-][A-Za-z0-9._-]*$`)

// tidy makes "dependencies" in package.json match what src imports. A package
// that js.lock already holds is declared at that version, and another one at the
// newest version old enough. devDependencies are left alone.
//
// It returns the new package.json and the lock to install it from.
func tidy(ctx context.Context, h *helper, registry, appDir string, content, lock []byte, minAge time.Duration) ([]byte, []byte, error) {
	m, err := parseManifest(content)
	if err != nil {
		return nil, nil, err
	}
	files, text, err := sources(appDir)
	if err != nil {
		return nil, nil, err
	}
	imported, err := appImports(h, appDir, files)
	if err != nil {
		return nil, nil, err
	}
	used := map[string]bool{}
	for specifier := range imported {
		if name := packageName(specifier); npmName.MatchString(name) {
			used[name] = true
		}
	}

	deps := maps.Clone(m.Dependencies)
	if deps == nil {
		deps = map[string]string{}
	}
	var removed []string
	for _, name := range slices.Sorted(maps.Keys(m.Dependencies)) {
		// Type-only imports vanish when compiled, so a mention also counts.
		if !used[name] && !mentions(text, name) {
			delete(deps, name)
			removed = append(removed, name)
		}
	}
	var added []string
	for _, name := range slices.Sorted(maps.Keys(used)) {
		if !m.declares(name) {
			added = append(added, name)
		}
	}
	if len(added) == 0 && len(removed) == 0 {
		return content, lock, nil
	}

	if len(added) > 0 {
		// The resolver prefers a version the lock already holds, so "*" keeps it.
		reqs := m.reqs()
		for _, name := range added {
			reqs = append(reqs, name+"@*")
		}
		packages, resolved, err := resolveAll(ctx, h, registry, reqs, lock, false, minAge)
		if err != nil {
			return nil, nil, err
		}
		lock = resolved
		versions := versionsByName(packages)
		for _, name := range added {
			version, ok := versions[name]
			if !ok {
				return nil, nil, fmt.Errorf("%s: no version resolved", name)
			}
			deps[name] = "^" + version
			fmt.Printf("added %s@^%s\n", name, version)
		}
	}
	for _, name := range removed {
		fmt.Printf("removed %s\n", name)
	}

	content, err = withDependencies(content, deps)
	if err != nil {
		return nil, nil, err
	}
	return content, lock, nil
}

// fetch allows one version per name, so there is nothing to choose between.
func versionsByName(packages []pkg) map[string]string {
	versions := map[string]string{}
	for _, p := range packages {
		versions[p.Name] = p.Version
	}
	return versions
}

// sources lists every module and style sheet below src, with their text. Unlike
// dev, tidy looks at all of them, not only what main.tsx reaches.
func sources(appDir string) (files []string, text string, err error) {
	var all strings.Builder
	err = filepath.WalkDir(filepath.Join(appDir, "src"), func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		switch filepath.Ext(name) {
		case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".css":
		default:
			return nil
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		files = append(files, name)
		all.Write(content)
		all.WriteByte('\n')
		return nil
	})
	return files, all.String(), err
}

// mentions reports whether name appears quoted, alone or before a subpath.
func mentions(text, name string) bool {
	for _, quote := range []string{`"`, `'`} {
		if strings.Contains(text, quote+name+quote) || strings.Contains(text, quote+name+"/") {
			return true
		}
	}
	return false
}

// withDependencies replaces "dependencies", keeping the other fields, their order
// and the line endings.
func withDependencies(content []byte, deps map[string]string) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(content))
	if _, err := decoder.Token(); err != nil { // the opening brace
		return nil, fmt.Errorf("package.json: %w", err)
	}
	var keys []string
	fields := map[string]json.RawMessage{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("package.json: %w", err)
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("package.json: unexpected %v", token)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("package.json: %w", err)
		}
		keys = append(keys, key)
		fields[key] = value
	}
	if _, ok := fields["dependencies"]; !ok {
		keys = append(keys, "dependencies")
	}
	encoded, err := encodeJSON(deps) // sorted by name, as npm writes it
	if err != nil {
		return nil, err
	}
	fields["dependencies"] = encoded

	var compact bytes.Buffer
	compact.WriteByte('{')
	for i, key := range keys {
		name, err := encodeJSON(key)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			compact.WriteByte(',')
		}
		compact.Write(name)
		compact.WriteByte(':')
		compact.Write(fields[key])
	}
	compact.WriteByte('}')
	var out bytes.Buffer
	if err := json.Indent(&out, compact.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	if bytes.Contains(content, []byte("\r\n")) {
		return bytes.ReplaceAll(out.Bytes(), []byte("\n"), []byte("\r\n")), nil
	}
	return out.Bytes(), nil
}

// encodeJSON keeps "<" and ">" in version ranges readable.
func encodeJSON(value any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}
