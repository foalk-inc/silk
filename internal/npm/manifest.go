package npm

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Manifest is the part of package.json that udone reads.
type Manifest struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Udone           struct {
		Plugins []string `json:"plugins"` // sorted by ParseManifest
		// Tsconfig turns on the tsconfig.json that udone writes for the
		// editor, so that it finds the types with no node_modules.
		Tsconfig bool `json:"tsconfig"`
		// CompilerOptions are TypeScript's, for the editor: they go into the
		// tsconfig.json that udone writes, over its own.
		CompilerOptions map[string]json.RawMessage `json:"compilerOptions"`
	} `json:"udone"`
}

// ParseManifest reads package.json content.
func ParseManifest(content []byte) (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(content, &m); err != nil {
		return m, fmt.Errorf("package.json: %w", err)
	}
	slices.Sort(m.Udone.Plugins)
	return m, nil
}

// Reqs lists every dependency as "name@range", sorted.
func (m Manifest) Reqs() []string {
	var reqs []string
	for _, deps := range []map[string]string{m.Dependencies, m.DevDependencies} {
		for name, version := range deps {
			reqs = append(reqs, name+"@"+version)
		}
	}
	slices.Sort(reqs)
	return reqs
}

// Declares reports whether name is a dependency of either kind.
func (m Manifest) Declares(name string) bool {
	_, dependency := m.Dependencies[name]
	_, dev := m.DevDependencies[name]
	return dependency || dev
}
