package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/aisettings"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api/middleware"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/gin-gonic/gin"
	mysql "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const f03KeyA = "fixture-r164-catalog-alpha"
const f03KeyB = "fixture-r164-catalog-beta"

type f03Call struct {
	method, path    string
	credentialMatch bool
}

type f03Sink struct {
	server   *httptest.Server
	calls    chan f03Call
	mu       sync.Mutex
	nextWait <-chan struct{}
}

func (s *f03Sink) waitNext(wait <-chan struct{}) {
	s.mu.Lock()
	s.nextWait = wait
	s.mu.Unlock()
}

func f03Pair(t *testing.T, label string) (*f03Sink, *f03Sink) {
	t.Helper()
	started, live, peak := 0, 0, 0
	t.Cleanup(func() {
		if live != 0 {
			t.Fatal("synthetic HTTP listeners were not closed")
		}
		fmt.Printf("R164-LISTENERS %s %d %d\n", label, started, peak)
	})
	newSink := func(key, model string) *f03Sink {
		sink := &f03Sink{calls: make(chan f03Call, 16)}
		sink.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sink.mu.Lock()
			gate := sink.nextWait
			sink.nextWait = nil
			sink.mu.Unlock()
			sink.calls <- f03Call{r.Method, r.URL.Path, r.Header.Get("Authorization") == "Bearer "+key}
			if gate != nil {
				select {
				case <-gate:
				case <-r.Context().Done():
					return
				}
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodGet {
				_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{
					{"id": model}, {"id": "model-" + key},
				}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"model": key,
				"choices": []map[string]any{{"message": map[string]string{"content": "OK"}}},
			})
		}))
		started++
		live++
		peak = max(peak, live)
		t.Cleanup(func() {
			sink.server.Close()
			live--
		})
		addr, ok := sink.server.Listener.Addr().(*net.TCPAddr)
		if !ok || !addr.IP.IsLoopback() || live > 2 {
			t.Fatal("synthetic listener must stay on loopback within the live cap")
		}
		return sink
	}
	return newSink(f03KeyA, "alpha-model"), newSink(f03KeyB, "beta-model")
}

func (s *f03Sink) base() string { return s.server.URL + "/r164/v1" }

func (s *f03Sink) expect(t *testing.T, method, suffix string) {
	t.Helper()
	select {
	case got := <-s.calls:
		if got.method != method || got.path != "/r164/v1"+suffix || !got.credentialMatch {
			t.Fatal("unexpected method/path/credential observed at the local sink")
		}
	case <-time.After(8 * time.Second):
		t.Fatal("expected loopback request was not observed")
	}
}

type f03Rig struct {
	router                                      http.Handler
	tenant, ownerToken, readerToken, encryption string
}

func mustF03(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("synthetic R164 operation failed (%T)", err)
	}
}

func newF03Rig(t *testing.T) f03Rig {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	parsed, err := mysql.ParseDSN(dsn)
	if err != nil || parsed.Net != "tcp" || !strings.HasPrefix(parsed.Addr, "127.0.0.1:") || parsed.DBName != "r164" {
		t.Fatal("owned R164 MySQL DSN from the reviewed campaign is required")
	}
	cfg, err := config.Load()
	mustF03(t, err)
	mustF03(t, db.Connect(dsn, true))
	t.Cleanup(db.Close)
	mustF03(t, db.AutoMigrate())
	db.DB.Logger = logger.Discard
	middleware.SetJWTSecret(cfg.JWTSecret)
	gin.SetMode(gin.TestMode)
	r := f03Rig{router: api.SetupRouter(cfg), tenant: pkg.NewUUID(), encryption: cfg.EncryptionKey}
	mustF03(t, db.DB.Create(&models.Tenant{ID: r.tenant, Name: "R164 synthetic", Slug: r.tenant, Settings: "{}"}).Error)
	t.Cleanup(func() {
		mustF03(t, db.DB.Where("tenant_id = ?", r.tenant).Delete(&models.AppSetting{}).Error)
		mustF03(t, db.DB.Where("id = ?", r.tenant).Delete(&models.Tenant{}).Error)
	})
	token := func(role, permissions string) string {
		id := pkg.NewUUID()
		email := id + "@example.invalid"
		mustF03(t, db.DB.Create(&models.User{ID: id, Email: email, Name: "R164 synthetic", PasswordHash: "synthetic"}).Error)
		mustF03(t, db.DB.Create(&models.UserTenant{UserID: id, TenantID: r.tenant, Role: role, Permissions: permissions}).Error)
		t.Cleanup(func() {
			mustF03(t, db.DB.Where("tenant_id = ? AND user_id = ?", r.tenant, id).Delete(&models.UserTenant{}).Error)
			mustF03(t, db.DB.Where("id = ?", id).Delete(&models.User{}).Error)
		})
		jwt, err := middleware.GenerateAccessToken(id, email, false)
		mustF03(t, err)
		return jwt
	}
	r.ownerToken = token("owner", "{}")
	r.readerToken = token("member", `{"settings":"r"}`)
	return r
}

