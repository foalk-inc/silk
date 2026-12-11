// Package tsconfig reads an app's tsconfig.json, which is the app's own:
// udone takes the aliases its imports use from it, and the editor's options
// from the file it extends, which udone writes.
package tsconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Generated is where udone writes the tsconfig.json that the app's extends,
// relative to the app: it holds paths of this machine, so it is not
// committed.
const Generated = ".udone/tsconfig.json"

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

// ExtendsGenerated reports whether the app at appDir has a tsconfig.json
// that extends the one udone writes, which is how an app asks for it.
func ExtendsGenerated(appDir string) (has, extended bool) {
	f, err := Read(filepath.Join(appDir, "tsconfig.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, false
	}
	for _, name := range f.Extends {
		if filepath.Clean(filepath.FromSlash(name)) == filepath.FromSlash(Generated) {
			return true, true
		}
	}
	return true, false
}

// Aliases are the paths of the app's tsconfig.json, or of what it extends,
// with every target made absolute: TypeScript takes them relative to the
// baseUrl, or else to the file that has them. An app without the file, or
// with one udone cannot read, has none; whoever reads it says what is wrong.
func Aliases(appDir string) map[string][]string {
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
	f, err := Read(name)
	if err != nil {
		return nil, false, ""
	}
	dir := filepath.Dir(name)
	for _, parent := range f.Extends {
		// A package's config holds no aliases of the app.
		if !strings.HasPrefix(parent, ".") && !filepath.IsAbs(filepath.FromSlash(parent)) {
			continue
		}
		file := filepath.Join(dir, filepath.FromSlash(parent))
		if strings.HasSuffix(filepath.ToSlash(file), "/"+Generated) {
			continue // the editor's, which may not decide what the page loads
		}
		if filepath.Ext(file) != ".json" {
			file += ".json"
		}
		p, set, b := aliases(file, seen)
		if p != nil {
			paths = p
			if !baseSet {
				base = b
			}
		}
		if set {
			baseSet, base = true, b
		}
	}
	if f.CompilerOptions.BaseURL != nil {
		baseSet, base = true, filepath.Join(dir, filepath.FromSlash(*f.CompilerOptions.BaseURL))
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
				return out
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

// CompilerOptions are the options udone type-checks an app with, the same
// for udone check and for the editor, which add what each needs.
// jsxImportSource is the package whose jsx-runtime the app's JSX compiles to,
// such as "react", or "@solidjs/web" for Solid's compiler, or empty for none,
// where JSX compiles to calls of React.createElement or of a /** @jsx */
// pragma's function.
func CompilerOptions(jsxImportSource string) map[string]any {
	options := map[string]any{
		"target":                     "esnext",
		"module":                     "esnext",
		"moduleResolution":           "bundler",
		"lib":                        []string{"esnext", "dom"},
		"types":                      []string{}, // only what the app imports
		"strict":                     true,
		"allowJs":                    true, // the app may be .js, or import some
		"allowImportingTsExtensions": true, // udone serves "./Counter.tsx" as written
		"isolatedModules":            true, // files are compiled one at a time
		"noEmit":                     true,
		"skipLibCheck":               true,
	}
	switch jsxImportSource {
	case "":
		options["jsx"] = "react"
	case "@solidjs/web":
		options["jsx"] = "preserve" // Solid's own compiler turns JSX into code
		options["jsxImportSource"] = jsxImportSource
	default:
		options["jsx"] = "react-jsx"
		options["jsxImportSource"] = jsxImportSource
	}
	return options
}
