//go:build !linux && !windows

package storage

import (
	"errors"
	"os"
)

func platformKey(key string) string { return key }

const sourceOpenFlags = os.O_RDONLY

func tryStorageLock(*os.File) (bool, error) { return false, errors.ErrUnsupported }
