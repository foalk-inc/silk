package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/foalk-inc/udone/internal/appenv"
	"github.com/foalk-inc/udone/internal/upgrade"
)

// udonelsName is udonels' file name on this system.
func udonelsName() string {
	if runtime.GOOS == "windows" {
		return "udonels.exe"
	}
	return "udonels"
}

// udonels finds udonels, which checks types: UDONELS names it, or else it is
// beside this udone, where udone downloads it the first time, from its own
// release and checked against its SHA256SUMS, so that an editor finds it on
// the PATH too; or, where udone cannot write, in the cache. So udone stays
// small for whoever never checks a type.
func udonels(ctx context.Context, cacheDir string) (string, error) {
	if name := os.Getenv("UDONELS"); name != "" {
		return name, nil
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	beside := filepath.Join(filepath.Dir(self), udonelsName())
	if _, err := os.Stat(beside); err == nil {
		return beside, nil
	}
	if version == "dev" {
		return "", errors.New("this udone was built from source: build udonels beside it (go build ./cmd/udonels), or name it in UDONELS")
	}
	cached := filepath.Join(cacheDir, "udonels", version, udonelsName())
	if _, err := os.Stat(cached); err == nil {
		return cached, nil
	}
	fmt.Fprintf(os.Stderr, "downloading udonels %s, which checks types, beside udone (once)\n", version)
	release, asset := upgrade.Release(version), upgrade.Asset("udonels")
	if err := upgrade.Fetch(ctx, release, asset, beside); err == nil {
		return beside, nil
	}
	if err := upgrade.Fetch(ctx, release, asset, cached); err != nil {
		return "", fmt.Errorf("udonels: %w", err)
	}
	return cached, nil
}

// runUdonels runs udonels check on env, writing what it prints to stdout and
// stderr. found is whether it found anything to fix.
func runUdonels(ctx context.Context, cacheDir string, env appenv.Env, args []string, stdout, stderr io.Writer) (found bool, err error) {
	name, err := udonels(ctx, cacheDir)
	if err != nil {
		return false, err
	}
	var in bytes.Buffer
	if err := appenv.Write(&in, env); err != nil {
		return false, err
	}
	cmd := exec.CommandContext(ctx, name, append([]string{"check", "-env", "-"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &in, stdout, stderr
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return false, nil
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return true, nil
	case errors.As(err, &exit):
		return false, errUdonelsFailed // it has said why
	}
	return false, fmt.Errorf("udonels: %w", err)
}

// errUdonelsFailed is that udonels failed and has said why on its stderr.
var errUdonelsFailed = errors.New("udonels failed")

// checkLines runs udonels check on env for dev, returning the lines it prints.
func checkLines(ctx context.Context, cacheDir string, env appenv.Env) ([]string, error) {
	var out, errOut strings.Builder
	_, err := runUdonels(ctx, cacheDir, env, nil, &out, &errOut)
	if errors.Is(err, errUdonelsFailed) {
		return nil, errors.New(strings.TrimSpace(errOut.String()))
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	for line := range strings.Lines(out.String()) {
		lines = append(lines, strings.TrimRight(line, "\r\n"))
	}
	return lines, nil
}
