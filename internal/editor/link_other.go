//go:build !windows

package editor

import "os"

// link makes name a symbolic link to the directory target.
func link(target, name string) error {
	return os.Symlink(target, name)
}
