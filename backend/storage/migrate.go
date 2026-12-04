package storage

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// MigrateStats summarizes one migration pass. The named error counters are
// subsets of Failed. BytesReadLocal includes bytes streamed during upload.
type MigrateStats struct {
	Scanned, AlreadyOK, Copied, Deleted, Failed int
	Conflicts, VerificationFailures             int
	AttestationRequired, SourceChanged          int
	UnsupportedCondition, LockFailures          int
	BytesTotal, BytesToDo                       int64
	BytesReadLocal, BytesReadRemote             int64
}

// MigrateOptions configures a preview or apply pass. For a tenant, localDir
// must name StorageRoot/KeyPrefix and S3 operations use the full tenant key.
type MigrateOptions struct {
	Apply, DeleteLocal      bool
	KeyPrefix, StorageRoot  string
	AttestConditionalCreate bool
}

var (
	errObjectConflict       = errors.New("storage: differing object")
	errSourceChanged        = errors.New("storage: local source changed")
	errAttestationRequired  = errors.New("storage: conditional create requires attestation")
	errUnsupportedCondition = errors.New("storage: conditional create unavailable")
	errConditionNotMet      = errors.New("storage: conditional create found an existing object")
)

const maxConditionalUpload = int64(5 * 1024 * 1024 * 1024)

type conditionalCreator interface {
	PutIfAbsent(context.Context, string, io.Reader, int64, string) error
}

