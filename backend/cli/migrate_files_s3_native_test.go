package cli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/storage"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/storagecfg"
	mysql "github.com/go-sql-driver/mysql"
)

const (
	r165Bucket     = "r165-owned-fixture"
	r165Prefix     = "r165-owned-prefix"
	r165File       = "conversation/attachment.bin"
	r165Root       = "CCMAI_R165_WRITER_ROOT"
	r165Key        = "CCMAI_R165_WRITER_KEY"
	r165Mode       = "CCMAI_R165_WRITER_MODE"
	r165WriterBody = "r165 ordinary writer replacement"
	r165Limit      = 2 << 20
)

var r165Clock = time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)

type r165Gate struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func r165NewGate() *r165Gate {
	return &r165Gate{entered: make(chan struct{}), release: make(chan struct{})}
}

func (g *r165Gate) open() {
	g.once.Do(func() { close(g.release) })
}

type r165Wire struct {
	puts, deletes, heads, gets, lists, rejected int
	completeGETs, invalidRequests               int
	putBytes                                    []byte
}

type r165S3Case struct {
	mu      sync.Mutex
	tenant  string
	key     string
	access  string
	mode    string
	gate    *r165Gate
	payload []byte
	race    []byte
	objects map[string][]byte
	wire    r165Wire
}

func (s *r165S3Case) snapshot() (r165Wire, []byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body, exists := s.objects[s.key]
	return s.wire, bytes.Clone(body), exists
}

func (s *r165S3Case) invalid(w http.ResponseWriter) {
	s.mu.Lock()
	s.wire.invalidRequests++
	s.mu.Unlock()
	r165ProtocolError(w, http.StatusBadRequest, "InvalidRequest")
}

func (s *r165S3Case) serve(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential="+s.access+"/") {
		s.invalid(w)
		return
	}
	bucketPath := "/" + r165Bucket
	if r.Method == http.MethodGet && (r.URL.Path == bucketPath || r.URL.Path == bucketPath+"/") {
		s.list(w, r)
		return
	}
	if r.URL.Path != bucketPath+"/"+s.key || r.URL.RawQuery != "" {
		s.invalid(w)
		return
	}
	switch r.Method {
	case http.MethodHead, http.MethodGet:
		s.read(w, r)
	case http.MethodPut:
		s.put(w, r)
	default:
		if r.Method == http.MethodDelete {
			s.mu.Lock()
			s.wire.deletes++
			s.mu.Unlock()
		}
		s.invalid(w)
	}
}

func r165ProtocolError(w http.ResponseWriter, code int, kind string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(code)
	_, _ = fmt.Fprintf(w, "<Error><Code>%s</Code><Message>R165 controlled protocol response</Message></Error>", kind)
}

func r165ETag(body []byte) string {
	sum := sha256.Sum256(body)
	// The fixture uses an opaque stable tag. The CLI verifies the actual body.
	return fmt.Sprintf("%q", hex.EncodeToString(sum[:16]))
}

func (s *r165S3Case) read(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	body, exists := s.objects[s.key]
	if r.Method == http.MethodHead {
		s.wire.heads++
	} else {
		s.wire.gets++
	}
	gets, puts := s.wire.gets, s.wire.puts
	s.mu.Unlock()

	if s.mode == "head_error" || (r.Method == http.MethodGet && s.mode == "read_error") {
		r165ProtocolError(w, http.StatusForbidden, "AccessDenied")
		return
	}
	if !exists {
		r165ProtocolError(w, http.StatusNotFound, "NoSuchKey")
		return
	}
	if r.Method == http.MethodGet {
		switch {
		case s.mode == "pause_apply_read" && gets == 2:
			if !s.waitForBarrier(r.Context()) {
				return
			}
		case s.mode == "pause_after_put" && puts > 0 && gets == 1:
			if !s.waitForBarrier(r.Context()) {
				return
			}
		}
	}

	w.Header().Set("ETag", r165ETag(body))
	w.Header().Set("Last-Modified", r165Clock.Format(http.TimeFormat))
	w.Header().Set("Content-Type", "application/octet-stream")
	status := http.StatusOK
	if raw := r.Header.Get("Range"); raw != "" {
		start, end, ok := r165Range(raw, len(body))
		if !ok {
			s.invalid(w)
			return
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(body)))
		body = body[start : end+1]
		status = http.StatusPartialContent
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	if s.mode == "truncate_after_put" && puts > 0 && r.Method == http.MethodGet {
		w.Header().Set("Connection", "close")
		w.WriteHeader(status)
		_, _ = w.Write(body[:len(body)/2])
		return
	}
	w.WriteHeader(status)
	if r.Method == http.MethodGet {
		n, err := w.Write(body)
		if err == nil && n == len(body) {
			s.mu.Lock()
			s.wire.completeGETs++
			s.mu.Unlock()
		}
	}
}

