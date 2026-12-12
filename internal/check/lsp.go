package check

import (
	"context"
	"errors"
	"io"
	"path/filepath"

	"github.com/foalk-inc/udone/internal/tsgo/bundled"
	"github.com/foalk-inc/udone/internal/tsgo/lsp"
)

// Serve runs TypeScript's language server for the app over in and out, as an
// editor starts it, until ctx is done or the editor ends it. It sees the app
// as Check does: the packages in the lock's tree, as the app's node_modules,
// and udone's options in place of the app's tsconfig.json, so the app needs
// no file for it. logs gets the server's own log.
func Serve(ctx context.Context, c Config, in io.Reader, out, logs io.Writer) error {
	app := filepath.ToSlash(c.AppDir)
	// The server looks for tsconfig.json; udone's stands in for the app's,
	// whose aliases it holds.
	fs, err := appFS(c, app, "tsconfig.json")
	if err != nil {
		return err
	}
	s := lsp.NewServer(&lsp.ServerOptions{
		In:                 lsp.ToReader(in),
		Out:                lsp.ToWriter(out),
		Err:                logs,
		Cwd:                app,
		FS:                 fs,
		DefaultLibraryPath: bundled.LibPath(),
		// No TypingsLocation and no NpmInstall: types come from the lock's
		// packages, never from npm at the editor's request.
	})
	err = s.Run(ctx)
	// At the editor's exit the server stops its own work, as a cancellation;
	// so does the end of the editor's input. Neither is a failure.
	if ctx.Err() == nil && (errors.Is(err, context.Canceled) || errors.Is(err, io.EOF)) {
		return nil
	}
	return err
}
