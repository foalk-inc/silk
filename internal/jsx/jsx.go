// Package jsx compiles TSX with esbuild alone, for frameworks whose JSX needs
// no compiler of its own, such as React and Preact.
package jsx

import (
	"context"
	"errors"

	"github.com/evanw/esbuild/pkg/api"
)

// Compiler compiles TSX to browser JavaScript.
type Compiler struct {
	// ImportSource is the package whose jsx-runtime the automatic JSX
	// transform imports, such as "react" or "preact". Empty keeps esbuild's
	// classic transform, which calls React.createElement in scope.
	ImportSource string
}

// Compile compiles source, named name in messages. The development runtime
// is used, as the Solid compiler does with its own output.
func (c Compiler) Compile(ctx context.Context, name string, source []byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	options := api.TransformOptions{
		Loader: api.LoaderTSX, Format: api.FormatDefault, Sourcefile: name,
	}
	if c.ImportSource != "" {
		options.JSX = api.JSXAutomatic
		options.JSXImportSource = c.ImportSource
		options.JSXDev = true
	}
	result := api.Transform(string(source), options)
	if len(result.Errors) > 0 {
		return "", errors.New(result.Errors[0].Text)
	}
	return string(result.Code), nil
}
