package npm

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/semver"
)

// Fetch unpacks the verified packages into pkgDir, once: an existing pkgDir is
// taken to hold them. Archives are kept in cacheDir/tarballs. Packages of types
// are left out, so two versions of one are no conflict.
func (c *Client) Fetch(ctx context.Context, cacheDir, pkgDir string, packages []Package) error {
	packages = slices.DeleteFunc(slices.Clone(packages), types)
	seen := map[string]string{}
	for _, p := range packages {
		if other, ok := seen[p.Name]; ok {
			return fmt.Errorf("only one version per name is supported: %s and %s", other, p.ID)
		}
		seen[p.Name] = p.ID
	}
	return c.unpackAll(ctx, cacheDir, pkgDir, packages)
}

// FetchTypes unpacks the verified packages of types into typesDir, as
// typesDir/@types/<name>, once: an existing typesDir is taken to hold them.
// They are for editors, which read declarations; the browser never loads them.
// Of two versions of one name, the newest is kept.
func (c *Client) FetchTypes(ctx context.Context, cacheDir, typesDir string, packages []Package) error {
	newest := map[string]Package{}
	for _, p := range packages {
		if !types(p) {
			continue
		}
		if old, ok := newest[p.Name]; !ok || semver.Compare("v"+p.Version, "v"+old.Version) > 0 {
			newest[p.Name] = p
		}
	}
	keep := slices.SortedFunc(maps.Values(newest), func(a, b Package) int { return strings.Compare(a.ID, b.ID) })
	return c.unpackAll(ctx, cacheDir, typesDir, keep)
}

// unpackAll unpacks packages into dir, once: an existing dir is taken to hold
// them. It appears all at once.
func (c *Client) unpackAll(ctx context.Context, cacheDir, dir string, packages []Package) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	tarballDir := filepath.Join(cacheDir, "tarballs")
	for _, d := range []string{tarballDir, dir + ".tmp"} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	for _, p := range packages {
		body, err := c.tarball(ctx, tarballDir, p)
		if err != nil {
			return err
		}
		if err := unpack(dir+".tmp", p, body); err != nil {
			return err
		}
		c.log.Debug("fetched", "package", p.ID)
	}
	return os.Rename(dir+".tmp", dir)
}

// types reports whether p is a DefinitelyTyped package, which holds
// declarations only. Imports of types are stripped before the browser sees the
// code, so nothing ever loads one.
func types(p Package) bool {
	return strings.HasPrefix(p.Name, "@types/")
}

// tarball returns p's verified archive, from dir when possible.
func (c *Client) tarball(ctx context.Context, dir string, p Package) ([]byte, error) {
	encoded, ok := strings.CutPrefix(p.Dist.Integrity, "sha512-")
	want, err := base64.StdEncoding.DecodeString(encoded)
	if !ok || err != nil || len(want) != sha512.Size {
		return nil, fmt.Errorf("%s: unsupported integrity %q", p.ID, p.Dist.Integrity)
	}
	file := filepath.Join(dir, hex.EncodeToString(want)+".tgz")
	if body, err := os.ReadFile(file); err == nil && sha512.Sum512(body) == [sha512.Size]byte(want) {
		return body, nil
	}
	body, err := c.get(ctx, p.Dist.Tarball, "application/octet-stream")
	if err != nil {
		return nil, err
	}
	if sum := sha512.Sum512(body); sum != [sha512.Size]byte(want) {
		return nil, fmt.Errorf("%s: integrity mismatch: got sha512-%s, want %q",
			p.ID, base64.StdEncoding.EncodeToString(sum[:]), p.Dist.Integrity)
	}
	return body, os.WriteFile(file, body, 0o644)
}

// unpack writes p's files into dir/<name>.
func unpack(dir string, p Package, body []byte) error {
	if !filepath.IsLocal(p.Name) {
		return fmt.Errorf("unsafe package name %q", p.Name)
	}
	target := filepath.Join(dir, filepath.FromSlash(p.Name))
	zr, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg {
			continue // links and directories are never materialised from the archive
		}
		_, name, _ := strings.Cut(header.Name, "/") // drop the "package/" prefix
		if !filepath.IsLocal(name) {
			return fmt.Errorf("%s: unsafe path %q", p.ID, header.Name)
		}
		file := filepath.Join(target, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return err
		}
	}
}

// Files serves "name@version/path" of packages from the unpacked tree.
func Files(tree fs.FS, packages []Package) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, p := range packages {
			if rest, ok := strings.CutPrefix(r.URL.Path, p.Name+"@"+p.Version+"/"); ok {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				http.ServeFileFS(w, r, tree, p.Name+"/"+rest)
				return
			}
		}
		http.NotFound(w, r)
	})
}
