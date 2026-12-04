package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
)

// TestR162DemoNativeRollback verifies a real SQL failure after earlier writes
// leaves both the data and its import provenance unchanged.
func TestR162DemoNativeRollback(t *testing.T) {
	for _, scenario := range []struct {
		name, event, table, condition string
		importing                     bool
	}{
		{"last-import-insert", "INSERT", "ai_usage_logs", "NEW.tenant_id", true},
		{"mid-reset-delete", "DELETE", "messages", "OLD.tenant_id", false},
		{"last-reset-settings", "UPDATE", "tenants", "OLD.id", false},
		{"last-import-settings", "UPDATE", "tenants", "OLD.id", true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			r := newDemoRig(t, "{}")
			witness := ""
			if !scenario.importing {
				witness, _ = r.imported(t)
			}
			trigger := "r162_rollback_" + strings.ReplaceAll(pkg.NewUUID(), "-", "")
			// Owned fixture UUIDs and fixed identifiers only. The error is
			// checked through HTTP and never includes the native marker.
			ddl := fmt.Sprintf("CREATE TRIGGER %s BEFORE %s ON %s FOR EACH ROW BEGIN IF %s = '%s' THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'synthetic SQL marker'; END IF; END",
				trigger, scenario.event, scenario.table, scenario.condition, r.tenant)
			demoExec(t, r, ddl)
			t.Cleanup(func() { demoExec(t, r, "DROP TRIGGER IF EXISTS "+trigger) })
			hit := false
			capture := func(tx *gorm.DB) {
				if tx.Error != nil && strings.Contains(tx.Error.Error(), "synthetic SQL marker") {
					hit = true
				}
			}
			switch scenario.event {
			case "INSERT":
				callbacks := r.db.Callback().Create()
				if err := callbacks.After("gorm:create").Register(trigger, capture); err != nil {
					t.Fatal("could not register native insert failure observer")
				}
				t.Cleanup(func() { _ = callbacks.Remove(trigger) })
			case "DELETE":
				callbacks := r.db.Callback().Delete()
				if err := callbacks.After("gorm:delete").Register(trigger, capture); err != nil {
					t.Fatal("could not register native delete failure observer")
				}
				t.Cleanup(func() { _ = callbacks.Remove(trigger) })
			case "UPDATE":
				callbacks := r.db.Callback().Update()
				if err := callbacks.After("gorm:update").Register(trigger, capture); err != nil {
					t.Fatal("could not register native settings failure observer")
				}
				t.Cleanup(func() { _ = callbacks.Remove(trigger) })
			}
			before := demoReadback(t, r)
			if scenario.importing {
				checkDemoReply(t, r.call(http.MethodPost, "/demo/import", nil), http.StatusInternalServerError, "import_demo_data_failed")
			} else {
				checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusInternalServerError, "reset_demo_data_failed")
			}
			if !hit {
				t.Fatal("the request did not reach the injected SQL failure")
			}
			if !reflect.DeepEqual(before, demoReadback(t, r)) {
				t.Fatal("native failure changed the workspace or manifest")
			}
			// Healthy retry after clearing only the injected failure proves
			// the request could otherwise reach and commit the operation.
			demoExec(t, r, "DROP TRIGGER "+trigger)
			if scenario.importing {
				r.imported(t)
			} else {
				checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusOK, "reset")
			}
		})
	}
}

// TestImportDemoDataStoresNoInventedConfidence covers CCMAI-RUNTIME-005 for the
// demo writer: demo rows are invented, not model output, so every seeded
// result must store confidence NULL with basis "unavailable" and serialize
// without a number. Before the tranche, demo rows stored 0.92/0.88/0.90 and a
// random 0.85-0.99 for tags.
func TestImportDemoDataStoresNoInventedConfidence(t *testing.T) {
	connectChannelsTestDB(t)
	tenantID := "demoimp-" + pkg.NewUUID()[:8]
	if err := db.DB.Exec(`INSERT INTO tenants (id, name, slug, settings, created_at, updated_at) VALUES (?, 'Demo Import Test', ?, '{}', NOW(), NOW())`, tenantID, tenantID).Error; err != nil {
		t.Fatalf("fixture tenant: %v", err)
	}
	t.Cleanup(func() {
		for _, table := range []string{"job_results", "analysis_snapshots", "ai_usage_logs", "messages", "conversations", "job_runs", "jobs", "channels", "activity_logs"} {
			db.DB.Exec("DELETE FROM "+table+" WHERE tenant_id = ?", tenantID)
		}
		db.DB.Exec("DELETE FROM tenants WHERE id = ?", tenantID)
	})

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Set("tenant_id", tenantID)
	c.Request = httptest.NewRequest("POST", "/api/v1/demo/import", nil)
	ImportDemoData(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("ImportDemoData status %d, body %s", rec.Code, rec.Body.String())
	}

	type row struct {
		ResultType      string
		Confidence      *float64
		ConfidenceBasis *string
	}
	var rows []row
	if err := db.DB.Raw("SELECT result_type, confidence, confidence_basis FROM job_results WHERE tenant_id = ?", tenantID).Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	types := map[string]int{}
	for _, r := range rows {
		types[r.ResultType]++
		if r.Confidence != nil || r.ConfidenceBasis == nil || *r.ConfidenceBasis != models.ConfidenceBasisUnavailable {
			t.Fatalf("demo %s stored confidence=%v basis=%v, want NULL/unavailable", r.ResultType, r.Confidence, r.ConfidenceBasis)
		}
	}
	for _, want := range []string{"conversation_evaluation", "qc_violation", "classification_tag"} {
		if types[want] == 0 {
			t.Fatalf("demo seeded no %s rows (%v); test would be vacuous", want, types)
		}
	}

	var loaded []models.JobResult
	if err := db.DB.Where("tenant_id = ? AND result_type = ?", tenantID, "classification_tag").Find(&loaded).Error; err != nil {
		t.Fatal(err)
	}
	for _, r := range loaded {
		b, _ := json.Marshal(r)
		var m map[string]interface{}
		json.Unmarshal(b, &m)
		if m["confidence"] != nil || m["confidence_basis"] != models.ConfidenceBasisUnavailable {
			t.Fatalf("demo tag serialized confidence=%v basis=%v", m["confidence"], m["confidence_basis"])
		}
	}
}