func (s *r165S3Case) waitForBarrier(ctx context.Context) bool {
	close(s.gate.entered)
	select {
	case <-s.gate.release:
		return true
	case <-ctx.Done():
		return false
	}
}

func r165Range(raw string, size int) (int, int, bool) {
	if !strings.HasPrefix(raw, "bytes=") {
		return 0, 0, false
	}
	low, high, ok := strings.Cut(strings.TrimPrefix(raw, "bytes="), "-")
	start, err := strconv.Atoi(low)
	if !ok || err != nil || start < 0 || start >= size {
		return 0, 0, false
	}
	end := size - 1
	if high != "" {
		requested, err := strconv.Atoi(high)
		if err != nil || requested < start {
			return 0, 0, false
		}
		end = min(requested, end)
	}
	return start, end, true
}

func (s *r165S3Case) put(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.wire.puts++
	s.mu.Unlock()
	match := r.Header.Values("If-None-Match")
	if len(match) != 1 || match[0] != "*" {
		s.invalid(w)
		return
	}
	body, ok := r165DecodePut(r)
	if !ok || !bytes.Equal(body, s.payload) {
		s.invalid(w)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.wire.putBytes = bytes.Clone(body)
	if s.mode == "unsupported" {
		r165ProtocolError(w, http.StatusNotImplemented, "NotImplemented")
		return
	}
	if s.race != nil {
		s.objects[s.key] = s.race
	}
	if _, exists := s.objects[s.key]; exists {
		s.wire.rejected++
		r165ProtocolError(w, http.StatusPreconditionFailed, "PreconditionFailed")
		return
	}
	s.objects[s.key] = body
	w.Header().Set("ETag", r165ETag(body))
	w.WriteHeader(http.StatusOK)
}

func r165DecodePut(r *http.Request) ([]byte, bool) {
	if r.Header.Get("Content-Encoding") == "" {
		body, err := io.ReadAll(io.LimitReader(r.Body, r165Limit+1))
		return body, err == nil && len(body) <= r165Limit
	}
	if r.Header.Get("Content-Encoding") != "aws-chunked" ||
		r.Header.Get("X-Amz-Content-Sha256") != "STREAMING-AWS4-HMAC-SHA256-PAYLOAD" {
		return nil, false
	}
	decoded, err := strconv.Atoi(r.Header.Get("X-Amz-Decoded-Content-Length"))
	if err != nil || decoded < 0 || decoded > r165Limit {
		return nil, false
	}
	reader := bufio.NewReader(io.LimitReader(r.Body, 2*r165Limit+1))
	body := make([]byte, 0, decoded)
	for {
		line, err := reader.ReadSlice('\n')
		if err != nil || !bytes.HasSuffix(line, []byte("\r\n")) {
			return nil, false
		}
		size, sig, ok := strings.Cut(string(line[:len(line)-2]), ";chunk-signature=")
		n, err := strconv.ParseUint(size, 16, 32)
		decodedSig, sigErr := hex.DecodeString(sig)
		if !ok || err != nil || sigErr != nil || len(decodedSig) != sha256.Size || n > uint64(decoded-len(body)) {
			return nil, false
		}
		offset := len(body)
		body = body[:offset+int(n)]
		if _, err := io.ReadFull(reader, body[offset:]); err != nil {
			return nil, false
		}
		var end [2]byte
		if _, err := io.ReadFull(reader, end[:]); err != nil || end != [2]byte{'\r', '\n'} {
			return nil, false
		}
		if n == 0 {
			_, err := reader.ReadByte()
			return body, err == io.EOF && len(body) == decoded
		}
	}
}

type r165ListedObject struct {
	Key          string
	Size         int
	LastModified string
	ETag         string
}

func (s *r165S3Case) list(w http.ResponseWriter, r *http.Request) {
	prefix := r.URL.Query().Get("prefix")
	want := r165Prefix + "/" + s.tenant
	if r.URL.Query().Get("list-type") != "2" || (prefix != want && prefix != want+"/") {
		s.invalid(w)
		return
	}
	s.mu.Lock()
	s.wire.lists++
	body, exists := s.objects[s.key]
	s.mu.Unlock()
	result := struct {
		XMLName     xml.Name           `xml:"ListBucketResult"`
		Name        string             `xml:"Name"`
		Prefix      string             `xml:"Prefix"`
		KeyCount    int                `xml:"KeyCount"`
		IsTruncated bool               `xml:"IsTruncated"`
		Contents    []r165ListedObject `xml:"Contents"`
	}{Name: r165Bucket, Prefix: prefix}
	if exists {
		result.KeyCount = 1
		result.Contents = []r165ListedObject{{s.key, len(body), r165Clock.Format(time.RFC3339), r165ETag(body)}}
	}
	w.Header().Set("Content-Type", "application/xml")
	_ = xml.NewEncoder(w).Encode(result)
}

type r165Fixture struct {
	binary   string
	root     string
	endpoint string
	db       *mysql.Config
	crypto   string
	active   atomic.Pointer[r165S3Case]
	metrics  r165Children
}

func r165NativeFixture(t *testing.T) *r165Fixture {
	t.Helper()
	binary := os.Getenv("CCMAI_R165_CLI_BINARY")
	dsn := os.Getenv("TEST_DB_DSN")
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil || binary != "/tests/ccma-f04" || cfg.Addr != "127.0.0.1:3306" ||
		cfg.User != "r165worker" || cfg.DBName != "r165f04" || cfg.Net != "tcp" || cfg.Passwd == "" {
		t.Fatal("R165 requires the exact isolated CLI fixture")
	}
	if err := db.Connect(dsn, true); err != nil {
		t.Fatal("R165 fixture MySQL is unavailable")
	}
	t.Cleanup(db.Close)
	var schema, version string
	if err := db.DB.Raw("SELECT DATABASE(), VERSION()").Row().Scan(&schema, &version); err != nil ||
		schema != "r165f04" || version != "8.0.46" {
		t.Fatal("R165 fixture MySQL has unexpected identity")
	}
	if err := db.DB.AutoMigrate(&models.Tenant{}, &models.AppSetting{}); err != nil {
		t.Fatal("R165 fixture schema could not be initialized")
	}
	f := &r165Fixture{binary: binary, root: t.TempDir(), db: cfg, crypto: strings.ReplaceAll(pkg.NewUUID(), "-", "")}
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		active := f.active.Load()
		if active == nil {
			t.Error("unexpected unassigned S3 request")
			r165ProtocolError(w, http.StatusBadRequest, "InvalidRequest")
			return
		}
		active.serve(w, r)
	}))
	t.Cleanup(sink.Close)
	host, _, err := net.SplitHostPort(sink.Listener.Addr().String())
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		t.Fatal("R165 protocol sink must be loopback-only")
	}
	f.endpoint = sink.URL
	return f
}

