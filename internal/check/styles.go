package check

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/tailwind"
)

// styleFeatures finds where the app uses a feature of CSS that d knows: in
// index.html's <style> elements and style attributes, and in its style
// sheets under src. Like build, it leaves out names that start with a dot.
// A sheet Tailwind compiles is read as Tailwind's: its @apply is not CSS's.
func styleFeatures(appDir string, d *baseline.Data) ([]baseline.Use, error) {
	app := os.DirFS(appDir)
	var uses []baseline.Use
	switch page, err := fs.ReadFile(app, "index.html"); {
	case err == nil:
		uses = d.HTMLUses("index.html", page)
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	if _, err := fs.Stat(app, "src"); errors.Is(err, fs.ErrNotExist) {
		return uses, nil
	}
	err := fs.WalkDir(app, "src", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case strings.HasPrefix(entry.Name(), ".") && entry.IsDir():
			return fs.SkipDir
		case strings.HasPrefix(entry.Name(), ".") || entry.IsDir() || path.Ext(name) != ".css":
			return nil
		}
		content, err := fs.ReadFile(app, name)
		if err != nil {
			return err
		}
		usesTailwind, err := tailwind.UsesFile(app, name)
		if err != nil {
			return err
		}
		uses = append(uses, d.CSSUses(name, content, usesTailwind)...)
		return nil
	})
	return uses, err
}
