//go:build linux

package storage

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func platformKey(key string) string { return key }

const sourceOpenFlags = os.O_RDONLY | unix.O_NONBLOCK

func tryStorageLock(file *os.File) (bool, error) {
	var fs unix.Statfs_t
	fd := int(file.Fd())
	if err := unix.Fstatfs(fd, &fs); err != nil {
		return false, err
	}
	// Admit known local Linux filesystems with process-shared flock.
	switch uint32(fs.Type) {
	case 0xef53, 0x58465342, 0x9123683e, 0x794c7630, 0x01021994, 0x2fc12fc1, 0xf2f52010:
		// ext, XFS, Btrfs, overlayfs, tmpfs, ZFS, F2FS
	default:
		return false, errors.ErrUnsupported
	}
	err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EINTR) {
		return false, nil
	}
	return err == nil, err
}