func (f *r165Fixture) seed(t *testing.T) (string, string, string) {
	t.Helper()
	tenant := pkg.NewUUID()
	access := "r165fixture-" + pkg.NewUUID()
	secret, err := pkg.Encrypt([]byte("r165fixture-"+pkg.NewUUID()), f.crypto)
	if err != nil {
		t.Fatal("R165 synthetic credentials could not be encoded")
	}
	if err := db.DB.Create(&models.Tenant{ID: tenant, Name: "R165 synthetic workspace", Slug: tenant, Settings: "{}"}).Error; err != nil {
		t.Fatal("R165 workspace could not be seeded")
	}
	settings := map[string]string{
		storagecfg.KeyBackend: "s3", storagecfg.KeyEndpoint: f.endpoint, storagecfg.KeyBucket: r165Bucket,
		storagecfg.KeyRegion: "us-east-1", storagecfg.KeyAccessKey: access, storagecfg.KeyPrefix: r165Prefix,
		storagecfg.KeyPathStyle: "true",
	}
	rows := []models.AppSetting{{ID: pkg.NewUUID(), TenantID: tenant, SettingKey: storagecfg.KeySecretKey, ValueEncrypted: secret}}
	for key, value := range settings {
		rows = append(rows, models.AppSetting{ID: pkg.NewUUID(), TenantID: tenant, SettingKey: key, ValuePlain: value})
	}
	if err := db.DB.Create(&rows).Error; err != nil {
		t.Fatal("R165 storage settings could not be seeded")
	}
	return tenant, access, r165Prefix + "/" + tenant + "/" + r165File
}

type r165Children struct {
	main, writer, active, peak int
}

