package compat

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Tsconfig is what esbuild is to take as the tsconfig.json of the app at
// appDir: the aliases in package.json, which is all udone reads. The app's
// tsconfig.json is never read; it is what udone writes for the editor.
func Tsconfig(appDir string) string {
	var manifest struct {
		Udone struct {
			CompilerOptions struct {
				BaseURL string              `json:"baseUrl"`
				Paths   map[string][]string `json:"paths"`
			} `json:"compilerOptions"`
		} `json:"udone"`
	}
	content, err := os.ReadFile(filepath.Join(appDir, "package.json"))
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
