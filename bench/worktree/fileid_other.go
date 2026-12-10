//go:build !windows

package main

import "syscall"

// fileID names the file a path leads to, so that hard links count once.
func fileID(path string) (id [3]uint64, ok bool) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return id, false
	}
	return [3]uint64{uint64(st.Dev), uint64(st.Ino), 0}, true //nolint:unconvert // the types differ by platform
}
