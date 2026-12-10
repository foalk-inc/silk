package editor

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// link makes name a junction to the directory target, an absolute path. Unlike
// a symbolic link, a junction needs neither Developer Mode nor an
// administrator.
func link(target, name string) error {
	if err := os.Mkdir(name, 0o755); err != nil {
		return err
	}
	if err := setMountPoint(name, target); err != nil {
		return errors.Join(fmt.Errorf("link %s to %s: %w", name, target, err), os.Remove(name))
	}
	return nil
}

// setMountPoint turns the empty directory dir into a junction to target.
func setMountPoint(dir, target string) (err error) {
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(path, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, windows.CloseHandle(handle)) }()

	// REPARSE_DATA_BUFFER, for a mount point: the tag, the length of what
	// follows it, then the offset and length in bytes of two NUL-terminated
	// names, and the names themselves.
	substitute := utf16.Encode([]rune(`\??\` + target + "\x00"))
	printed := utf16.Encode([]rune(target + "\x00"))
	names := append(substitute, printed...)
	buffer := binary.LittleEndian.AppendUint32(nil, windows.IO_REPARSE_TAG_MOUNT_POINT)
	for _, field := range []int{
		8 + 2*len(names), 0, // length, reserved
		0, 2 * (len(substitute) - 1),
		2 * len(substitute), 2 * (len(printed) - 1),
	} {
		buffer = binary.LittleEndian.AppendUint16(buffer, uint16(field))
	}
	for _, unit := range names {
		buffer = binary.LittleEndian.AppendUint16(buffer, unit)
	}
	var returned uint32
	return windows.DeviceIoControl(handle, windows.FSCTL_SET_REPARSE_POINT, &buffer[0], uint32(len(buffer)), nil, 0, &returned, nil)
}