type r165Child struct {
	cmd     *exec.Cmd
	out     bytes.Buffer
	stderr  bytes.Buffer
	metrics *r165Children
	joined  bool
}

func (f *r165Fixture) start(t *testing.T, ctx context.Context, binary string, writer bool, stdin string, args, extraEnv []string) *r165Child {
	t.Helper()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = f.root
	cmd.Env = append([]string{
		"APP_ENV=production", "JWT_SECRET=" + f.crypto + "r165-synthetic", "ENCRYPTION_KEY=" + f.crypto,
		"DB_HOST=127.0.0.1", "DB_PORT=3306", "DB_NAME=r165f04", "DB_USER=r165worker", "DB_PASSWORD=" + f.db.Passwd,
		"STORAGE_LOCAL_DIR=" + f.root, "INTERVENTION_MODE=disabled", "PRICING_SYNC_ENABLED=false", "TZ=UTC",
	}, extraEnv...)
	cmd.Stdin = strings.NewReader(stdin)
	child := &r165Child{cmd: cmd, metrics: &f.metrics}
	cmd.Stdout, cmd.Stderr = &child.out, &child.stderr
	if err := cmd.Start(); err != nil {
		t.Fatal("R165 fixture child could not start")
	}
	f.metrics.active++
	f.metrics.peak = max(f.metrics.peak, f.metrics.active)
	if writer {
		f.metrics.writer++
	} else {
		f.metrics.main++
	}
	t.Cleanup(func() {
		if !child.joined {
			_ = child.cmd.Process.Kill()
			child.wait()
		}
	})
	return child
}

func (p *r165Child) wait() (int, string) {
	_ = p.cmd.Wait()
	p.joined = true
	p.metrics.active--
	return p.cmd.ProcessState.ExitCode(), p.out.String() + p.stderr.String()
}

func (f *r165Fixture) cli(t *testing.T, ctx context.Context, tenant, stdin string, flags ...string) *r165Child {
	t.Helper()
	args := []string{"migrate-files"}
	if tenant != "" {
		args = append(args, "-tenant", tenant)
	}
	return f.start(t, ctx, f.binary, false, stdin, append(args, flags...), nil)
}

func r165ExpectExit(t *testing.T, child *r165Child, want int, status string) {
	t.Helper()
	code, output := child.wait()
	if code != want {
		t.Fatalf("unexpected CLI exit %d, want %d", code, want)
	}
	if status != "" && !strings.Contains(output, status) {
		t.Fatal("expected bounded CLI status is missing")
	}
}

func r165Write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal("R165 local fixture parent could not be created")
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal("R165 local fixture payload could not be written")
	}
}

func r165CheckLocal(t *testing.T, path string, want []byte) {
	t.Helper()
	if want == nil {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("expected local source to be absent")
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("local fixture bytes differ")
	}
}

func r165CheckRemote(t *testing.T, s *r165S3Case, want []byte) {
	t.Helper()
	_, got, exists := s.snapshot()
	if exists != (want != nil) || !bytes.Equal(got, want) {
		t.Fatal("remote fixture bytes differ")
	}
}

func r165WaitForApply(t *testing.T, ctx context.Context, s *r165S3Case) {
	t.Helper()
	select {
	case <-s.gate.entered:
	case <-ctx.Done():
		t.Fatal("CLI did not reach the controlled apply barrier")
	}
}

func TestR165F04LocalWriterProcess(t *testing.T) {
	mode := os.Getenv(r165Mode)
	root, key := os.Getenv(r165Root), os.Getenv(r165Key)
	if (mode != "blocked" && mode != "write") || !strings.HasPrefix(root, "/tmp/") ||
		!strings.HasSuffix(key, "/"+r165File) {
		t.Fatal("R165 writer requires an owned helper invocation")
	}
	store, err := storage.NewLocal(root)
	if err != nil {
		t.Fatal("could not construct the ordinary local writer")
	}
	err = store.Put(context.Background(), key, strings.NewReader(r165WriterBody), int64(len(r165WriterBody)), "application/octet-stream")
	if mode == "blocked" {
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("ordinary writer did not reach the key lock deadline")
		}
		fmt.Println("R165-WRITER blocked")
		return
	}
	if err != nil {
		t.Fatal("ordinary writer failed after owner released the key")
	}
	fmt.Println("R165-WRITER wrote")
}

