package engine

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/aisettings"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
)

const r164RegressionCipherKey = "12345678901234567890123456789012"

// Install matching authenticated binding metadata around deliberately corrupt key
// bytes so the old decrypt-failure regression still reaches key decryption.
func seedR164Undecryptable(t *testing.T, f *incFixture, ciphertext []byte) {
	t.Helper()
	saved, err := aisettings.Save(context.Background(), db.DB, f.tenantID, r164RegressionCipherKey,
		aisettings.Input{Provider: "openai", APIKey: "fixture-r164-undecryptable"}) // cvf-allow-secret-fixture
	if err != nil {
		t.Fatal("could not create initial bound regression state")
	}
	metadata, err := json.Marshal(struct {
		Tenant, Provider, Endpoint, Revision string
		Digest                               [sha256.Size]byte
	}{f.tenantID, saved.Provider, saved.EffectiveBaseURL, saved.Revision, sha256.Sum256(ciphertext)})
	if err != nil {
		t.Fatal("could not encode synthetic authenticated binding")
	}
	encrypted, err := pkg.Encrypt(metadata, r164RegressionCipherKey)
	if err != nil {
		t.Fatal("could not encrypt synthetic binding")
	}
	f.exec(t, "UPDATE app_settings SET value_encrypted = ? WHERE tenant_id = ? AND setting_key = 'ai_api_key'", ciphertext, f.tenantID)
	f.exec(t, "UPDATE app_settings SET value_encrypted = ? WHERE tenant_id = ? AND setting_key = 'ai_key_binding'", encrypted, f.tenantID)
}

func TestR164AnalyzerUsesOneBoundSnapshotAcrossSave(t *testing.T) {
	f := setupIncFixture(t, false, "qc_analysis")
	f.twoConvs(t)
	job := f.job(t)
	trapJobNotifications(t)
	const keyA, keyB = "fixture-r164-analyzer-alpha", "fixture-r164-analyzer-beta"
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	gate := make(chan struct{})
	var release sync.Once
	defer release.Do(func() { close(gate) })
	started, live, peak := 0, 0, 0
	t.Cleanup(func() {
		if live != 0 {
			t.Fatal("synthetic Analyzer listeners remain active")
		}
		fmt.Printf("R164-LISTENERS analyzer_snapshot %d %d\n", started, peak)
	})

	newSink := func(key string, hold bool) (string, chan bool) {
		events := make(chan bool, 8)
		var first sync.Once
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			events <- (req.Method == http.MethodPost && req.URL.Path == "/engine/v1/chat/completions" &&
				req.Header.Get("Authorization") == "Bearer "+key)
			if hold {
				first.Do(func() {
					select {
					case <-gate:
					case <-req.Context().Done():
					}
				})
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": key,
				"usage": map[string]int{"prompt_tokens": 20, "completion_tokens": 10},
				"choices": []map[string]any{{"message": map[string]string{
					"content": `{"verdict":"PASS","score":95,"review":"Tot.","summary":"Dat.","violations":[]}`,
				}}},
			})
		}))
		started++
		live++
		peak = max(peak, live)
		t.Cleanup(func() {
			server.Close()
			live--
		})
		addr, ok := server.Listener.Addr().(*net.TCPAddr)
		if !ok || !addr.IP.IsLoopback() || live > 2 {
			t.Fatal("Analyzer sink must use loopback within the listener cap")
		}
		return server.URL + "/engine/v1", events
	}
	a, aCalls := newSink(keyA, true)
	b, bCalls := newSink(keyB, false)
	observe := func(stream <-chan bool) {
		t.Helper()
		select {
		case matched := <-stream:
			if !matched {
				t.Fatal("Analyzer used an unexpected method, endpoint path or credential")
			}
		case <-ctx.Done():
			t.Fatal("expected Analyzer loopback request was not observed")
		}
	}
	analyzer := NewAnalyzer(&config.Config{EncryptionKey: r164RegressionCipherKey, AIMaxTokens: 64})
	f.exec(t, "INSERT INTO app_settings (id, tenant_id, setting_key, value_plain, created_at, updated_at) VALUES (?, ?, 'ai_api_key', ?, NOW(), NOW())",
		pkg.NewUUID(), f.tenantID, keyA)
	legacyRun, err := analyzer.RunJob(ctx, job)
	if err == nil || legacyRun == nil || legacyRun.Status != "error" || len(aCalls) != 0 || len(bCalls) != 0 {
		t.Fatal("eligible legacy-key run did not stop before sending")
	}
	revisionA, err := aisettings.Save(ctx, db.DB, f.tenantID, r164RegressionCipherKey,
		aisettings.Input{Provider: "openai", BaseURL: &a, APIKey: keyA})
	if err != nil {
		t.Fatal("could not bind snapshot A")
	}
	type outcome struct {
		run *models.JobRun
		err error
	}
	old := make(chan outcome, 1)
	go func() {
		run, err := analyzer.RunJobFull(ctx, job)
		old <- outcome{run, err}
	}()
	observe(aCalls)
	_, err = aisettings.Save(ctx, db.DB, f.tenantID, r164RegressionCipherKey,
		aisettings.Input{Provider: "openai", BaseURL: &b, APIKey: keyB, ExpectedRevision: revisionA.Revision})
	if err != nil {
		t.Fatal("could not update settings while A was running")
	}
	release.Do(func() { close(gate) })
	observe(aCalls)
	prior := <-old
	if prior.err != nil || prior.run == nil || prior.run.Status != "success" || len(bCalls) != 0 {
		t.Fatal("eligible A run did not complete using only the captured A settings")
	}
	run, err := analyzer.RunJobFull(ctx, job)
	if err != nil || run == nil || run.Status != "success" {
		t.Fatal("follow-up eligible B run did not complete")
	}
	observe(bCalls)
	observe(bCalls)
	if len(aCalls) != 0 || len(bCalls) != 0 {
		t.Fatal("eligible Analyzer runs sent unexpected requests")
	}
	var billing []models.AIUsageLog
	if err := db.DB.Where("job_run_id IN ?", []string{prior.run.ID, run.ID}).Find(&billing).Error; err != nil || len(billing) != 4 {
		t.Fatal("did not observe expected bounded usage records")
	}
	for _, entry := range billing {
		if entry.Model != "gpt-5" || entry.Provider != "openai" {
			t.Fatal("Analyze response metadata bypassed the safe saved model")
		}
	}
	fmt.Println("R164-WITNESS eligible_analyzer_snapshot_overlap")
}
