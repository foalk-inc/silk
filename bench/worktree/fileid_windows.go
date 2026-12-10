package main

import (
	"syscall"
)

// fileID names the file a path leads to, so that hard links count once.
func fileID(path string) (id [3]uint64, ok bool) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return id, false
	}
	h, err := syscall.CreateFile(p, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return id, false
	}
	defer syscall.CloseHandle(h) //nolint:errcheck // not actionable: a handle opened for reading attributes
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &info); err != nil {
		return id, false
	}
	return [3]uint64{uint64(info.VolumeSerialNumber), uint64(info.FileIndexHigh), uint64(info.FileIndexLow)}, true
}