const (
	r165Conflict = "Xung đột nội dung       : 1 file"
	r165Verify   = "Không xác minh được     : 1 file"
	r165Already  = "Bỏ qua    : 1 file"
	r165Lock     = "Không khoá được tệp     : 1 file"
	r165Changed  = "Nguồn đã thay đổi       : 1 file"
	r165Deleted  = "Đã xoá đĩa: 1 file"
	r165Attest   = "-attest-conditional-create"
)

type r165Case struct {
	wire   *r165S3Case
	source string
}

func (f *r165Fixture) newCase(t *testing.T, mode string, local, remote []byte) r165Case {
	t.Helper()
	tenant, access, key := f.seed(t)
	s := &r165S3Case{
		tenant: tenant, key: key, access: access, mode: mode,
		payload: bytes.Clone(local), objects: make(map[string][]byte),
	}
	if strings.HasPrefix(mode, "pause_") {
		s.gate = r165NewGate()
		t.Cleanup(s.gate.open)
	}
	if remote != nil {
		s.objects[key] = bytes.Clone(remote)
	}
	source := filepath.Join(f.root, tenant, filepath.FromSlash(r165File))
	if local != nil {
		r165Write(t, source, local)
	}
	return r165Case{wire: s, source: source}
}

type r165Effect struct {
	main, writer, puts, deletes int
}

func (f *r165Fixture) scenario(t *testing.T, name string, c r165Case, want r165Effect,
	run func(*testing.T, context.Context) int,
) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		f.active.Store(c.wire)
		beforeWire, _, _ := c.wire.snapshot()
		beforeChildren := f.metrics
		deadline := 8 * time.Second
		if want.main > 1 || want.writer > 0 {
			deadline = 12 * time.Second
		}
		ctx, cancel := context.WithTimeout(context.Background(), deadline)
		defer cancel()
		deletes := run(t, ctx)
		afterWire, _, _ := c.wire.snapshot()
		actual := r165Effect{f.metrics.main - beforeChildren.main, f.metrics.writer - beforeChildren.writer,
			afterWire.puts - beforeWire.puts, deletes}
		if actual != want || beforeChildren.active != 0 || f.metrics.active != 0 ||
			afterWire.invalidRequests != beforeWire.invalidRequests || afterWire.deletes != beforeWire.deletes {
			t.Fatalf("unexpected R165 effects: got %+v want %+v", actual, want)
		}
		fmt.Printf("R165-CLI %s %d %d %d %d %d\n", name, actual.main, actual.writer, actual.puts,
			afterWire.deletes-beforeWire.deletes, deletes)
	})
	f.active.Store(nil)
}

func r165Witness(t *testing.T, name string) {
	t.Helper()
	if !t.Failed() {
		fmt.Println("R165-WITNESS", name)
	}
}

