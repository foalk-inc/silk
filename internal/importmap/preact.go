package importmap

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// PreactCompatPlugin is the plugin that runs code written for React on Preact:
// react and react-dom, with their subpaths, resolve to preact/compat. The
// record maps them there, so the browser needs no alias either.
const PreactCompatPlugin = "preact-compat"

// compatFilter matches what preact/compat stands in for. With-selector is not
// among them: preact/compat has no useSyncExternalStoreWithSelector.
const compatFilter = `^(react|react-dom)(/.*)?$|^use-sync-external-store/shim(/index\.js)?$`

var compatSpecifier = regexp.MustCompile(compatFilter)

// Provided reports whether a plugin of plugins provides specifier, so that its
// package need not be declared.
func Provided(plugins []string, specifier string) bool {
	for _, plugin := range plugins {
		if plugin == PreactCompatPlugin && compatSpecifier.MatchString(specifier) {
			return true
		}
	}
	return false
}

// preactCompat is what preact/compat calls specifier: react-dom/client is
// preact/compat/client, react/jsx-runtime is preact/compat/jsx-runtime.
func preactCompat(specifier string) string {
	if strings.HasPrefix(specifier, "use-sync-external-store/") {
		return "preact/compat"
	}
	_, subpath, _ := strings.Cut(specifier, "/")
	if subpath == "" {
		return "preact/compat"
	}
	return "preact/compat/" + subpath
}

// Aliased is the specifier that the plugins of plugins load in place of
// specifier, or specifier itself.
func Aliased(plugins []string, specifier string) string {
	if Provided(plugins, specifier) {
		return preactCompat(specifier)
	}
	return specifier
}

// toPreactCompat resolves what preact/compat stands in for as preact/compat.
func toPreactCompat(b api.PluginBuild) func(api.OnResolveArgs) (api.OnResolveResult, error) {
	return func(args api.OnResolveArgs) (api.OnResolveResult, error) {
		target := preactCompat(args.Path)
		result := b.Resolve(target, api.ResolveOptions{
			Importer: args.Importer, ResolveDir: args.ResolveDir, Kind: args.Kind,
		})
		if len(result.Errors) > 0 {
			return api.OnResolveResult{}, fmt.Errorf("%q: with the %s plugin it is %q, which cannot be resolved: %s",
				args.Path, PreactCompatPlugin, target, result.Errors[0].Text)
		}
		return api.OnResolveResult{Path: result.Path, External: result.External, Namespace: result.Namespace}, nil
	}
}
