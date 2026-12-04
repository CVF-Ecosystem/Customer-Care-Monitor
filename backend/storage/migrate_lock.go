package storage

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	storageLockDir = ".cvf-storage-locks"
	keyLockTimeout = 5 * time.Second
)

var (
	errUnsafeStoragePath = errors.New("storage: unsafe local path")
	errKeyLock           = errors.New("storage: local key lock unavailable")
)

func localKey(key string) error {
	if err := validKey(key); err != nil {
		return err
	}
	for i, part := range strings.Split(key, "/") {
		if part == "" || part == "." || (i == 0 && strings.EqualFold(part, storageLockDir)) ||
			strings.Contains(part, ":") || !filepath.IsLocal(part) || filepath.Clean(part) != part ||
			// Windows accepts these aliases for ordinary names.
			strings.TrimRight(part, ". ") != part {
			return errUnsafeStoragePath
		}
	}
	return nil
}

type storageRoot struct {
	*os.Root
	path string
	info fs.FileInfo
}

func openStorageRoot(path string, create bool) (*storageRoot, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	// Check the existing ancestor chain before creating anything.
	existing := abs
	for {
		if _, err = os.Lstat(existing); !errors.Is(err, fs.ErrNotExist) {
			break
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			return nil, err
		}
		existing = parent
	}
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(existing)
	if err != nil {
		return nil, err
	}
	if platformKey(resolved) != platformKey(existing) {
		return nil, errUnsafeStoragePath
	}
	if create && existing != abs {
		parent, err := os.OpenRoot(existing)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(existing, abs)
		if err == nil {
			err = parent.MkdirAll(rel, 0o755)
		}
		closeErr := parent.Close()
		if err = errors.Join(err, closeErr); err != nil {
			return nil, err
		}
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return nil, err
	}
	info, err := root.Stat(".")
	if err != nil {
		root.Close()
		return nil, err
	}
	result := &storageRoot{Root: root, path: abs, info: info}
	if err := result.checkRoot(); err != nil {
		root.Close()
		return nil, err
	}
	return result, nil
}

func (r *storageRoot) checkRoot() error {
	resolved, err := filepath.EvalSymlinks(r.path)
	if err != nil || platformKey(resolved) != platformKey(r.path) {
		return errUnsafeStoragePath
	}
	current, err := os.Lstat(r.path)
	if err != nil || !current.IsDir() || !os.SameFile(r.info, current) {
		return errUnsafeStoragePath
	}
	return nil
}

func (r *storageRoot) lock(ctx context.Context, key string) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := localKey(key); err != nil {
		return nil, err
	}
	if err := r.checkRoot(); err != nil {
		return nil, err
	}
	if err := r.Mkdir(storageLockDir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, errors.Join(errKeyLock, err)
	}
	dir, err := r.Lstat(storageLockDir)
	if err != nil || !dir.IsDir() {
		return nil, errKeyLock
	}
	name := filepath.Join(storageLockDir, fmt.Sprintf("%x.lock", sha256.Sum256([]byte(platformKey(key)))))
	if before, err := r.Lstat(name); err == nil && !before.Mode().IsRegular() ||
		err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, errKeyLock
	}
	file, err := r.OpenFile(name, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, errors.Join(errKeyLock, err)
	}
	ok := false
	defer func() {
		if !ok {
			file.Close()
		}
	}()
	identity, err := file.Stat()
	if err != nil || !identity.Mode().IsRegular() {
		return nil, errKeyLock
	}
	deadline, cancel := context.WithTimeout(ctx, keyLockTimeout)
	defer cancel()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		if err := deadline.Err(); err != nil {
			return nil, errors.Join(errKeyLock, err)
		}
		held, err := tryStorageLock(file)
		if err != nil {
			return nil, errors.Join(errKeyLock, err)
		}
		if held {
			break
		}
		select {
		case <-deadline.Done():
			return nil, errors.Join(errKeyLock, deadline.Err())
		case <-tick.C:
		}
	}
	current, err := r.Lstat(name)
	dirNow, dirErr := r.Lstat(storageLockDir)
	if err != nil || dirErr != nil || !current.Mode().IsRegular() ||
		!os.SameFile(identity, current) || !os.SameFile(dir, dirNow) || r.checkRoot() != nil {
		return nil, errKeyLock
	}
	ok = true
	return file, nil // Close releases the OS lock. Keep the lock file linked.
}