func migrationRoot(localDir string, opts MigrateOptions) (root, scope string, err error) {
	scope = strings.TrimSuffix(opts.KeyPrefix, "/")
	if scope != "" {
		if err = localKey(scope); err != nil || strings.Contains(scope, "/") {
			return "", "", errUnsafeStoragePath
		}
	}
	dir, err := filepath.Abs(localDir)
	if err != nil {
		return "", "", err
	}
	root = opts.StorageRoot
	if root == "" {
		root = dir
		if scope != "" {
			root = filepath.Dir(dir)
		}
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	if platformKey(filepath.Join(root, scope)) != platformKey(dir) {
		return "", "", errUnsafeStoragePath
	}
	return root, scope, nil
}

func (st *MigrateStats) recordFailure(err error) {
	st.Failed++
	switch {
	case errors.Is(err, errObjectConflict):
		st.Conflicts++
	case errors.Is(err, errSourceChanged):
		st.SourceChanged++
	case errors.Is(err, errAttestationRequired):
		st.AttestationRequired++
	case errors.Is(err, errUnsupportedCondition):
		st.UnsupportedCondition++
	case errors.Is(err, errKeyLock):
		st.LockFailures++
	default:
		st.VerificationFailures++
	}
}

// MigrateLocalToRemote verifies exact file bytes, conditionally creates absent
// objects on an attested destination, and removes a source only after rechecking
// its identity and bytes under the ordinary local writer's key lock.
func MigrateLocalToRemote(ctx context.Context, dst Store, localDir string, opts MigrateOptions, progress func(MigrateStats)) (MigrateStats, error) {
	var st MigrateStats
	base, scope, err := migrationRoot(localDir, opts)
	if err != nil {
		return st, err
	}
	root, err := openStorageRoot(base, false)
	if errors.Is(err, fs.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	defer root.Close()

	start := "."
	if scope != "" {
		info, err := root.Lstat(scope)
		if errors.Is(err, fs.ErrNotExist) {
			return st, nil
		}
		if err != nil || !info.IsDir() {
			return st, errUnsafeStoragePath
		}
		start = scope
	}
	pruner := directoryPruner{root: root, scope: start}
	err = fs.WalkDir(root.FS(), start, func(key string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if strings.EqualFold(key, storageLockDir) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		st.Scanned++
		if err := migrateUpFile(ctx, root, dst, key, opts, &st, &pruner); err != nil {
			st.recordFailure(err)
		}
		if progress != nil && st.Scanned%100 == 0 {
			progress(st)
		}
		return ctx.Err()
	})
	if err == nil && ctx.Err() == nil {
		pruner.prune()
	}
	return st, errors.Join(err, ctx.Err())
}

func migrateUpFile(ctx context.Context, root *storageRoot, dst Store, key string, opts MigrateOptions, st *MigrateStats, pruner *directoryPruner) error {
	if err := localKey(key); err != nil {
		return err
	}
	if opts.Apply {
		lock, err := root.lock(ctx, key)
		if err != nil {
			return err
		}
		defer lock.Close()
	}

	parents, err := root.parentIdentities(key)
	if err != nil {
		return err
	}
	info, err := root.Lstat(key)
	if err != nil || !info.Mode().IsRegular() {
		return errUnsafeStoragePath
	}
	st.BytesTotal += info.Size()

	size, err := dst.Stat(ctx, key)
	missing := errors.Is(err, ErrNotFound)
	switch {
	case err == nil && size != info.Size():
		return errObjectConflict
	case err != nil && !missing:
		return err
	case missing:
		st.BytesToDo += info.Size()
		if info.Size() > maxConditionalUpload {
			return errUnsupportedCondition
		}
		if opts.Apply {
			if !opts.AttestConditionalCreate {
				return errAttestationRequired
			}
			if _, ok := dst.(conditionalCreator); !ok {
				return errUnsupportedCondition
			}
		}
	}

	source, err := root.openSource(key, info)
	if err != nil {
		return err
	}
	// Keep the original descriptor open across remote I/O, so its file identity
	// cannot be recycled while a replacement is being compared against it.
	sourceClosed := false
	defer func() {
		if !sourceClosed {
			source.Close()
		}
	}()
	localDigest, err := readDigest(ctx, source, &st.BytesReadLocal, info.Size())
	if err != nil {
		return err
	}
	if !root.sameSource(key, info, parents) {
		return errSourceChanged
	}
	if missing && !opts.Apply {
		sourceClosed = true
		return source.Close()
	}

	created := false
	if missing {
		if _, err := source.Seek(0, io.SeekStart); err != nil {
			return err
		}
		reader := &byteCounter{reader: io.LimitReader(source, info.Size()), count: &st.BytesReadLocal}
		err = dst.(conditionalCreator).PutIfAbsent(ctx, key, reader, info.Size(), guessContentType(key))
		if err != nil && !errors.Is(err, errConditionNotMet) {
			return err
		}
		created = err == nil
	}
	remoteDigest, err := readRemoteDigest(ctx, dst, key, info.Size(), &st.BytesReadRemote)
	if err != nil {
		return err
	}
	if remoteDigest != localDigest {
		return errObjectConflict
	}

	if !root.sameSource(key, info, parents) {
		return errSourceChanged
	}
	if !opts.Apply || !opts.DeleteLocal {
		sourceClosed = true
		if err := source.Close(); err != nil {
			return err
		}
	} else {
		latest, err := root.openSource(key, info)
		if err != nil {
			return errSourceChanged
		}
		digest, readErr := readDigest(ctx, latest, &st.BytesReadLocal, info.Size())
		sourceClosed = true
		closeErr := errors.Join(latest.Close(), source.Close())
		if err := errors.Join(readErr, closeErr); err != nil {
			if !root.sameSource(key, info, parents) {
				return errors.Join(errSourceChanged, err)
			}
			return err
		}
		if digest != localDigest || !root.sameSource(key, info, parents) {
			return errSourceChanged
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := root.Remove(key); err != nil {
			return err
		}
		st.Deleted++
		pruner.add(key, parents)
	}
	if created {
		st.Copied++
	} else {
		st.AlreadyOK++
	}
	return nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

type byteCounter struct {
	reader io.Reader
	count  *int64
}

func (r *byteCounter) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	*r.count += int64(n)
	return n, err
}

func readDigest(ctx context.Context, reader io.Reader, count *int64, expected int64) ([sha256.Size]byte, error) {
	var digest [sha256.Size]byte
	hash := sha256.New()
	// One extra byte detects files or response bodies longer than advertised.
	n, err := io.Copy(hash, io.LimitReader(contextReader{ctx, reader}, expected+1))
	*count += n
	if err != nil {
		return digest, err
	}
	if n != expected {
		return digest, fmt.Errorf("storage: expected %d bytes, read %d", expected, n)
	}
	copy(digest[:], hash.Sum(nil))
	return digest, ctx.Err()
}

func readRemoteDigest(ctx context.Context, dst Store, key string, expected int64, count *int64) ([sha256.Size]byte, error) {
	body, _, size, err := dst.Get(ctx, key)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	if body == nil {
		return [sha256.Size]byte{}, io.ErrUnexpectedEOF
	}
	if size != expected {
		return [sha256.Size]byte{}, errors.Join(errObjectConflict, body.Close())
	}
	digest, err := readDigest(ctx, body, count, expected)
	return digest, errors.Join(err, body.Close())
}

func (root *storageRoot) openSource(key string, expected fs.FileInfo) (*os.File, error) {
	info, err := root.Lstat(key)
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, expected) {
		return nil, errSourceChanged
	}
	f, err := root.OpenFile(key, sourceOpenFlags, 0)
	if err != nil {
		return nil, err
	}
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, expected) {
		f.Close()
		return nil, errSourceChanged
	}
	return f, nil
}

func (root *storageRoot) sameSource(key string, expected fs.FileInfo, parents []fs.FileInfo) bool {
	if !root.sameParents(key, parents) {
		return false
	}
	current, err := root.Lstat(key)
	return err == nil && current.Mode().IsRegular() && os.SameFile(current, expected) &&
		current.Size() == expected.Size() && current.ModTime() == expected.ModTime()
}

func (root *storageRoot) parentIdentities(key string) ([]fs.FileInfo, error) {
	if err := root.checkRoot(); err != nil {
		return nil, err
	}
	parts := strings.Split(key, "/")
	parents := make([]fs.FileInfo, 0, len(parts)-1)
	for i := 1; i < len(parts); i++ {
		info, err := root.Lstat(strings.Join(parts[:i], "/"))
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, errUnsafeStoragePath
		}
		parents = append(parents, info)
	}
	return parents, nil
}

