package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"mime"
	"os"
	"path/filepath"
	"strings"
)

// localStore cất file trên đĩa máy chủ, đúng cách CQA vẫn làm từ trước.
type localStore struct {
	baseDir string
}

// NewLocal dựng store trên đĩa. baseDir rỗng thì dùng đường dẫn mặc định.
func NewLocal(baseDir string) (Store, error) {
	if baseDir == "" {
		baseDir = DefaultBaseDir
	}
	return &localStore{baseDir: filepath.Clean(baseDir)}, nil
}

// DefaultBaseDir là nơi CQA vẫn cất file từ trước.
const DefaultBaseDir = "/var/lib/cqa/files"

func (l *localStore) Kind() string { return "local" }

// path đổi khoá thành đường dẫn tuyệt đối, và khẳng định nó nằm trong baseDir.
func (l *localStore) path(key string) (string, error) {
	if err := localKey(key); err != nil {
		return "", err
	}
	return filepath.Join(l.baseDir, filepath.FromSlash(key)), nil
}

func (l *localStore) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	if err := localKey(key); err != nil {
		return err
	}
	root, err := openStorageRoot(l.baseDir, true)
	if err != nil {
		return err
	}
	defer root.Close()
	lock, err := root.lock(ctx, key)
	if err != nil {
		return err
	}
	defer lock.Close()
	return root.putLocked(ctx, key, r, -1)
}

// putLocked publishes a complete file while its caller holds the key lock.
// A negative expected length preserves ordinary Put's streaming behavior.
func (root *storageRoot) putLocked(ctx context.Context, key string, r io.Reader, expected int64) error {
	parent := filepath.Dir(key)
	if err := root.makeParents(parent); err != nil {
		return err
	}
	parents, err := root.parentIdentities(key)
	if err != nil {
		return err
	}
	if info, err := root.Lstat(key); err == nil && !info.Mode().IsRegular() ||
		err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errUnsafeStoragePath
	}
	tmp := filepath.Join(storageLockDir, "write-"+rand.Text())
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	n, copyErr := io.Copy(f, contextReader{ctx, r})
	if err := errors.Join(copyErr, f.Close(), ctx.Err()); err != nil {
		return err
	}
	if expected >= 0 && n != expected {
		return io.ErrUnexpectedEOF
	}
	if !root.sameParents(key, parents) {
		return errUnsafeStoragePath
	}
	return root.Rename(tmp, key)
}

func (root *storageRoot) makeParents(path string) error {
	if path == "." {
		return root.checkRoot()
	}
	if err := root.makeParents(filepath.Dir(path)); err != nil {
		return err
	}
	if err := root.Mkdir(path, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	info, err := root.Lstat(path)
	if err != nil || !info.IsDir() {
		return errUnsafeStoragePath
	}
	return nil
}

func (l *localStore) Get(ctx context.Context, key string) (io.ReadCloser, string, int64, error) {
	full, err := l.path(key)
	if err != nil {
		return nil, "", 0, err
	}
	f, err := os.Open(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", 0, ErrNotFound
		}
		return nil, "", 0, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, "", 0, err
	}
	ct := mime.TypeByExtension(filepath.Ext(full))
	if ct == "" {
		ct = "application/octet-stream"
	}
	return f, ct, st.Size(), nil
}

func (l *localStore) Exists(ctx context.Context, key string) (bool, error) {
	full, err := l.path(key)
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(full); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (l *localStore) Stat(ctx context.Context, key string) (int64, error) {
	full, err := l.path(key)
	if err != nil {
		return 0, err
	}
	st, err := os.Stat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	return st.Size(), nil
}

func (l *localStore) List(ctx context.Context, prefix string, fn func(key string, size int64) error) error {
	root := l.baseDir
	if prefix != "" {
		prefix = strings.TrimSuffix(prefix, "/")
		if err := localKey(prefix); err != nil {
			return err
		}
		root = filepath.Join(l.baseDir, filepath.FromSlash(prefix))
	}
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil
	}
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if filepath.Dir(p) == l.baseDir && strings.EqualFold(d.Name(), storageLockDir) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		rel, err := filepath.Rel(l.baseDir, p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return fn(filepath.ToSlash(rel), info.Size())
	})
}

func (l *localStore) Delete(ctx context.Context, key string) error {
	if err := localKey(key); err != nil {
		return err
	}
	root, err := openStorageRoot(l.baseDir, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()
	lock, err := root.lock(ctx, key)
	if err != nil {
		return err
	}
	defer lock.Close()
	if _, err := root.parentIdentities(key); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := root.Remove(key); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// BaseDir cho biết thư mục gốc, lệnh chuyển file cần để đi quét đĩa.
func (l *localStore) BaseDir() string { return l.baseDir }
