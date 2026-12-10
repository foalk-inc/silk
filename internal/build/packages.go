package build

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
)

// hostPackages writes every package file of made, minified, below
// @udone/npm/<hash>/ in outDir, with the same "name@version/path" layout as
// the CDN, so that the page loads its packages from its own origin. Each
// file is read from the unpacked tree in pkgDir and must have the hash the
// record gives it, the hash of the file as published; the map it returns
// holds the hashes of the files as written instead.
//
// hash is of every file written, so the directory's URL changes whenever a
// file does, and a host can keep them all for good, like the app's scripts.
// A package's relative imports still find their files.
//
// Minifying keeps what esbuild calls legal comments, such as React's
// @license header. Files that are not JavaScript are copied as they are.
func hostPackages(outDir, pkgDir string, made *importmap.Map) (dir string, hosted *importmap.Map, err error) {
	files := slices.Sorted(maps.Keys(made.Integrity))
	codes := make(map[string][]byte, len(files))
	whole := sha256.New()
	for _, file := range files {
		source, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(importmap.TreePath(file))))
		if err != nil {
			return "", nil, fmt.Errorf("package file %s: %w", file, err)
		}
		if integrity(source) != made.Integrity[file] {
			return "", nil, fmt.Errorf("%s in the cache does not match js.importmap.json; delete %s and build again", file, pkgDir)
		}
		_, commonJS := made.Requires[file]
		code, err := minifyPackage(file, source, commonJS)
		if err != nil {
			return "", nil, err
		}
		codes[file] = code
		fmt.Fprintf(whole, "%s\x00%d\x00", file, len(code))
		whole.Write(code)
	}
	dir = udone + "/npm/" + hex.EncodeToString(whole.Sum(nil)[:4]) + "/"
	hosted = clonedMap(made)
	for _, file := range files {
		hosted.Integrity[file] = integrity(codes[file])
		if err := writeFile(outDir, dir+file, string(codes[file])); err != nil {
			return "", nil, err
		}
	}
	return dir, hosted, nil
}

// minifyPackage minifies a package file, as an ES module or, for the loader
// to run, as the body of a CommonJS function. Both builds set
// process.env.NODE_ENV to "production", as the page does.
func minifyPackage(file string, source []byte, commonJS bool) ([]byte, error) {
	switch path.Ext(file) {
	case ".js", ".mjs", ".cjs":
	default:
		return source, nil
	}
	format := api.FormatESModule
	if commonJS {
		format = api.FormatCommonJS
	}
	result := api.Transform(string(source), api.TransformOptions{
		Loader: api.LoaderJS, Format: format, Sourcefile: file,
		Charset:          api.CharsetUTF8,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true,
		LegalComments: api.LegalCommentsInline,
		Define:        map[string]string{"process.env.NODE_ENV": `"production"`},
		LogLevel:      api.LogLevelSilent,
	})
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("minifying %s: %s", file, result.Errors[0].Text)
	}
	return result.Code, nil
}

// integrity is the Subresource Integrity hash of content, as the record
// writes it.
func integrity(content []byte) string {
	sum := sha512.Sum384(content)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

// clonedMap copies made with its own Integrity, which hostPackages rewrites.
func clonedMap(made *importmap.Map) *importmap.Map {
	c := *made
	c.Integrity = maps.Clone(made.Integrity)
	return &c
}
