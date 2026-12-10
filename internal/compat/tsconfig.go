package compat

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Header opens the tsconfig.json that udone writes for editors (see package
// editor). A file without it is the app's own.
const Header = "// Written by udone from package.json: set compilerOptions in \"udone\" there.\n"

// Tsconfig is what esbuild is to take as the tsconfig.json of the app at
// appDir, for the aliases in its paths: "" to read the app's own file. The one
// udone writes also maps every package to its types, which no build may follow,
// so in its place, and where there is none yet, esbuild gets only the aliases
// that package.json holds.
func Tsconfig(appDir string) string {
	content, err := os.ReadFile(filepath.Join(appDir, "tsconfig.json"))
	if !errors.Is(err, fs.ErrNotExist) && !bytes.HasPrefix(content, []byte(Header)) {
		return ""
	}
	var manifest struct {
		Udone struct {
			CompilerOptions struct {
				BaseURL string              `json:"baseUrl"`
				Paths   map[string][]string `json:"paths"`
			} `json:"compilerOptions"`
		} `json:"udone"`
	}
	content, err = os.ReadFile(filepath.Join(appDir, "package.json"))
	if err != nil || json.Unmarshal(content, &manifest) != nil {
		return "{}" // whoever reads package.json for its dependencies reports it
	}
	// esbuild would take a relative target from its working directory, which is
	// not always the app.
	base := filepath.Join(appDir, filepath.FromSlash(manifest.Udone.CompilerOptions.BaseURL))
	paths := manifest.Udone.CompilerOptions.Paths
	for _, targets := range paths {
		for i, target := range targets {
			if !filepath.IsAbs(filepath.FromSlash(target)) {
				targets[i] = filepath.ToSlash(filepath.Join(base, filepath.FromSlash(target)))
			}
		}
	}
	// not actionable: strings always marshal
	raw, _ := json.Marshal(map[string]any{"compilerOptions": map[string]any{"paths": paths}})
	return string(raw)
}
