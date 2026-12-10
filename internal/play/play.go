// Package play builds browser-ready srcdoc HTML and inspector metadata for
// the udone playground without touching the filesystem.
package play

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/jsx"
)

// DefaultCDN is the package CDN used when Request.CDN is empty.
const DefaultCDN = "https://cdn.jsdelivr.net/npm/"

//go:embed importmaps/*.json
var embeddedImportMaps embed.FS

// Request describes a playground build.
type Request struct {
	Framework   string            `json:"framework"`
	Entry       string            `json:"entry,omitempty"`
	Files       map[string]string `json:"files"`
	Precompiled map[string]string `json:"precompiled,omitempty"`
	CDN         string            `json:"cdn,omitempty"`
}

// Response is the result of Build.
type Response struct {
	OK        bool              `json:"ok"`
	HTML      string            `json:"html,omitempty"`
	Compiled  map[string]string `json:"compiled,omitempty"`
	ImportMap string            `json:"importMap,omitempty"`
	Error     string            `json:"error,omitempty"`
}

var (
	relativeImport = regexp.MustCompile(`(\bfrom\s*|\bimport\s*\(?\s*)["'](\.\.?/[^"']*)["']`)
	wrapperCJSPath = regexp.MustCompile(`from "(?:\.\./)+cjs\.js"`)
	endScriptTag   = regexp.MustCompile(`(?i)</script`)
	endStyleTag    = regexp.MustCompile(`(?i)</style`)
)

// Build compiles the playground files and assembles a self-contained srcdoc HTML
// document using the embedded import map for the chosen framework.
func Build(ctx context.Context, req Request) Response {
	if err := ctx.Err(); err != nil {
		return fail(err.Error())
	}
	rec, err := loadRecord(req.Framework)
	if err != nil {
		return fail(err.Error())
	}
	files, err := normalizeFiles(req.Files)
	if err != nil {
		return fail(err.Error())
	}
	entry := req.Entry
	if entry == "" {
		entry = "main.tsx"
	}
	entry, err = normalizePath(entry)
	if err != nil {
		return fail(fmt.Sprintf("invalid entry %q: %v", req.Entry, err))
	}
	if _, ok := files[entry]; !ok {
		return fail(fmt.Sprintf("entry file %q not found", entry))
	}
	if path.Ext(entry) == ".css" {
		return fail(fmt.Sprintf("entry file %q must be a JavaScript or TypeScript module", entry))
	}

	cdn := req.CDN
	if cdn == "" {
		cdn = DefaultCDN
	}
	if !strings.HasSuffix(cdn, "/") {
		cdn += "/"
	}

	precompiled, err := normalizePrecompiled(req.Precompiled)
	if err != nil {
		return fail(err.Error())
	}

	m, nodeEnv := selectMap(rec, req.Framework)
	names := slices.Sorted(maps.Keys(files))

	compiled := make(map[string]string)
	var cssFiles []string
	var jsFiles []string

	for _, name := range names {
		src := files[name]
		ext := path.Ext(name)
		switch {
		case ext == ".css":
			cssFiles = append(cssFiles, name)
		case ext == ".js" || ext == ".mjs":
			compiled[name] = src
			jsFiles = append(jsFiles, name)
		case importmap.Compiled(ext):
			out, err := compileFile(ctx, req.Framework, name, src, precompiled)
			if err != nil {
				return fail(fmt.Sprintf("%s: %v", name, err))
			}
			compiled[name] = out
			jsFiles = append(jsFiles, name)
		default:
			return fail(fmt.Sprintf("%s: unsupported file extension %q", name, ext))
		}
	}

	for _, name := range jsFiles {
		rewritten, err := rewriteRelativeImports(name, compiled[name], files)
		if err != nil {
			return fail(err.Error())
		}
		compiled[name] = rewritten
	}

	execMapJSON, err := buildExecutableImportMap(m, cdn, nodeEnv, compiled, jsFiles, cssFiles)
	if err != nil {
		return fail(err.Error())
	}
	displayMapJSON, err := buildDisplayImportMap(m, cdn, nodeEnv)
	if err != nil {
		return fail(err.Error())
	}

	doc := buildHTML(m, cdn, nodeEnv, entry, files, cssFiles, execMapJSON)
	return Response{
		OK:        true,
		HTML:      doc,
		Compiled:  compiled,
		ImportMap: displayMapJSON,
	}
}

func fail(msg string) Response {
	return Response{OK: false, Error: msg}
}

