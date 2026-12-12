package check

import (
	"errors"
	"io/fs"
	"os"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/tailwind"
)

// styleFeatures finds where the app uses a feature of CSS that d knows: in
// index.html's <style> elements and style attributes, and in its style
// sheets under src. Like build, it leaves out names that start with a dot.
// A sheet Tailwind compiles (or a local partial it @imports) is read as
// Tailwind's: its @apply is not CSS's.
func styleFeatures(appDir string, d *baseline.Data) ([]baseline.Use, error) {
	app := os.DirFS(appDir)
	var uses []baseline.Use
	switch page, err := fs.ReadFile(app, "index.html"); {
	case err == nil:
		uses = d.HTMLUses("index.html", page)
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	tracked, err := tailwind.TrackedSheets(app)
	if err != nil {
		return nil, err
	}
	err = tailwind.WalkSheets(app, func(name string) error {
		content, err := fs.ReadFile(app, name)
		if err != nil {
			return err
		}
		uses = append(uses, d.CSSUses(name, content, tracked[name])...)
		return nil
	})
	return uses, err
}
