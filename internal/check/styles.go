package check

import (
	"io/fs"
	"os"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/tailwind"
)

// styleFeatures finds where the app's style sheets under src use a feature
// of CSS that d knows. Like build, it leaves out names that start with a dot.
// A sheet Tailwind compiles (or a local partial it @imports) is read as
// Tailwind's: its @apply is not CSS's.
func styleFeatures(appDir string, d *baseline.Data) ([]baseline.Use, error) {
	app := os.DirFS(appDir)
	tracked, err := tailwind.TrackedSheets(app)
	if err != nil {
		return nil, err
	}
	var uses []baseline.Use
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
