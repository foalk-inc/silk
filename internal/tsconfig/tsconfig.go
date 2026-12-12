// Package tsconfig reads an app's tsconfig.json, which is the app's own: udone
// takes from it the aliases its imports use, and nothing else.
package tsconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// File is what udone reads of a tsconfig.json.
type File struct {
	Extends         extends `json:"extends"`
	CompilerOptions struct {
		BaseURL *string             `json:"baseUrl"`
		Paths   map[string][]string `json:"paths"`
	} `json:"compilerOptions"`
}

// extends is a tsconfig.json's "extends", one name or several.
type extends []string

func (e *extends) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*e = extends{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(e))
}

// Read reads the tsconfig.json named name, which may have comments and
// trailing commas, as TypeScript allows.
func Read(name string) (File, error) {
	var f File
	content, err := os.ReadFile(name)
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(standard(content), &f); err != nil {
		return f, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// oldHeader opens the tsconfig.json that udone 0.4.0 wrote for the editor,
// with "udone": {"tsconfig": true}: its paths point each import at types in
// the cache, which are no aliases of the app.
const oldHeader = "// Written by udone from package.json"

// WrittenByUdone reports whether the app's tsconfig.json is one udone 0.4.0
// wrote. Aliases leaves it out; whoever reads it says to delete it.
func WrittenByUdone(appDir string) bool {
	content, err := os.ReadFile(filepath.Join(appDir, "tsconfig.json"))
	return err == nil && strings.HasPrefix(string(content), oldHeader)
}

// Aliases are the paths of the app's tsconfig.json, or of what it extends,
// with every target made absolute: TypeScript takes them relative to the
// baseUrl, or else to the file that has them. An app without the file, or
// with one udone cannot read, has none; whoever reads it says what is wrong.
func Aliases(appDir string) map[string][]string {
	if WrittenByUdone(appDir) {
		return nil
	}
	paths, _, base := aliases(filepath.Join(appDir, "tsconfig.json"), map[string]bool{})
	for _, targets := range paths {
		for i, target := range targets {
			if !filepath.IsAbs(filepath.FromSlash(target)) {
				targets[i] = filepath.ToSlash(filepath.Join(base, filepath.FromSlash(target)))
			}
		}
	}
	return paths
}

// aliases reads the paths that name has, or else inherits, and the directory
// they are relative to. A file extends others in order, each overriding the
// last, and overrides them all.
func aliases(name string, seen map[string]bool) (paths map[string][]string, baseSet bool, base string) {
	if seen[name] {
		return nil, false, ""
	}
	seen[name] = true
	defer delete(seen, name)
	f, err := Read(name)
	if err != nil {
		return nil, false, ""
	}
	dir := filepath.Dir(name)
	for _, parent := range f.Extends {
		// A package's config holds no aliases of the app.
		p := filepath.FromSlash(parent)
		if !strings.HasPrefix(parent, ".") && !filepath.IsAbs(p) {
			continue
		}
		file := p
		if !filepath.IsAbs(p) {
			file = filepath.Join(dir, p)
		}
		if filepath.Ext(file) != ".json" {
			file += ".json"
		}
		p2, set, b := aliases(file, seen)
		if p2 != nil {
			paths = p2
			if !baseSet {
				base = b
			}
		}
		if set {
			baseSet, base = true, b
		}
	}
	if f.CompilerOptions.BaseURL != nil {
		b := filepath.FromSlash(*f.CompilerOptions.BaseURL)
		if !filepath.IsAbs(b) {
			b = filepath.Join(dir, b)
		}
		baseSet, base = true, b
	}
	if f.CompilerOptions.Paths != nil {
		paths = f.CompilerOptions.Paths
		if !baseSet {
			base = dir
		}
	}
	return paths, baseSet, base
}

// standard turns the JSON with comments and trailing commas that
// tsconfig.json may hold into standard JSON.
func standard(content []byte) []byte {
	content = bytes.TrimPrefix(content, []byte("\uFEFF"))
	out := make([]byte, 0, len(content))
	for i := 0; i < len(content); i++ {
		switch c := content[i]; {
		case c == '"':
			// A string, escapes included, as it is.
			j := i + 1
			for ; j < len(content) && content[j] != '"'; j++ {
				if content[j] == '\\' {
					j++
				}
			}
			out = append(out, content[i:min(j+1, len(content))]...)
			i = j
		case c == '/' && i+1 < len(content) && content[i+1] == '/':
			for i < len(content) && content[i] != '\n' {
				i++
			}
			out = append(out, '\n')
		case c == '/' && i+1 < len(content) && content[i+1] == '*':
			end := strings.Index(string(content[i+2:]), "*/")
			if end < 0 {
				return append(out, content[i:]...) // leave unterminated comment so JSON fails
			}
			i += end + 3
			out = append(out, ' ')
		case c == '}' || c == ']':
			// Drop a comma before it, with only space between.
			k := len(out) - 1
			for k >= 0 && strings.ContainsRune(" \t\r\n", rune(out[k])) {
				k--
			}
			if k >= 0 && out[k] == ',' {
				out = append(out[:k], out[k+1:]...)
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}