func loadRecord(framework string) (importmap.Record, error) {
	switch framework {
	case "react", "preact", "solid":
	default:
		return importmap.Record{}, fmt.Errorf("unknown framework %q (expected react, preact, or solid)", framework)
	}
	data, err := embeddedImportMaps.ReadFile("importmaps/" + framework + ".json")
	if err != nil {
		return importmap.Record{}, fmt.Errorf("load importmap for %s: %w", framework, err)
	}
	var rec importmap.Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return importmap.Record{}, fmt.Errorf("parse importmap for %s: %w", framework, err)
	}
	return rec, nil
}

func selectMap(rec importmap.Record, framework string) (*importmap.Map, string) {
	if framework == "solid" {
		return &rec.Production, "production"
	}
	return &rec.Map, "development"
}

func compileFile(ctx context.Context, framework, name, src string, precompiled map[string]string) (string, error) {
	ext := path.Ext(name)
	switch framework {
	case "react", "preact":
		c := jsx.Compiler{ImportSource: framework, Production: false}
		return c.Compile(ctx, path.Base(name), []byte(src))
	case "solid":
		if ext == ".ts" {
			c := jsx.Compiler{Production: false}
			return c.Compile(ctx, path.Base(name), []byte(src))
		}
		pre, ok := precompiled[name]
		if !ok {
			return "", fmt.Errorf("missing precompiled Solid output for %s", name)
		}
		tsName := strings.TrimSuffix(path.Base(name), ext) + ".ts"
		c := jsx.Compiler{Production: false}
		return c.Compile(ctx, tsName, []byte(pre))
	default:
		return "", fmt.Errorf("unknown framework %q", framework)
	}
}

func normalizeFiles(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("no files provided")
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		norm, err := normalizePath(k)
		if err != nil {
			return nil, fmt.Errorf("invalid file path %q: %w", k, err)
		}
		if _, exists := out[norm]; exists {
			return nil, fmt.Errorf("duplicate file path %q", norm)
		}
		out[norm] = v
	}
	return out, nil
}

func normalizePrecompiled(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		norm, err := normalizePath(k)
		if err != nil {
			return nil, fmt.Errorf("invalid precompiled path %q: %w", k, err)
		}
		out[norm] = v
	}
	return out, nil
}

func normalizePath(p string) (string, error) {
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.TrimLeft(p, "/")
	cleaned := path.Clean(p)
	if cleaned == "." || cleaned == "" || strings.HasPrefix(cleaned, "../") || cleaned == ".." {
		return "", fmt.Errorf("path must stay inside the playground")
	}
	return cleaned, nil
}

func rewriteRelativeImports(name, code string, files map[string]string) (string, error) {
	dir := path.Dir(name)
	var resolveErr error
	rewritten := relativeImport.ReplaceAllStringFunc(code, func(match string) string {
		if resolveErr != nil {
			return match
		}
		m := relativeImport.FindStringSubmatch(match)
		prefix, spec := m[1], m[2]
		target := path.Clean(path.Join(dir, spec))
		if target == ".." || strings.HasPrefix(target, "../") {
			resolveErr = fmt.Errorf("%s: cannot import %q outside playground", name, spec)
			return match
		}
		resolved, ok := resolveFile(target, files)
		if !ok {
			resolveErr = fmt.Errorf("%s: cannot find %q", name, spec)
			return match
		}
		return prefix + `"@play/` + resolved + `"`
	})
	if resolveErr != nil {
		return "", resolveErr
	}
	return rewritten, nil
}

func resolveFile(target string, files map[string]string) (string, bool) {
	if _, ok := files[target]; ok {
		return target, true
	}
	ext := path.Ext(target)
	if ext == "" {
		for _, tryExt := range []string{".tsx", ".ts", ".jsx", ".js"} {
			if _, ok := files[target+tryExt]; ok {
				return target + tryExt, true
			}
		}
	}
	if ext == ".js" {
		stem := strings.TrimSuffix(target, ext)
		for _, tryExt := range []string{".tsx", ".ts", ".jsx"} {
			if _, ok := files[stem+tryExt]; ok {
				return stem + tryExt, true
			}
		}
	}
	return "", false
}

