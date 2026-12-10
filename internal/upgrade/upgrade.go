// Package upgrade replaces the udone binary with one from a release, checked
// the way the installers check it.
package upgrade

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const repo = "foalk-inc/udone"

// Release is where the files of version, such as 0.2.0, are downloaded from.
// An empty version is the latest release.
func Release(version string) string {
	if version == "" {
		return "https://github.com/" + repo + "/releases/latest/download"
	}
	return "https://github.com/" + repo + "/releases/download/v" + strings.TrimPrefix(version, "v")
}

// Asset is the name of the release's binary for this system.
func Asset() string {
	name := "udone-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

// Options say what to replace with what.
type Options struct {
	Release    string // the URL the release's files are below
	Asset      string // the binary's name in the release
	Executable string // the file to replace
	// GH is the gh command, which also verifies that the release workflow
	// built the binary. Empty skips that, as the installers do without gh.
	GH string
}

// Run replaces o.Executable with the release's binary, and reports whether it
// did: it does not when the file is that binary already. Nothing is replaced
// unless the download matches the release's SHA256SUMS.
func Run(ctx context.Context, o Options) (replaced bool, err error) {
	sums, err := download(ctx, o.Release+"/SHA256SUMS")
	if err != nil {
		return false, err
	}
	want, err := checksum(sums, o.Asset)
	if err != nil {
		return false, err
	}
	// A binary that a previous upgrade moved aside, which Windows would not
	// delete while it ran.
	old := o.Executable + ".old"
	if err := os.Remove(old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	current, err := os.ReadFile(o.Executable)
	if err != nil {
		return false, err
	}
	if sum(current) == want {
		return false, nil
	}
	binary, err := download(ctx, o.Release+"/"+o.Asset)
	if err != nil {
		return false, err
	}
	if got := sum(binary); got != want {
		return false, fmt.Errorf("checksum mismatch for %s: expected %s, got %s", o.Asset, want, got)
	}
	// Beside the executable, so that renaming it into place cannot fail
	// halfway.
	next := o.Executable + ".new"
	if err := os.WriteFile(next, binary, 0o755); err != nil {
		return false, err
	}
	defer func() {
		if !replaced {
			err = errors.Join(err, os.Remove(next))
		}
	}()
	if o.GH != "" {
		if out, err := exec.CommandContext(ctx, o.GH, "attestation", "verify", next, "--repo", repo).CombinedOutput(); err != nil {
			return false, fmt.Errorf("gh attestation verify failed for %s, so it was not installed: %w\n%s", o.Asset, err, bytes.TrimSpace(out))
		}
	}
	// A running program cannot be written over on Windows, but it can be
	// renamed.
	if err := os.Rename(o.Executable, old); err != nil {
		return false, err
	}
	if err := os.Rename(next, o.Executable); err != nil {
		return false, errors.Join(err, os.Rename(old, o.Executable))
	}
	// not actionable: on Windows the old binary is still running; the next
	// upgrade removes it.
	_ = os.Remove(old)
	return true, nil
}

// limit is more than any release file is.
const limit = 256 << 20

func download(ctx context.Context, url string) (body []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

// checksum is the SHA-256 that sums, a SHA256SUMS file, gives for name.
func checksum(sums []byte, name string) (string, error) {
	for line := range strings.Lines(string(sums)) {
		if fields := strings.Fields(line); len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("the release's SHA256SUMS has no entry for %s", name)
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