func TestR165F04NativeMigrateFiles(t *testing.T) {
	f := r165NativeFixture(t)
	a := bytes.Repeat([]byte("R165-fixture-a\n"), 16000)
	b := bytes.Repeat([]byte("R165-fixture-b\n"), 16000)
	one := r165Effect{main: 1}
	onePut := r165Effect{main: 1, puts: 1}
	deleteFlags := []string{"-up", "-apply", "-delete-local", "-yes"}

	for _, tc := range []struct {
		name, mode, status      string
		remote                  []byte
		wantExit, wantBodyReads int
	}{
		{"preview_same", "", "Đã xác minh trên S3      : 1\n", a, 0, 1},
		{"preview_equal_size_conflict", "", r165Conflict, b, 1, 1},
		{"preview_size_conflict", "", r165Conflict, b[:10], 1, 0},
		{"preview_read_error", "head_error", r165Verify, a, 1, 0},
	} {
		c := f.newCase(t, tc.mode, a, tc.remote)
		f.scenario(t, tc.name, c, one, func(t *testing.T, ctx context.Context) int {
			r165ExpectExit(t, f.cli(t, ctx, c.wire.tenant, "", "-up"), tc.wantExit, tc.status)
			r165CheckLocal(t, c.source, a)
			r165CheckRemote(t, c.wire, tc.remote)
			wire, _, _ := c.wire.snapshot()
			if wire.completeGETs != tc.wantBodyReads {
				t.Fatal("preview read an unexpected set of remote bodies")
			}
			r165CheckLocal(t, filepath.Join(f.root, ".cvf-storage-locks"), nil)
			return 0
		})
	}

	symlink := f.newCase(t, "", nil, nil)
	sentinel := filepath.Join(t.TempDir(), "outside-tenant")
	r165Write(t, sentinel, a)
	if err := os.MkdirAll(filepath.Dir(symlink.source), 0700); err != nil || os.Symlink(sentinel, symlink.source) != nil {
		t.Fatal("could not prepare the synthetic symlink")
	}
	f.scenario(t, "preview_symlink", symlink, one, func(t *testing.T, ctx context.Context) int {
		r165ExpectExit(t, f.cli(t, ctx, symlink.wire.tenant, "", "-up"), 1, "Không xử lý được")
		if got, err := os.Readlink(symlink.source); err != nil || got != sentinel {
			t.Fatal("preview changed the synthetic symlink")
		}
		r165CheckLocal(t, sentinel, a)
		r165CheckLocal(t, filepath.Join(f.root, ".cvf-storage-locks"), nil)
		wire, _, _ := symlink.wire.snapshot()
		if wire.heads != 0 || wire.gets != 0 {
			t.Fatal("preview used an unsafe source as a storage object")
		}
		return 0
	})

	create := f.newCase(t, "", a, nil)
	f.scenario(t, "unattested_missing_key", create, one, func(t *testing.T, ctx context.Context) int {
		r165ExpectExit(t, f.cli(t, ctx, create.wire.tenant, "", deleteFlags...), 1, "Chưa xác nhận tạo mới   : 1 file")
		r165CheckLocal(t, create.source, a)
		r165CheckRemote(t, create.wire, nil)
		return 0
	})
	r165Witness(t, "unattested_missing_key_zero_writes")
	f.scenario(t, "attested_create_verify", create, onePut, func(t *testing.T, ctx context.Context) int {
		r165ExpectExit(t, f.cli(t, ctx, create.wire.tenant, "", "-up", "-apply", r165Attest), 0, "Đã chép   : 1 file")
		r165CheckLocal(t, create.source, a)
		r165CheckRemote(t, create.wire, a)
		wire, _, _ := create.wire.snapshot()
		if wire.completeGETs == 0 || !bytes.Equal(wire.putBytes, a) {
			t.Fatal("attested copy did not stream source bytes and verify through GET")
		}
		return 0
	})
	r165Witness(t, "attested_create_only_exact_get")
	f.scenario(t, "rerun_no_put", create, one, func(t *testing.T, ctx context.Context) int {
		r165ExpectExit(t, f.cli(t, ctx, create.wire.tenant, "", "-up", "-apply"), 0, r165Already)
		r165CheckLocal(t, create.source, a)
		r165CheckRemote(t, create.wire, a)
		return 0
	})

	for _, tc := range []struct {
		name, mode, status string
		before, after      []byte
		flags              []string
		race               []byte
		wantExit, puts     int
	}{
		{"precondition_race_equal", "", r165Already, nil, a, []string{"-up", "-apply", r165Attest}, a, 0, 1},
		{"precondition_race_conflict", "", r165Conflict, nil, b, append(append([]string(nil), deleteFlags...), r165Attest), b, 1, 1},
		{"remote_read_error", "read_error", r165Verify, a, a, deleteFlags, nil, 1, 0},
		{"remote_truncated", "truncate_after_put", r165Verify, nil, a, append(append([]string(nil), deleteFlags...), r165Attest), nil, 1, 1},
		{"unsupported_condition", "unsupported", "Tạo mới có điều kiện bị từ chối: 1 file", nil, nil,
			append(append([]string(nil), deleteFlags...), r165Attest), nil, 1, 1},
	} {
		c := f.newCase(t, tc.mode, a, tc.before)
		c.wire.race = tc.race
		f.scenario(t, tc.name, c, r165Effect{main: 1, puts: tc.puts}, func(t *testing.T, ctx context.Context) int {
			r165ExpectExit(t, f.cli(t, ctx, c.wire.tenant, "", tc.flags...), tc.wantExit, tc.status)
			r165CheckLocal(t, c.source, a)
			r165CheckRemote(t, c.wire, tc.after)
			wire, _, _ := c.wire.snapshot()
			if tc.race != nil && (wire.rejected != 1 || wire.completeGETs == 0) {
				t.Fatal("CLI did not re-read after the conditional 412")
			}
			if (tc.mode == "read_error" || tc.mode == "truncate_after_put") &&
				(wire.gets == 0 || wire.completeGETs != 0) {
				t.Fatal("fixture did not observe the controlled remote read failure")
			}
			return 0
		})
	}
	r165Witness(t, "actual_precondition_412_no_overwrite")

	f.sourceRace(t, "source_changed", a, b, false, deleteFlags)
	f.sourceRace(t, "source_replaced", a, a, true, deleteFlags)
	r165Witness(t, "same_bytes_new_inode_retained")
	f.lockScenarios(t, a, deleteFlags)
	r165Witness(t, "cross_process_lock_contention")
	f.restartScenario(t, a, deleteFlags)
	r165Witness(t, "interruption_restart_retains_bytes")

	for _, tc := range []struct {
		name, stdin, status string
		flags               []string
		noTenant            bool
		exit                int
	}{
		{"down_delete_rejected", "", "-delete-local chỉ dùng", []string{"-down", "-apply", "-delete-local"}, false, 1},
		{"attestation_requires_tenant", "", r165Attest, []string{"-up", "-apply", r165Attest}, true, 1},
		{"down_attestation_rejected", "", r165Attest, []string{"-down", "-apply", r165Attest}, false, 1},
		{"confirmation_cancel", "HUY\n", "Đã huỷ", []string{"-up", "-apply", "-delete-local"}, false, 0},
	} {
		c := f.newCase(t, "", a, a)
		f.scenario(t, tc.name, c, one, func(t *testing.T, ctx context.Context) int {
			tenant := c.wire.tenant
			if tc.noTenant {
				tenant = ""
			}
			r165ExpectExit(t, f.cli(t, ctx, tenant, tc.stdin, tc.flags...), tc.exit, tc.status)
			r165CheckLocal(t, c.source, a)
			r165CheckRemote(t, c.wire, a)
			wire, _, _ := c.wire.snapshot()
			if tc.exit == 1 && (wire.heads+wire.gets+wire.lists != 0) {
				t.Fatal("rejected flags reached the S3 endpoint")
			}
			if tc.exit == 0 && wire.completeGETs == 0 {
				t.Fatal("cancel case did not reach confirmation after preview")
			}
			return 0
		})
	}

	isolated := f.newCase(t, "", a, a)
	foreignTenant, _, foreignKey := f.seed(t)
	foreignPath := filepath.Join(f.root, foreignTenant, filepath.FromSlash(r165File))
	r165Write(t, foreignPath, b)
	isolated.wire.objects[foreignKey] = bytes.Clone(b)
	f.scenario(t, "tenant_isolation", isolated, r165Effect{main: 1, deletes: 1}, func(t *testing.T, ctx context.Context) int {
		r165ExpectExit(t, f.cli(t, ctx, isolated.wire.tenant, "", deleteFlags...), 0, r165Deleted)
		r165CheckLocal(t, isolated.source, nil)
		r165CheckLocal(t, foreignPath, b)
		r165CheckRemote(t, isolated.wire, a)
		isolated.wire.mu.Lock()
		defer isolated.wire.mu.Unlock()
		if !bytes.Equal(isolated.wire.objects[foreignKey], b) {
			t.Fatal("other tenant's remote bytes changed")
		}
		return 1
	})
	reverse := f.newCase(t, "", nil, a)
	f.scenario(t, "down_preserves_remote", reverse, one, func(t *testing.T, ctx context.Context) int {
		r165ExpectExit(t, f.cli(t, ctx, reverse.wire.tenant, "", "-down", "-apply"), 0, "Đã chép   : 1 file")
		r165CheckLocal(t, reverse.source, a)
		r165CheckRemote(t, reverse.wire, a)
		wire, _, _ := reverse.wire.snapshot()
		if wire.lists == 0 || wire.completeGETs == 0 {
			t.Fatal("reverse CLI did not stream listed object bytes")
		}
		return 0
	})
	if f.metrics.main != 26 || f.metrics.writer != 2 || f.metrics.active != 0 || f.metrics.peak != 2 {
		t.Fatal("R165 child budget or joins differ from the exact fixture matrix")
	}
	fmt.Println("R165-LISTENERS cli 1 1")
	fmt.Printf("R165-CHILDREN cli %d\n", f.metrics.peak)
}