func (root *storageRoot) sameParents(key string, expected []fs.FileInfo) bool {
	parents, err := root.parentIdentities(key)
	if err != nil {
		return false
	}
	if len(parents) != len(expected) {
		return false
	}
	for i, info := range parents {
		if !os.SameFile(info, expected[i]) {
			return false
		}
	}
	return true
}

type directoryPruner struct {
	root  *storageRoot
	scope string
	dirs  map[string][]fs.FileInfo
}

func (p *directoryPruner) add(key string, parents []fs.FileInfo) {
	if p.dirs == nil {
		p.dirs = make(map[string][]fs.FileInfo)
	}
	parent := filepath.ToSlash(filepath.Dir(key))
	for n := len(parents); parent != p.scope && n > 0; n-- {
		p.dirs[parent] = parents[:n]
		parent = filepath.ToSlash(filepath.Dir(parent))
	}
}

func (p *directoryPruner) prune() {
	// Remove only ancestors of files this pass deleted, deepest first.
	maxDepth := 0
	for _, parents := range p.dirs {
		maxDepth = max(maxDepth, len(parents))
	}
	for depth := maxDepth; depth > 0; depth-- {
		for path, parents := range p.dirs {
			if len(parents) == depth && p.root.sameParents(path+"/child", parents) {
				_ = p.root.Remove(path) // a nonempty directory is retained
			}
		}
	}
}

func guessContentType(key string) string {
	switch strings.ToLower(filepath.Ext(key)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".pdf":
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

// MigrateRemoteToLocal preserves the existing reverse size-based copy behavior.
// The full key lock covers the skip decision and any local copy on apply.
func MigrateRemoteToLocal(ctx context.Context, src Store, localDir string, opts MigrateOptions, progress func(MigrateStats)) (MigrateStats, error) {
	var st MigrateStats
	if opts.DeleteLocal || opts.AttestConditionalCreate {
		return st, errors.New("storage: reverse migration cannot delete local files or attest conditional create")
	}
	base, scope, err := migrationRoot(localDir, opts)
	if err != nil {
		return st, err
	}
	var root *storageRoot
	defer func() {
		if root != nil {
			root.Close()
		}
	}()
	listPrefix := scope
	if listPrefix != "" {
		listPrefix += "/"
	}
	err = src.List(ctx, listPrefix, func(key string, size int64) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !strings.HasPrefix(key, listPrefix) {
			return nil
		}
		st.Scanned++
		st.BytesTotal += size
		if err := localKey(key); err != nil {
			st.recordFailure(err)
			return nil
		}
		if root == nil {
			var err error
			root, err = openStorageRoot(base, opts.Apply)
			if !opts.Apply && errors.Is(err, fs.ErrNotExist) {
				st.BytesToDo += size
				return nil
			}
			if err != nil {
				return err
			}
		}
		if err := migrateDownFile(ctx, root, src, key, size, opts.Apply, &st); err != nil {
			st.recordFailure(err)
		}
		if progress != nil && st.Scanned%100 == 0 {
			progress(st)
		}
		return ctx.Err()
	})
	return st, errors.Join(err, ctx.Err())
}

func migrateDownFile(ctx context.Context, root *storageRoot, src Store, key string, size int64, apply bool, st *MigrateStats) error {
	if apply {
		lock, err := root.lock(ctx, key)
		if err != nil {
			return err
		}
		defer lock.Close()
	}
	if _, err := root.parentIdentities(key); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	info, err := root.Lstat(key)
	switch {
	case err == nil && !info.Mode().IsRegular():
		return errUnsafeStoragePath
	case err == nil && info.Size() == size:
		st.AlreadyOK++
		return nil
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return err
	}
	st.BytesToDo += size
	if !apply {
		return nil
	}
	body, _, _, err := src.Get(ctx, key)
	if err != nil {
		return err
	}
	if body == nil {
		return io.ErrUnexpectedEOF
	}
	putErr := root.putLocked(ctx, key, body, size)
	if err := errors.Join(putErr, body.Close()); err != nil {
		return err
	}
	st.Copied++
	return nil
}