// TestImportDemoDataPlacesNothingInTheFuture covers CCMAI-UX-001a (finding
// UX-01): with "today" pinned to 07:30 in Vietnam, same-day demo conversations
// used to be scheduled up to 20:00 that day (and, via UTC midnight truncation,
// even later), so the dashboard showed negative "minutes ago". Every demo
// conversation must now start between 08:00 and 20:00 Vietnam time and end,
// with its results, before the demo runs start and finish.
func TestImportDemoDataPlacesNothingInTheFuture(t *testing.T) {
	connectChannelsTestDB(t)
	fixedNow := time.Date(2026, 9, 28, 0, 30, 0, 0, time.UTC) // 07:30 at UTC+07:00
	prevNow := demoNow
	demoNow = func() time.Time { return fixedNow }
	t.Cleanup(func() { demoNow = prevNow })

	tenantID := "demotime-" + pkg.NewUUID()[:8]
	if err := db.DB.Exec(`INSERT INTO tenants (id, name, slug, settings, created_at, updated_at) VALUES (?, 'Demo Time Test', ?, '{}', NOW(), NOW())`, tenantID, tenantID).Error; err != nil {
		t.Fatalf("fixture tenant: %v", err)
	}
	t.Cleanup(func() {
		for _, table := range []string{"job_results", "analysis_snapshots", "ai_usage_logs", "messages", "conversations", "job_runs", "jobs", "channels", "activity_logs"} {
			db.DB.Exec("DELETE FROM "+table+" WHERE tenant_id = ?", tenantID)
		}
		db.DB.Exec("DELETE FROM tenants WHERE id = ?", tenantID)
	})

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Set("tenant_id", tenantID)
	c.Request = httptest.NewRequest("POST", "/api/v1/demo/import", nil)
	ImportDemoData(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("ImportDemoData status %d, body %s", rec.Code, rec.Body.String())
	}

	runsStart := fixedNow.Add(-2 * time.Hour)
	runsFinish := fixedNow.Add(-30 * time.Minute)

	var convs []models.Conversation
	if err := db.DB.Where("tenant_id = ?", tenantID).Find(&convs).Error; err != nil {
		t.Fatal(err)
	}
	if len(convs) == 0 {
		t.Fatal("demo seeded no conversations; test would be vacuous")
	}
	vn := time.FixedZone("ICT", 7*60*60)
	for _, cv := range convs {
		start := cv.CreatedAt.In(vn)
		if start.Hour() < 8 || start.Hour() > 20 {
			t.Fatalf("conversation %s starts at %s, outside 08:00-20:00 Vietnam time", cv.ID, start.Format(time.RFC3339))
		}
		if cv.LastMessageAt == nil || cv.LastMessageAt.After(runsStart) {
			t.Fatalf("conversation %s last message %v is not before the demo runs start %s", cv.ID, cv.LastMessageAt, runsStart)
		}
	}

	count := func(sql string, args ...interface{}) int64 {
		var n int64
		if err := db.DB.Raw(sql, args...).Scan(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count("SELECT COUNT(*) FROM messages WHERE tenant_id = ? AND sent_at > ?", tenantID, runsStart); n != 0 {
		t.Fatalf("%d demo messages are later than the demo runs start", n)
	}
	if n := count("SELECT COUNT(*) FROM job_results WHERE tenant_id = ? AND created_at > ?", tenantID, runsFinish); n != 0 {
		t.Fatalf("%d demo results are later than the demo runs finish", n)
	}
	if n := count("SELECT COUNT(*) FROM job_results WHERE tenant_id = ?", tenantID); n == 0 {
		t.Fatal("demo seeded no results; test would be vacuous")
	}
}