func (f *r165Fixture) sourceRace(t *testing.T, name string, original, replacement []byte, replaceIdentity bool, flags []string) {
	t.Helper()
	c := f.newCase(t, "pause_apply_read", original, original)
	f.scenario(t, name, c, r165Effect{main: 1}, func(t *testing.T, ctx context.Context) int {
		defer c.wire.gate.open()
		initial, err := os.Stat(c.source)
		if err != nil {
			t.Fatal("R165 source identity unavailable")
		}
		child := f.cli(t, ctx, c.wire.tenant, "", flags...)
		r165WaitForApply(t, ctx, c.wire)
		if replaceIdentity {
			temp := filepath.Join(t.TempDir(), "same-bytes-new-inode")
			r165Write(t, temp, replacement)
			if err := os.Rename(temp, c.source); err != nil {
				t.Fatal("R165 same-byte fixture replacement failed")
			}
		} else {
			r165Write(t, c.source, replacement)
		}
		written, err := os.Stat(c.source)
		if err != nil || os.SameFile(initial, written) == replaceIdentity {
			t.Fatal("R165 source mutation did not produce the intended inode relationship")
		}
		c.wire.gate.open()
		r165ExpectExit(t, child, 1, r165Changed)
		retained, err := os.Stat(c.source)
		if err != nil || !os.SameFile(written, retained) {
			t.Fatal("CLI failed to retain the changed source inode")
		}
		r165CheckLocal(t, c.source, replacement)
		r165CheckRemote(t, c.wire, original)
		return 0
	})
}