func buildExecutableImportMap(m *importmap.Map, cdn, nodeEnv string, compiled map[string]string, jsFiles, cssFiles []string) (string, error) {
	imports := make(map[string]string)
	integrity := make(map[string]string)

	for spec, file := range m.Imports {
		imports[spec] = cdn + file
	}
	for written, file := range m.Redirects {
		imports[cdn+written] = cdn + file
	}
	for file, hash := range m.Integrity {
		integrity[cdn+file] = hash
	}

	if len(m.CommonJS) > 0 {
		loaderCode, err := m.Loader(cdn, nodeEnv)
		if err != nil {
			return "", err
		}
		imports["@udone/cjs.js"] = dataURL(loaderCode)
		for _, spec := range m.CommonJS {
			wrapperCode, ok := m.Wrapper(spec)
			if !ok {
				continue
			}
			wrapperCode = wrapperCJSPath.ReplaceAllString(wrapperCode, `from "@udone/cjs.js"`)
			imports[spec] = dataURL(wrapperCode)
		}
	}

	for spec, barrel := range m.Barrels {
		imports[spec] = dataURL(barrel.Module)
	}

	for _, name := range jsFiles {
		imports["@play/"+name] = dataURL(compiled[name])
	}
	for _, name := range cssFiles {
		imports["@play/"+name] = dataURL("")
	}

	b, err := json.Marshal(map[string]any{
		"imports":   imports,
		"integrity": integrity,
	})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func buildDisplayImportMap(m *importmap.Map, cdn, nodeEnv string) (string, error) {
	imports := make(map[string]string)
	integrity := make(map[string]string)

	for spec, file := range m.Imports {
		imports[spec] = cdn + file
	}
	for _, spec := range m.CommonJS {
		imports[spec] = "/@udone/" + importmap.WrapperPath(spec)
	}
	for spec := range m.Barrels {
		imports[spec] = "/@udone/" + importmap.BarrelPath(spec)
	}
	for written, file := range m.Redirects {
		imports[cdn+written] = cdn + file
	}
	for file, hash := range m.Integrity {
		integrity[cdn+file] = hash
	}

	payload := map[string]any{
		"imports":   imports,
		"integrity": integrity,
	}
	if m.Process {
		payload["process"] = map[string]any{"env": map[string]string{"NODE_ENV": nodeEnv}}
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func buildHTML(m *importmap.Map, cdn, nodeEnv, entry string, files map[string]string, cssFiles []string, execMapJSON string) string {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	for _, name := range cssFiles {
		b.WriteString(`<style data-file="` + html.EscapeString(name) + `">`)
		b.WriteString(endStyleTag.ReplaceAllString(files[name], `<\/style`))
		b.WriteString("</style>\n")
	}
	if m.Process {
		b.WriteString(`<script>globalThis.process = { env: { NODE_ENV: "` + html.EscapeString(nodeEnv) + `" } };</script>` + "\n")
	}
	b.WriteString(`<script type="importmap">`)
	b.WriteString(endScriptTag.ReplaceAllString(execMapJSON, `<\/script`))
	b.WriteString("</script>\n")
	for _, file := range m.Preload {
		b.WriteString(`<link rel="modulepreload" href="` + html.EscapeString(cdn+file) + `"`)
		if hash := m.Integrity[file]; hash != "" {
			b.WriteString(` integrity="` + html.EscapeString(hash) + `"`)
		}
		b.WriteString(">\n")
	}
	b.WriteString(bridgeScript)
	b.WriteString("</head>\n<body>\n<div id=\"root\"></div>\n<script type=\"module\">\n")
	entryJSON, _ := json.Marshal("@play/" + entry)
	b.WriteString(`import(` + string(entryJSON) + `).then(() => parent.postMessage({ source: "udone-play", type: "ready" }, "*")).catch((err) => parent.postMessage({ source: "udone-play", type: "error", message: String((err && err.stack) || err) }, "*"));`)
	b.WriteString("\n</script>\n</body>\n</html>\n")
	return b.String()
}

func dataURL(js string) string {
	return "data:text/javascript;base64," + base64.StdEncoding.EncodeToString([]byte(js))
}

const bridgeScript = `<script>
(() => {
  const post = (payload) => {
    try { parent.postMessage({ source: "udone-play", ...payload }, "*"); } catch {}
  };
  const format = (v) => {
    if (typeof v === "string") return v;
    if (v instanceof Error) return v.stack || v.message || String(v);
    try { return JSON.stringify(v); } catch { return String(v); }
  };
  for (const level of ["log", "info", "warn", "error"]) {
    const orig = console[level].bind(console);
    console[level] = (...args) => {
      post({ type: "console", level, args: args.map(format) });
      return orig(...args);
    };
  }
  window.addEventListener("error", (e) => {
    post({ type: "error", message: String((e.error && e.error.stack) || e.message || e) });
  });
  window.addEventListener("unhandledrejection", (e) => {
    post({ type: "error", message: String((e.reason && e.reason.stack) || e.reason || "Unhandled rejection") });
  });
})();
</script>
`
