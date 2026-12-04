//go:build windows

package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func platformKey(key string) string { return strings.ToUpper(key) }

const sourceOpenFlags = os.O_RDONLY

func tryStorageLock(file *os.File) (bool, error) {
	volume := filepath.VolumeName(file.Name())
	if len(volume) != 2 || volume[1] != ':' {
		return false, errors.ErrUnsupported
	}
	root, err := windows.UTF16PtrFromString(volume + `\`)
	if err != nil {
		return false, err
	}
	if windows.GetDriveType(root) != windows.DRIVE_FIXED {
		return false, errors.ErrUnsupported
	}
	var offset windows.Overlapped
	err = windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &offset)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return false, nil
	}
	return err == nil, err
}