func (f *r165Fixture) lockScenarios(t *testing.T, a []byte, flags []string) {
	t.Helper()
	c := f.newCase(t, "pause_apply_read", a, a)
	f.scenario(t, "ordinary_writer_lock", c, r165Effect{main: 1, writer: 2, deletes: 1}, func(t *testing.T, ctx context.Context) int {
		defer c.wire.gate.open()
		holder := f.cli(t, ctx, c.wire.tenant, "", flags...)
		r165WaitForApply(t, ctx, c.wire)
		helperPath, err := os.Executable()
		if err != nil || helperPath != "/tests/cli.test" {
			t.Fatal("unexpected ordinary writer fixture executable")
		}
		writer := func(mode string) *r165Child {
			return f.start(t, ctx, helperPath, true, "", []string{"-test.run=^TestR165F04LocalWriterProcess$", "-test.count=1", "-test.parallel=1", "-test.timeout=10s"},
				[]string{r165Root + "=" + f.root, r165Key + "=" + c.wire.tenant + "/" + r165File, r165Mode + "=" + mode})
		}
		r165ExpectExit(t, writer("blocked"), 0, "R165-WRITER blocked")
		r165CheckLocal(t, c.source, a)
		c.wire.gate.open()
		r165ExpectExit(t, holder, 0, r165Deleted)
		r165CheckLocal(t, c.source, nil)
		r165ExpectExit(t, writer("write"), 0, "R165-WRITER wrote")
		r165CheckLocal(t, c.source, []byte(r165WriterBody))
		r165CheckRemote(t, c.wire, a)
		return 1
	})

	down := f.newCase(t, "pause_apply_read", a, a)
	f.scenario(t, "migration_lock", down, r165Effect{main: 2, deletes: 1}, func(t *testing.T, ctx context.Context) int {
		defer down.wire.gate.open()
		holder := f.cli(t, ctx, down.wire.tenant, "", flags...)
		r165WaitForApply(t, ctx, down.wire)
		r165ExpectExit(t, f.cli(t, ctx, down.wire.tenant, "", "-down", "-apply"), 1, r165Lock)
		r165CheckLocal(t, down.source, a)
		down.wire.gate.open()
		r165ExpectExit(t, holder, 0, r165Deleted)
		r165CheckLocal(t, down.source, nil)
		r165CheckRemote(t, down.wire, a)
		return 1
	})
}

func (f *r165Fixture) restartScenario(t *testing.T, a []byte, flags []string) {
	t.Helper()
	c := f.newCase(t, "pause_after_put", a, nil)
	f.scenario(t, "interruption_and_resume", c, r165Effect{main: 2, puts: 1, deletes: 1}, func(t *testing.T, ctx context.Context) int {
		defer c.wire.gate.open()
		first := f.cli(t, ctx, c.wire.tenant, "", append(append([]string(nil), flags...), r165Attest)...)
		r165WaitForApply(t, ctx, c.wire)
		r165CheckRemote(t, c.wire, a)
		r165CheckLocal(t, c.source, a)
		if err := first.cmd.Process.Kill(); err != nil {
			t.Fatal("could not stop the verified fixture child")
		}
		r165ExpectExit(t, first, -1, "")
		c.wire.gate.open()
		r165CheckLocal(t, c.source, a)
		r165ExpectExit(t, f.cli(t, ctx, c.wire.tenant, "", flags...), 0, r165Deleted)
		r165CheckLocal(t, c.source, nil)
		r165CheckRemote(t, c.wire, a)
		return 1
	})
}
