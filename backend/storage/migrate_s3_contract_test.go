package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// migrationStore isolates storage-unit behavior without a listener. The CLI
// fixture separately exercises conditional writes through the S3 SDK.
type migrationStore struct {
	*memStore
	puts   int
	putErr error
	read   func() (io.ReadCloser, int64)
}

func newMigrationStore() *migrationStore { return &migrationStore{memStore: newMemStore("s3")} }

func (m *migrationStore) PutIfAbsent(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	m.puts++
	if m.putErr != nil {
		return m.putErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.files[key]; exists {
		return errConditionNotMet
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	m.files[key] = b
	return nil
}

func (m *migrationStore) Get(ctx context.Context, key string) (io.ReadCloser, string, int64, error) {
	if m.read == nil {
		return m.memStore.Get(ctx, key)
	}
	body, size := m.read()
	return body, "application/octet-stream", size, nil
}

type faultyBody struct {
	io.Reader
	closeErr error
}

func (b faultyBody) Close() error { return b.closeErr }

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestR165F04StorageVerificationFaults(t *testing.T) {
	ctx := context.Background()
	const tenant, key, content = "tenant-a", "tenant-a/chat/file", "original"
	up := MigrateOptions{Apply: true, DeleteLocal: true, AttestConditionalCreate: true, KeyPrefix: tenant}
	assertLocal := func(t *testing.T, base, expected string) {
		t.Helper()
		got, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(key)))
		if err != nil || string(got) != expected {
			t.Fatalf("local source readback differs: %v", err)
		}
	}
	remoteMatch := func() *migrationStore {
		remote := newMigrationStore()
		remote.files[key] = []byte(content)
		return remote
	}
	t.Run("up_down_and_ordinary_share_lock", func(t *testing.T) {
		base := dungThuMucCoFile(t, map[string]string{key: content})
		root, err := openStorageRoot(base, false)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		lock, err := root.lock(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		defer lock.Close()
		remote := remoteMatch()
		local, err := NewLocal(base)
		if err != nil {
			t.Fatal(err)
		}
		scope := filepath.Join(base, tenant)
		down := MigrateOptions{Apply: true, KeyPrefix: tenant, StorageRoot: base}
		up := up
		up.StorageRoot = base
		actions := []func(context.Context) error{
			func(c context.Context) error {
				st, err := MigrateLocalToRemote(c, remote, scope, up, nil)
				if st.LockFailures != 1 || st.Deleted != 0 {
					t.Fatalf("up bypassed lock: %+v", st)
				}
				return err
			},
			func(c context.Context) error {
				st, err := MigrateRemoteToLocal(c, remote, scope, down, nil)
				if st.LockFailures != 1 || st.AlreadyOK != 0 {
					t.Fatalf("down bypassed lock: %+v", st)
				}
				return err
			},
			func(c context.Context) error {
				return local.Put(c, key, strings.NewReader("new"), 3, "")
			},
			func(c context.Context) error { return local.Delete(c, key) },
		}
		for _, action := range actions {
			deadline, cancel := context.WithTimeout(ctx, 80*time.Millisecond)
			err := action(deadline)
			cancel()
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected shared lock contention, got %v", err)
			}
			assertLocal(t, base, content)
		}
		if err := lock.Close(); err != nil {
			t.Fatal(err)
		}
		if st, err := MigrateRemoteToLocal(ctx, remote, scope, down, nil); err != nil || st.AlreadyOK != 1 {
			t.Fatalf("down did not resume after release: %+v, %v", st, err)
		}
		fmt.Println("R165-LOCK up_down_and_ordinary_share_lock")
	})

	t.Run("cancellation", func(t *testing.T) {
		base := dungThuMucCoFile(t, map[string]string{key: content})
		opts := up
		opts.StorageRoot = base
		remote := remoteMatch()
		current, cancel := context.WithCancel(ctx)
		defer cancel()
		remote.read = func() (io.ReadCloser, int64) {
			cancel()
			return io.NopCloser(strings.NewReader(content)), int64(len(content))
		}
		st, err := MigrateLocalToRemote(current, remote, filepath.Join(base, tenant), opts, nil)
		if !errors.Is(err, context.Canceled) || st.Deleted != 0 {
			t.Fatalf("expected cancellation and preservation: %+v, %v", st, err)
		}
		assertLocal(t, base, content)
	})

	t.Run("unsupported_lock", func(t *testing.T) {
		base := dungThuMucCoFile(t, map[string]string{key: content, storageLockDir: "cannot be used as a lock directory"})
		opts := up
		opts.StorageRoot = base
		remote := remoteMatch()
		st, err := MigrateLocalToRemote(ctx, remote, filepath.Join(base, tenant), opts, nil)
		if err != nil || st.LockFailures != 1 || st.Deleted != 0 || remote.puts != 0 {
			t.Fatalf("unsafe lock substrate was used: %+v, %v", st, err)
		}
		assertLocal(t, base, content)
	})

	t.Run("multi_chunk", func(t *testing.T) {
		large := strings.Repeat("sufficient for many I/O buffers", 16000)
		base := dungThuMucCoFile(t, map[string]string{key: large})
		opts := up
		opts.StorageRoot = base
		remote := newMigrationStore()
		// Exercise streaming read error and close error with a known matching size.
		remote.files[key] = []byte(large)
		for _, body := range []io.ReadCloser{
			faultyBody{Reader: errorReader{}},
			faultyBody{Reader: strings.NewReader(large), closeErr: io.ErrClosedPipe},
		} {
			remote.read = func() (io.ReadCloser, int64) { return body, int64(len(large)) }
			st, err := MigrateLocalToRemote(ctx, remote, filepath.Join(base, tenant), opts, nil)
			if err != nil || st.VerificationFailures != 1 || st.Deleted != 0 || remote.puts != 0 {
				t.Fatalf("body fault did not retain source: %+v, %v", st, err)
			}
			assertLocal(t, base, large)
		}

		remote = newMigrationStore()
		st, err := MigrateLocalToRemote(ctx, remote, filepath.Join(base, tenant), opts, nil)
		if err != nil || st.Copied != 1 || st.Deleted != 1 || remote.puts != 1 ||
			st.BytesReadRemote != int64(len(large)) || st.BytesReadLocal != 3*int64(len(large)) ||
			!bytes.Equal(remote.files[key], []byte(large)) {
			t.Fatalf("multi-chunk byte verification differs: %+v, %v", st, err)
		}

		base = dungThuMucCoFile(t, map[string]string{key: ""})
		opts.StorageRoot = base
		path := filepath.Join(base, filepath.FromSlash(key))
		// Truncate extends only logical size. Make the sparse file unreadable to
		// the nonroot runner, so opening it on this path would fail the oracle.
		if err := os.Truncate(path, maxConditionalUpload+1); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		remote = newMigrationStore()
		st, err = MigrateLocalToRemote(ctx, remote, filepath.Join(base, tenant), opts, nil)
		info, statErr := os.Stat(path)
		if err != nil || statErr != nil || info.Size() != maxConditionalUpload+1 ||
			st.BytesTotal != maxConditionalUpload+1 || st.BytesReadLocal != 0 ||
			st.BytesReadRemote != 0 || st.UnsupportedCondition != 1 || st.Failed != 1 ||
			st.Deleted != 0 || remote.puts != 0 {
			t.Fatalf("over-limit object was read, written or removed: %+v, err=%v, stat=%v", st, err, statErr)
		}
		st, err = MigrateLocalToRemote(ctx, remote, filepath.Join(base, tenant),
			MigrateOptions{KeyPrefix: tenant, StorageRoot: base}, nil)
		if err != nil || st.UnsupportedCondition != 1 || st.BytesReadLocal != 0 || remote.puts != 0 {
			t.Fatalf("preview opened or wrote an over-limit missing object: %+v, %v", st, err)
		}
	})

	t.Run("root_escape", func(t *testing.T) {
		base := dungThuMucCoFile(t, map[string]string{key: content})
		opts := up
		opts.StorageRoot = base
		outside := dungThuMucCoFile(t, map[string]string{"file": content})
		remote := remoteMatch()
		var swapErr error
		parent := filepath.Join(base, tenant, "chat")
		remote.read = func() (io.ReadCloser, int64) {
			swapErr = os.Rename(parent, parent+"-retained")
			if swapErr == nil {
				swapErr = os.Symlink(outside, parent)
			}
			return io.NopCloser(strings.NewReader(content)), int64(len(content))
		}
		st, err := MigrateLocalToRemote(ctx, remote, filepath.Join(base, tenant), opts, nil)
		if swapErr != nil || err != nil || st.SourceChanged != 1 || st.Deleted != 0 {
			t.Fatalf("external parent replacement did not fail closed: %+v, %v, swap=%v", st, err, swapErr)
		}
		for _, file := range []string{filepath.Join(outside, "file"), filepath.Join(parent+"-retained", "file")} {
			got, err := os.ReadFile(file)
			if err != nil || string(got) != content {
				t.Fatalf("source or outside bytes changed: %v", err)
			}
		}
	})

	t.Run("reserved_lock_excluded", func(t *testing.T) {
		base := dungThuMucCoFile(t, map[string]string{key: content, storageLockDir + "/reserved.lock": "hidden"})
		remote := remoteMatch()
		var listed []string
		local, err := NewLocal(base)
		if err != nil {
			t.Fatal(err)
		}
		if err := local.List(ctx, "", func(key string, _ int64) error {
			listed = append(listed, key)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		st, err := MigrateLocalToRemote(ctx, remote, base, MigrateOptions{}, nil)
		if err != nil || len(listed) != 1 || listed[0] != key || st.Scanned != 1 || st.AlreadyOK != 1 || st.Failed != 0 {
			t.Fatalf("reserved lock content entered an ordinary scan: %+v, %v, listed=%v", st, err, listed)
		}
		entries, err := os.ReadDir(filepath.Join(base, storageLockDir))
		if err != nil || len(entries) != 1 || entries[0].Name() != "reserved.lock" {
			t.Fatalf("preview changed lock directory: %v", err)
		}
	})
}
