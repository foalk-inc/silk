package check

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/foalk-inc/udone/internal/tsgo/vfs"
)

// overlay is the file system the compiler sees: the real one, but with the
// app's node_modules served from the package tree, and with files that exist
// only in memory. It writes nothing.
type overlay struct {
	vfs.FS
	app, tree string
	files     map[string]string // by path
}

var _ vfs.FS = (*overlay)(nil)

var errReadOnly = errors.New("udone check writes nothing")

// real is the path that path stands for.
func (o *overlay) real(path string) string {
	prefix := o.app + "/node_modules"
	if o.same(path, prefix) {
		return o.tree
	}
	if len(path) > len(prefix) && path[len(prefix)] == '/' && o.same(path[:len(prefix)], prefix) {
		return o.tree + path[len(prefix):]
	}
	return path
}

func (o *overlay) same(a, b string) bool {
	if o.UseCaseSensitiveFileNames() {
		return a == b
	}
	return strings.EqualFold(a, b)
}

func (o *overlay) memory(path string) (string, bool) {
	for name, content := range o.files {
		if o.same(name, path) {
			return content, true
		}
	}
	return "", false
}

func (o *overlay) FileExists(path string) bool {
	if _, ok := o.memory(path); ok {
		return true
	}
	return o.FS.FileExists(o.real(path))
}

func (o *overlay) ReadFile(path string) (string, bool) {
	if content, ok := o.memory(path); ok {
		return content, true
	}
	return o.FS.ReadFile(o.real(path))
}

func (o *overlay) DirectoryExists(path string) bool { return o.FS.DirectoryExists(o.real(path)) }

func (o *overlay) GetAccessibleEntries(path string) vfs.Entries {
	entries := o.FS.GetAccessibleEntries(o.real(path))
	if o.same(path, o.app) && !slices.Contains(entries.Directories, "node_modules") {
		entries.Directories = append(entries.Directories, "node_modules")
	}
	return entries
}

func (o *overlay) Stat(path string) vfs.FileInfo { return o.FS.Stat(o.real(path)) }

func (o *overlay) WalkDir(root string, walkFn vfs.WalkDirFunc) error {
	return o.FS.WalkDir(o.real(root), walkFn)
}

// Realpath keeps a path below the app's node_modules there, so that a
// package's own imports are looked up in the app's node_modules too: the
// package tree has none above it.
func (o *overlay) Realpath(path string) string {
	if real := o.real(path); real != path {
		return path
	}
	return o.FS.Realpath(path)
}

func (o *overlay) WriteFile(string, string) error             { return errReadOnly }
func (o *overlay) AppendFile(string, string) error            { return errReadOnly }
func (o *overlay) Remove(string) error                        { return errReadOnly }
func (o *overlay) Chtimes(string, time.Time, time.Time) error { return errReadOnly }