func (r f03Rig) request(method, path, token string, body map[string]any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	req := httptest.NewRequest(method, "/api/v1/tenants/"+r.tenant+"/settings"+path, bytes.NewReader(raw)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.router.ServeHTTP(rec, req)
	return rec
}

func f03Response(t *testing.T, r *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	out := map[string]any{}
	if r.Code != status || json.Unmarshal(r.Body.Bytes(), &out) != nil {
		t.Fatalf("unexpected response status %d (want %d)", r.Code, status)
	}
	if strings.Contains(r.Body.String(), f03KeyA) || strings.Contains(r.Body.String(), f03KeyB) {
		t.Fatal("response exposed a synthetic credential marker")
	}
	return out
}

func (r f03Rig) save(t *testing.T, base, key, revision string) string {
	t.Helper()
	rec := r.request(http.MethodPut, "/ai", r.ownerToken, map[string]any{
		"provider": "openai", "base_url": base, "api_key": key, "expected_revision": revision,
	})
	out := f03Response(t, rec, http.StatusOK)
	newRevision, _ := out["ai_config_revision"].(string)
	if out["ai_key_state"] != aisettings.KeyReady || newRevision == "" || out["ai_effective_base_url"] != base {
		t.Fatal("save lacks a bound revision projection")
	}
	return newRevision
}

func (r f03Rig) cache(t *testing.T) models.AppSetting {
	t.Helper()
	var cache models.AppSetting
	mustF03(t, db.DB.Where("tenant_id = ? AND setting_key = ?", r.tenant, "ai_models_cache").Take(&cache).Error)
	return cache
}

func TestR164SettingsDestinationBinding(t *testing.T) {
	a, b := f03Pair(t, "settings_destination")
	t.Run("same_destination_model_only", func(t *testing.T) {
		r := newF03Rig(t)
		initial := r.save(t, a.base(), f03KeyA, "")
		var original models.AppSetting
		mustF03(t, db.DB.Where("tenant_id = ? AND setting_key = ?", r.tenant, "ai_api_key").Take(&original).Error)
		reply := f03Response(t, r.request(http.MethodPut, "/ai", r.ownerToken,
			map[string]any{"provider": "openai", "model": "gpt-5-mini", "expected_revision": initial}), http.StatusOK)
		var current models.AppSetting
		mustF03(t, db.DB.Where("tenant_id = ? AND setting_key = ?", r.tenant, "ai_api_key").Take(&current).Error)
		if !bytes.Equal(original.ValueEncrypted, current.ValueEncrypted) || reply["ai_config_revision"] == initial {
			t.Fatal("model-only save changed ciphertext or omitted revision update")
		}
		if reply := r.request(http.MethodPut, "/ai", r.readerToken,
			map[string]any{"provider": "openai", "expected_revision": initial}); reply.Code != http.StatusForbidden {
			t.Fatalf("settings reader mutation returned %d", reply.Code)
		}
	})
	t.Run("changed_destination_requires_explicit_key", func(t *testing.T) {
		r := newF03Rig(t)
		revision := r.save(t, a.base(), f03KeyA, "")
		for _, destination := range []struct{ provider, base string }{
			{"openai", b.base()}, {"xai", a.base()}, {"openai", a.server.URL + "/other"},
			{"openai", strings.Replace(a.base(), "http:", "https:", 1)},
			{"openai", strings.Replace(a.base(), "127.0.0.1", "localhost", 1)},
		} {
			for _, key := range []any{nil, "", aisettings.Mask} {
				body := map[string]any{"provider": destination.provider, "base_url": destination.base, "expected_revision": revision}
				if key != nil {
					body["api_key"] = key
				}
				out := f03Response(t, r.request(http.MethodPut, "/ai", r.ownerToken, body), http.StatusConflict)
				if out["error"] != "ai_destination_key_required" {
					t.Fatal("changed destination did not require an explicit credential")
				}
			}
		}
		current := f03Response(t, r.request(http.MethodGet, "", r.readerToken, nil), http.StatusOK)
		if current["ai_config_revision"] != revision || current["ai_effective_base_url"] != a.base() {
			t.Fatal("rejected destination writes changed the saved configuration")
		}
		stale := f03Response(t, r.request(http.MethodPut, "/ai", r.ownerToken,
			map[string]any{"provider": "openai", "base_url": b.base(), "api_key": f03KeyB, "expected_revision": ""}), http.StatusConflict)
		if stale["error"] != "ai_settings_conflict" {
			t.Fatal("stale save did not return the revision conflict")
		}
		_ = f03Response(t, r.request(http.MethodPut, "/ai", r.ownerToken,
			map[string]any{"provider": "openai", "base_url": a.server.URL + "/x/../v1", "api_key": f03KeyB, "expected_revision": revision}), http.StatusBadRequest)
		r.save(t, b.base(), f03KeyB, revision)
	})
	t.Run("reserved_generic_settings", func(t *testing.T) {
		r := newF03Rig(t)
		for _, key := range []string{"ai_provider", "ai_model", "ai_api_key", "ai_base_url", "ai_config_revision", "ai_key_binding", "ai_models_cache", "ai_models_fetched_at", "ai_batch_mode"} {
			out := f03Response(t, r.request(http.MethodPut, "", r.ownerToken,
				map[string]any{"key": key, "value": "fixture"}), http.StatusBadRequest)
			if out["error"] != "setting_key_not_allowed" {
				t.Fatal("generic writer admitted a reserved key")
			}
		}
	})
	t.Run("legacy_key_is_masked", func(t *testing.T) {
		r := newF03Rig(t)
		for _, row := range []models.AppSetting{
			{ID: pkg.NewUUID(), TenantID: r.tenant, SettingKey: "ai_api_key", ValuePlain: f03KeyA},
			{ID: pkg.NewUUID(), TenantID: r.tenant, SettingKey: "ai_provider", ValuePlain: "openai"},
			{ID: pkg.NewUUID(), TenantID: r.tenant, SettingKey: "ai_base_url", ValuePlain: a.base()},
		} {
			mustF03(t, db.DB.Create(&row).Error)
		}
		out := f03Response(t, r.request(http.MethodGet, "", r.readerToken, nil), http.StatusOK)
		fields, ok := out["settings"].(map[string]any)
		if !ok || fields["ai_api_key"] != aisettings.Mask || out["ai_key_state"] != aisettings.KeyRebind {
			t.Fatal("legacy key presence mask/readiness separation changed")
		}
		f03Response(t, r.request(http.MethodPost, "/ai/test", r.ownerToken, nil), http.StatusConflict)
		f03Response(t, r.request(http.MethodPost, "/ai/models/refresh", r.ownerToken, nil), http.StatusConflict)
	})
	t.Run("read_failure", func(t *testing.T) {
		r := newF03Rig(t)
		_ = r.save(t, a.base(), f03KeyA, "")
		const callback = "r164:fault-settings-read"
		mustF03(t, db.DB.Callback().Query().Before("gorm:query").Register(callback, func(tx *gorm.DB) {
			if tx.Statement.Table == "app_settings" {
				_ = tx.AddError(errors.New(f03KeyA))
			}
		}))
		t.Cleanup(func() { _ = db.DB.Callback().Query().Remove(callback) })
		out := f03Response(t, r.request(http.MethodPost, "/ai/test", r.ownerToken, nil), http.StatusServiceUnavailable)
		if _, present := out["ai_config_revision"]; present {
			t.Fatal("read failure invented a saved revision")
		}
	})
	if len(a.calls) != 0 || len(b.calls) != 0 {
		t.Fatal("settings save, read failure, or legacy hold sent to a loopback sink")
	}
}

func TestR164SavedKeyTestUsesStartingSnapshot(t *testing.T) {
	a, b := f03Pair(t, "saved_key_snapshot")
	r := newF03Rig(t)
	revisionA := r.save(t, a.base(), f03KeyA, "")
	gate := make(chan struct{})
	var release sync.Once
	defer release.Do(func() { close(gate) })
	a.waitNext(gate)
	old := make(chan *httptest.ResponseRecorder, 1)
	go func() { old <- r.request(http.MethodPost, "/ai/test", r.ownerToken, nil) }()
	a.expect(t, http.MethodPost, "/chat/completions")
	revisionB := r.save(t, b.base(), f03KeyB, revisionA)
	release.Do(func() { close(gate) })
	got := f03Response(t, <-old, http.StatusOK)
	if got["ai_config_revision"] != revisionA || got["model"] != "gpt-5" {
		t.Fatal("saved-key test response did not retain safe starting-snapshot metadata")
	}
	got = f03Response(t, r.request(http.MethodPost, "/ai/test", r.ownerToken, nil), http.StatusOK)
	b.expect(t, http.MethodPost, "/chat/completions")
	if got["ai_config_revision"] != revisionB || len(a.calls) != 0 || len(b.calls) != 0 {
		t.Fatal("saved-key test mixed revisions or sent unexpected requests")
	}
	fmt.Println("R164-WITNESS saved_key_snapshot_overlap")
}

func TestR164ModelCatalogRevisionFence(t *testing.T) {
	a, b := f03Pair(t, "catalog_revision")
	for _, scenario := range []string{"miss", "stale_background", "manual_refresh"} {
		t.Run(scenario, func(t *testing.T) {
			r := newF03Rig(t)
			revisionA := r.save(t, a.base(), f03KeyA, "")
			if scenario == "stale_background" {
				f03Response(t, r.request(http.MethodGet, "/ai/models", r.ownerToken, nil), http.StatusOK)
				a.expect(t, http.MethodGet, "/models")
				row := r.cache(t)
				var envelope map[string]any
				mustF03(t, json.Unmarshal([]byte(row.ValuePlain), &envelope))
				envelope["fetched_at"] = time.Now().Add(-25 * time.Hour)
				stale, err := json.Marshal(envelope)
				mustF03(t, err)
				mustF03(t, db.DB.Model(&row).Update("value_plain", string(stale)).Error)
			}
			gate := make(chan struct{})
			var release sync.Once
			defer release.Do(func() { close(gate) })
			a.waitNext(gate)
			old := make(chan *httptest.ResponseRecorder, 1)
			go func() {
				method, path := http.MethodGet, "/ai/models"
				if scenario == "manual_refresh" {
					method, path = http.MethodPost, "/ai/models/refresh"
				}
				old <- r.request(method, path, r.ownerToken, nil)
			}()
			a.expect(t, http.MethodGet, "/models")
			revisionB := r.save(t, b.base(), f03KeyB, revisionA)
			got := f03Response(t, r.request(http.MethodGet, "/ai/models", r.ownerToken, nil), http.StatusOK)
			b.expect(t, http.MethodGet, "/models")
			if got["ai_config_revision"] != revisionB {
				t.Fatal("B fetch returned a stale revision")
			}
			expectedCacheRevision := revisionB
			if scenario == "miss" {
				// Return to A at a new revision while the first A fetch is still held.
				revisionA3 := r.save(t, a.base(), f03KeyA, revisionB)
				if revisionA3 == revisionA || revisionA3 == revisionB {
					t.Fatal("returning to A did not create a distinct revision")
				}
				fresh := f03Response(t, r.request(http.MethodGet, "/ai/models", r.ownerToken, nil), http.StatusOK)
				a.expect(t, http.MethodGet, "/models")
				if fresh["ai_config_revision"] != revisionA3 || fresh["source"] != "provider" || fresh["fetched_at"] == nil {
					t.Fatal("new A fetch did not publish its own cache")
				}
				expectedCacheRevision = revisionA3
			}
			before := r.cache(t)
			var published struct {
				Revision string `json:"revision"`
			}
			mustF03(t, json.Unmarshal([]byte(before.ValuePlain), &published))
			if published.Revision != expectedCacheRevision {
				t.Fatal("cache winner is not the latest admitted revision")
			}
			// A blocked before publication. Observe its conditional transaction
			// reach the already-committed tenant when the refresh is asynchronous.
			locked := make(chan struct{}, 1)
			const callback = "r164:old-cache-publish"
			if scenario == "stale_background" {
				mustF03(t, db.DB.Callback().Query().After("gorm:query").Register(callback, func(tx *gorm.DB) {
					if tx.Statement.Table == "tenants" && strings.Contains(tx.Statement.SQL.String(), "FOR UPDATE") {
						select {
						case locked <- struct{}{}:
						default:
						}
					}
				}))
				t.Cleanup(func() { _ = db.DB.Callback().Query().Remove(callback) })
			}
			release.Do(func() { close(gate) })
			oldReply := f03Response(t, <-old, http.StatusOK)
			if oldReply["ai_config_revision"] != revisionA {
				t.Fatal("A completion was mislabeled with a later revision")
			}
			if scenario != "stale_background" && oldReply["fetched_at"] != nil {
				t.Fatal("stale synchronous work claimed durable cache publication")
			}
			if scenario == "stale_background" {
				select {
				case <-locked:
				case <-time.After(8 * time.Second):
					t.Fatal("old background work never reached the stale-publication gate")
				}
				mustF03(t, aisettings.SaveBatch(context.Background(), db.DB, r.tenant, "true", "5"))
			}
			if after := r.cache(t); before.ValuePlain != after.ValuePlain {
				t.Fatal("A completion overwrote the new-revision cache")
			}
		})
	}
	t.Run("matching_cache_hit", func(t *testing.T) {
		r := newF03Rig(t)
		revision := r.save(t, a.base(), f03KeyA, "")
		f03Response(t, r.request(http.MethodGet, "/ai/models", r.ownerToken, nil), http.StatusOK)
		a.expect(t, http.MethodGet, "/models")
		cached := f03Response(t, r.request(http.MethodGet, "/ai/models", r.ownerToken, nil), http.StatusOK)
		if cached["source"] != "cache" || cached["ai_config_revision"] != revision || len(a.calls) != 0 {
			t.Fatal("matching cache hit did not reuse its own revision")
		}
	})
	t.Run("reflection_before_cache", func(t *testing.T) {
		r := newF03Rig(t)
		_ = r.save(t, a.base(), f03KeyA, "")
		f03Response(t, r.request(http.MethodGet, "/ai/models", r.ownerToken, nil), http.StatusOK)
		a.expect(t, http.MethodGet, "/models")
		if strings.Contains(r.cache(t).ValuePlain, f03KeyA) {
			t.Fatal("reflected marker was persisted in the catalog cache")
		}
		f03Response(t, r.request(http.MethodGet, "/ai/models", r.ownerToken, nil), http.StatusOK)
	})
	if len(a.calls) != 0 || len(b.calls) != 0 {
		t.Fatal("unexpected catalog sink traffic")
	}
	fmt.Println("R164-WITNESS catalog_cache_revision_overlap")
	fmt.Println("R164-WITNESS catalog_cache_privacy")
}
