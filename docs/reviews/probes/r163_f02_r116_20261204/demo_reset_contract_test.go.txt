package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api/middleware"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/engine"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
)

type demoRig struct {
	tenant, owner, member string
	router                http.Handler
	db                    *gorm.DB
}

type demoReply struct {
	Status       string `json:"status"`
	Error        string `json:"error"`
	ResetState   string `json:"reset_state"`
	ResetWitness string `json:"reset_witness"`
}

func newDemoRig(t *testing.T, settings string) *demoRig {
	t.Helper()
	connectChannelsTestDB(t)
	quiet := db.DB.Session(&gorm.Session{Logger: logger.Discard})
	verifyDemoDDL(t, quiet)
	tenant := models.Tenant{ID: pkg.NewUUID(), Name: "Demo reset synthetic", Slug: pkg.NewUUID(), Settings: settings}
	if err := quiet.Create(&tenant).Error; err != nil {
		t.Fatalf("could not seed synthetic tenant (%T)", err)
	}
	t.Cleanup(func() {
		for _, table := range demoTenantTables {
			if result := quiet.Table(table).Where("tenant_id = ?", tenant.ID).Delete(&struct{ ID string }{}); result.Error != nil {
				t.Errorf("synthetic cleanup failed for %s", table)
			}
		}
		if quiet.Delete(&tenant).Error != nil {
			t.Error("synthetic tenant cleanup failed")
		}
	})

	middleware.SetJWTSecret("invented-r162-test-only-jwt")
	t.Cleanup(func() { middleware.SetJWTSecret("") })
	r := &demoRig{tenant: tenant.ID, db: quiet}
	for _, actor := range []struct {
		role  string
		token *string
	}{{"owner", &r.owner}, {"member", &r.member}} {
		user := models.User{ID: pkg.NewUUID(), Name: "Synthetic actor", PasswordHash: "synthetic"}
		user.Email = user.ID + "@example.invalid"
		if quiet.Create(&user).Error != nil || quiet.Create(&models.UserTenant{UserID: user.ID, TenantID: tenant.ID, Role: actor.role}).Error != nil {
			t.Fatal("could not seed synthetic actor")
		}
		t.Cleanup(func() {
			if quiet.Where("user_id = ?", user.ID).Delete(&models.UserTenant{}).Error != nil || quiet.Delete(&user).Error != nil {
				t.Error("synthetic user cleanup failed")
			}
		})
		var err error
		*actor.token, err = middleware.GenerateAccessToken(user.ID, user.Email, false)
		if err != nil {
			t.Fatal("could not mint synthetic JWT")
		}
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	group := router.Group("/tenants/:tenantId", middleware.JWTAuth(), middleware.TenantContext())
	group.GET("/demo/status", GetDemoStatus)
	group.POST("/demo/import", middleware.RequireRole("owner", "admin"), ImportDemoData)
	group.DELETE("/demo/reset", middleware.RequireRole("owner", "admin"), ResetDemoData)
	group.POST("/jobs", middleware.RequirePermission("jobs", "w"), CreateJob)
	group.PUT("/jobs/:jobId", middleware.RequirePermission("jobs", "w"), UpdateJob)
	group.POST("/channels", middleware.RequirePermission("channels", "w"), CreateChannel)
	r.router = router
	return r
}

var demoTenantTables = []string{
	"intervention_executions", "intervention_cases", "notification_delivery_receipts", "notification_delivery_manifests",
	"notification_logs", "job_results", "ai_usage_logs", "analysis_snapshots", "messages", "job_runs",
	"conversations", "jobs", "channels", "activity_logs", "app_settings", "user_tenants",
}

func verifyDemoDDL(t *testing.T, quiet *gorm.DB) {
	t.Helper()
	tables := []string{"channels", "conversations", "messages", "jobs", "job_runs", "job_results", "ai_usage_logs", "tenants",
		"analysis_snapshots", "notification_logs", "notification_delivery_manifests", "notification_delivery_receipts", "intervention_cases"}
	var engines []struct {
		TableName string
		Engine    string
	}
	err := quiet.Raw(`SELECT TABLE_NAME AS table_name, ENGINE AS engine FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME IN ?`, tables).Scan(&engines).Error
	if err != nil || len(engines) != len(tables) {
		t.Fatal("could not establish exact native InnoDB fixture tables")
	}
	for _, actual := range engines {
		if actual.Engine != "InnoDB" {
			t.Fatalf("unexpected storage engine for %s", actual.TableName)
		}
	}

	var keys []struct {
		TableName, ColumnName, ReferencedTableName, ReferencedColumnName, DeleteRule string
	}
	if err := quiet.Raw(`SELECT k.TABLE_NAME AS table_name, k.COLUMN_NAME AS column_name,
		k.REFERENCED_TABLE_NAME AS referenced_table_name, k.REFERENCED_COLUMN_NAME AS referenced_column_name, r.DELETE_RULE AS delete_rule
		FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r
		ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME AND r.TABLE_NAME = k.TABLE_NAME
		WHERE k.TABLE_SCHEMA = DATABASE() AND k.REFERENCED_TABLE_NAME IN ('tenants','channels','conversations','jobs','job_runs','messages','job_results','ai_usage_logs')`).
		Scan(&keys).Error; err != nil {
		t.Fatal("could not read fixture foreign keys")
	}
	want := map[string]string{
		"channels.tenant_id": "tenants", "conversations.channel_id": "channels", "messages.conversation_id": "conversations",
		"jobs.tenant_id": "tenants", "job_runs.job_id": "jobs",
	}
	seen := make(map[string]bool, len(want))
	deleting := []string{"channels", "conversations", "messages", "jobs", "job_runs", "job_results", "ai_usage_logs"}
	for _, key := range keys {
		name := key.TableName + "." + key.ColumnName
		if slices.Contains(deleting, key.ReferencedTableName) || slices.Contains(deleting, key.TableName) {
			if want[name] != key.ReferencedTableName || key.ReferencedColumnName != "id" ||
				(key.DeleteRule != "RESTRICT" && key.DeleteRule != "NO ACTION") {
				t.Fatalf("unexpected native delete edge %s -> %s (%s)", name, key.ReferencedTableName, key.DeleteRule)
			}
			seen[name] = true
		}
	}
	for expected := range want {
		if !seen[expected] {
			t.Fatalf("fixture is missing expected parent constraint %s", expected)
		}
	}
	var collations []struct {
		TableName     string
		CollationName string
	}
	if err := quiet.Raw(`SELECT TABLE_NAME AS table_name, COLLATION_NAME AS collation_name
		FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE()
		AND ((TABLE_NAME = 'channels' AND COLUMN_NAME = 'id') OR
		     (TABLE_NAME = 'conversations' AND COLUMN_NAME = 'channel_id'))`).Scan(&collations).Error; err != nil ||
		len(collations) != 2 || collations[0].CollationName == "" || collations[0].CollationName != collations[1].CollationName {
		t.Fatal("channel ID and analyzer lookup do not share the expected SQL collation")
	}
	var indexes []struct {
		IndexName  string
		ColumnName string
	}
	wantIndexes := map[string]string{
		"idx_channel_tenant_active": "tenant_id", "idx_conv_channel": "channel_id", "idx_msg_conv_time": "conversation_id",
		"idx_job_tenant_active": "tenant_id", "idx_jobrun_job_started": "job_id", "idx_result_run": "job_run_id",
		"idx_snapshot_run_conv": "job_run_id",
	}
	if err := quiet.Raw(`SELECT INDEX_NAME AS index_name, COLUMN_NAME AS column_name
		FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND SEQ_IN_INDEX = 1
		AND INDEX_NAME IN ('idx_channel_tenant_active','idx_conv_channel','idx_msg_conv_time','idx_job_tenant_active',
			'idx_jobrun_job_started','idx_result_run','idx_snapshot_run_conv')`).Scan(&indexes).Error; err != nil {
		t.Fatal("could not read fixture index anchors")
	}
	for _, index := range indexes {
		if wantIndexes[index.IndexName] != index.ColumnName {
			t.Fatalf("unexpected leading column for fixture index %s", index.IndexName)
		}
		delete(wantIndexes, index.IndexName)
	}
	if len(wantIndexes) != 0 {
		t.Fatalf("missing expected fixture index anchors: %v", wantIndexes)
	}
	t.Log("native DDL confirmed InnoDB and five expected restrictive foreign keys")
}

func (r *demoRig) request(ctx context.Context, method, path, token string, body any, matches ...string) *httptest.ResponseRecorder {
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequestWithContext(ctx, method, "/tenants/"+r.tenant+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	for _, value := range matches {
		req.Header.Add("If-Match", value)
	}
	rec := httptest.NewRecorder()
	r.router.ServeHTTP(rec, req)
	return rec
}

func (r *demoRig) call(method, path string, body any, matches ...string) *httptest.ResponseRecorder {
	return r.request(context.Background(), method, path, r.owner, body, matches...)
}

func checkDemoReply(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) demoReply {
	t.Helper()
	var reply demoReply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatalf("invalid reply (HTTP %d)", rec.Code)
	}
	if rec.Code != status || (code != "" && reply.Status != code && reply.Error != code) {
		t.Fatalf("HTTP %d status=%q error=%q, expected HTTP %d %q", rec.Code, reply.Status, reply.Error, status, code)
	}
	if strings.Contains(rec.Body.String(), demoManifestKey) || strings.Contains(rec.Body.String(), "tenant_id") || strings.Contains(rec.Body.String(), "synthetic SQL marker") {
		t.Fatal("reply exposed private provenance or a database error")
	}
	return reply
}

func (r *demoRig) imported(t *testing.T) (string, *demoManifest) {
	t.Helper()
	checkDemoReply(t, r.call(http.MethodPost, "/demo/import", nil), http.StatusOK, "")
	rec := r.call(http.MethodGet, "/demo/status", nil)
	reply := checkDemoReply(t, rec, http.StatusOK, "")
	if reply.ResetState != "ready" || !demoHex(reply.ResetWitness) || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("status did not return a ready opaque witness with no-store")
	}
	var tenant models.Tenant
	if r.db.Where("id = ?", r.tenant).Take(&tenant).Error != nil {
		t.Fatal("could not read fixture settings")
	}
	_, _, manifest, err := readDemoSettings(tenant.Settings, r.tenant)
	if err != nil || manifest.Witness != reply.ResetWitness {
		t.Fatal("status witness does not bind the current manifest")
	}
	return fmt.Sprintf("%q", reply.ResetWitness), manifest
}

func demoReadback(t *testing.T, r *demoRig) map[string][]map[string]any {
	t.Helper()
	state := make(map[string][]map[string]any, len(demoTenantTables)+1)
	for _, table := range append(slices.Clone(demoTenantTables), "tenants") {
		filter, order := "tenant_id", "id"
		if table == "tenants" {
			filter = "id"
		}
		if table == "user_tenants" {
			order = "user_id"
		}
		var rows []map[string]any
		if err := r.db.Table(table).Where(filter+" = ?", r.tenant).Order(order).Find(&rows).Error; err != nil {
			t.Fatalf("readback failed for %s", table)
		}
		state[table] = rows
	}
	return state
}

func demoExec(t *testing.T, r *demoRig, sql string, args ...any) {
	t.Helper()
	if err := r.db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("synthetic fixture statement failed (%T)", err)
	}
}

func (r *demoRig) execution(t *testing.T, job, run, conversation string) {
	t.Helper()
	demoExec(t, r, `INSERT INTO intervention_executions
		(id,tenant_id,case_id,job_id,conversation_id,request_id,revision_id,grant_id,run_id,actor_id,body_hash,
		original_run_id,original_snapshot_id,original_snapshot_digest,snapshot_id,snapshot_digest,manifest_digest,
		expected_case_version,claimed_case_version,config_ref,state,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,'fixture',?,?,'fixture',?,'fixture','fixture',1,1,'fixture','TEST_HOLD',NOW(),NOW())`,
		pkg.NewUUID(), r.tenant, pkg.NewUUID(), job, conversation, pkg.NewUUID(), pkg.NewUUID(), pkg.NewUUID(), pkg.NewUUID(),
		pkg.NewUUID(), run, pkg.NewUUID(), pkg.NewUUID())
}

func (r *demoRig) realRows(t *testing.T) (channel, conv, result, job, run string) {
	t.Helper()
	channel, conv, result, job, run = pkg.NewUUID(), pkg.NewUUID(), pkg.NewUUID(), pkg.NewUUID(), pkg.NewUUID()
	inputs, _ := json.Marshal([]string{channel})
	demoExec(t, r, `INSERT INTO channels (id,tenant_id,channel_type,name,external_id,credentials_encrypted,metadata,created_at,updated_at)
		VALUES (?,?,'facebook','Coffee Facebook','synthetic-real',X'00','{}',NOW(),NOW())`, channel, r.tenant)
	demoExec(t, r, `INSERT INTO conversations (id,tenant_id,channel_id,external_conversation_id,customer_name,created_at,updated_at)
		VALUES (?,?,?,'synthetic-conversation','Synthetic preserved',NOW(),NOW())`, conv, r.tenant, channel)
	demoExec(t, r, `INSERT INTO messages (id,tenant_id,conversation_id,external_message_id,sender_type,content,attachments,sent_at,created_at)
		VALUES (?,?,?,'synthetic-message','customer','Preserved fixture','[]',NOW(),NOW())`, pkg.NewUUID(), r.tenant, conv)
	demoExec(t, r, `INSERT INTO jobs (id,tenant_id,name,job_type,input_channel_ids,outputs,created_at,updated_at)
		VALUES (?,?,'Synthetic independent job','qc_analysis',?,'[]',NOW(),NOW())`, job, r.tenant, string(inputs))
	demoExec(t, r, `INSERT INTO job_runs (id,tenant_id,job_id,started_at,status,created_at)
		VALUES (?,?,?,NOW(),'success',NOW())`, run, r.tenant, job)
	snapshot := pkg.NewUUID()
	demoExec(t, r, `INSERT INTO analysis_snapshots (id,tenant_id,job_run_id,conversation_id,schema_version,digest,coverage,coverage_reasons,message_count,manifest,created_at)
		VALUES (?,?,?,?,'fixture','fixture','complete','[]',1,'{}',NOW())`, snapshot, r.tenant, run, conv)
	demoExec(t, r, `INSERT INTO job_results (id,tenant_id,job_run_id,conversation_id,analysis_snapshot_id,result_type,detail,created_at)
		VALUES (?,?,?,?,?,'qc_violation','{}',NOW())`, result, r.tenant, run, conv, snapshot)
	demoExec(t, r, `INSERT INTO ai_usage_logs (id,tenant_id,job_id,job_run_id,provider,input_tokens,created_at)
		VALUES (?,?,?,?,'synthetic',17,NOW())`, pkg.NewUUID(), r.tenant, job, run)
	demoExec(t, r, `INSERT INTO notification_logs (id,tenant_id,job_id,job_run_id,channel_type,recipient,body,status,sent_at,created_at)
		VALUES (?,?,?,?,'email','fixture@example.invalid','fixture','sent',NOW(),NOW())`, pkg.NewUUID(), r.tenant, job, run)
	r.interventionCase(t, job, run, conv, &snapshot)
	return
}

func (r *demoRig) interventionCase(t *testing.T, job, run, conversation string, snapshot *string) {
	t.Helper()
	demoExec(t, r, `INSERT INTO intervention_cases
		(id,tenant_id,job_id,run_id,conversation_id,snapshot_id,use_case,version,eligibility,execution,disposition,
		work_state,actor_id,policy_version,prompt_version,schema_version,created_at,updated_at)
		VALUES (?,?,?,?,?,?,'synthetic',1,'fixture','fixture','fixture','fixture',?,'fixture','fixture','fixture',NOW(),NOW())`,
		pkg.NewUUID(), r.tenant, job, run, conversation, snapshot, pkg.NewUUID())
}

func TestR162DemoMixedPreservesRowsAndIdempotence(t *testing.T) {
	const marker = "synthetic-r162-settings-log-marker"
	r := newDemoRig(t, `{"profile":{"language":"vi","wide":9007199254740993},"private_example":"`+marker+`"}`)
	var trace bytes.Buffer
	originalDB := db.DB
	db.DB = originalDB.Session(&gorm.Session{Logger: logger.New(log.New(&trace, "", 0), logger.Config{LogLevel: logger.Info})})
	t.Cleanup(func() { db.DB = originalDB })
	var available int
	if err := db.DB.Raw("SELECT 1 AS r162_trace_control").Scan(&available).Error; err != nil || !strings.Contains(trace.String(), "r162_trace_control") {
		t.Fatal("could not observe an ordinary SQL statement in the test logger")
	}
	witness, manifest := r.imported(t)
	_, realConversation, _, realJob, realRun := r.realRows(t)
	r.execution(t, realJob, realRun, realConversation)
	other := models.Tenant{ID: pkg.NewUUID(), Slug: pkg.NewUUID(), Name: "Demo reset synthetic", Settings: "{}"}
	if err := r.db.Create(&other).Error; err != nil {
		t.Fatal("could not seed a second workspace")
	}
	t.Cleanup(func() { r.db.Delete(&other) })
	demoExec(t, r, "INSERT INTO app_settings (id,tenant_id,setting_key,value_plain,created_at,updated_at) VALUES (?,?,?, ?, NOW(), NOW())",
		pkg.NewUUID(), r.tenant, "synthetic_non_demo_key", "synthetic kept value")
	demoExec(t, r, "INSERT INTO activity_logs (id,tenant_id,action,created_at) VALUES (?,?,'record.synthetic',NOW())", pkg.NewUUID(), r.tenant)
	checkDemoReply(t, r.request(context.Background(), http.MethodDelete, "/demo/reset", r.member, nil, witness),
		http.StatusForbidden, "insufficient_role")
	checkDemoReply(t, r.request(context.Background(), http.MethodDelete, "/demo/reset", r.owner+"x", nil, witness),
		http.StatusUnauthorized, "")

	for _, headers := range [][]string{nil, {"*"}, {"W/" + witness}, {witness + "," + witness}, {witness, witness}, {"\"short\""}} {
		checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, headers...), http.StatusBadRequest, "invalid_demo_reset_witness")
	}
	before := demoReadback(t, r)
	ids := manifest.ids()
	owned := map[string][]string{"channels": ids.channels, "conversations": ids.conversations, "messages": ids.messages,
		"jobs": ids.jobs, "job_runs": ids.runs, "job_results": ids.results, "ai_usage_logs": ids.usage}
	for table, selected := range owned {
		before[table] = slices.DeleteFunc(before[table], func(row map[string]any) bool {
			if id, ok := row["id"].([]byte); ok {
				return slices.Contains(selected, string(id))
			}
			return slices.Contains(selected, fmt.Sprint(row["id"]))
		})
	}
	checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusOK, "reset")
	after := demoReadback(t, r)
	for _, table := range demoTenantTables {
		if !reflect.DeepEqual(before[table], after[table]) {
			t.Errorf("reset changed rows beyond the current manifest in %s", table)
		}
	}
	var tenant models.Tenant
	if r.db.Where("id = ?", r.tenant).Take(&tenant).Error != nil || !strings.Contains(tenant.Settings, "9007199254740993") ||
		strings.Contains(tenant.Settings, demoMarkerKey) || strings.Contains(tenant.Settings, demoManifestKey) {
		t.Fatal("reset changed settings outside the demo keys")
	}
	var sibling models.Tenant
	if r.db.Where("id = ?", other.ID).Take(&sibling).Error != nil || sibling.Name != other.Name || sibling.Settings != other.Settings {
		t.Fatal("reset changed the sibling workspace")
	}
	checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusOK, "already_absent")
	if !reflect.DeepEqual(after, demoReadback(t, r)) {
		t.Fatal("idempotent reset mutated state")
	}
	if strings.Contains(trace.String(), marker) || strings.Contains(trace.String(), demoManifestKey) {
		t.Fatal("credential-bearing settings or provenance appeared in the SQL logger")
	}
}

func TestR162DemoLegacyAndCorruptManifest(t *testing.T) {
	r := newDemoRig(t, `{"is_demo_data":true,"name":"untouched"}`)
	realChannel, _, _, _, _ := r.realRows(t)
	demoExec(t, r, "UPDATE channels SET is_demo_fixture = true WHERE id = ?", realChannel)
	witness := fmt.Sprintf("%q", strings.Repeat("a", 64))
	before := demoReadback(t, r)
	checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusConflict, "demo_provenance_unavailable")
	checkDemoReply(t, r.call(http.MethodPost, "/demo/import", nil), http.StatusConflict, "demo_provenance_unavailable")
	rec := r.call(http.MethodGet, "/demo/status", nil)
	reply := checkDemoReply(t, rec, http.StatusOK, "")
	if reply.ResetState != "provenance_unavailable" || reply.ResetWitness != "" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("legacy response exposed reset capability")
	}
	if !reflect.DeepEqual(before, demoReadback(t, r)) {
		t.Fatal("legacy requests changed data")
	}
	t.Run("manifest shape", func(t *testing.T) {
		other := newDemoRig(t, "{}")
		match, _ := other.imported(t)
		for _, expr := range []string{
			"JSON_SET(settings, '$.ccma_demo_import_v1.version', 2)",
			"JSON_SET(settings, '$.ccma_demo_import_v1.tenant_id', 'different-tenant')",
			"JSON_ARRAY_APPEND(settings, '$.ccma_demo_import_v1.channels', JSON_EXTRACT(settings, '$.ccma_demo_import_v1.channels[0]'))",
			"JSON_REMOVE(settings, '$.is_demo_data')",
		} {
			rows := demoReadback(t, other)
			original := rows["tenants"][0]["settings"]
			demoExec(t, other, "UPDATE tenants SET settings = "+expr+" WHERE id = ?", other.tenant)
			before := demoReadback(t, other)
			checkDemoReply(t, other.call(http.MethodDelete, "/demo/reset", nil, match), http.StatusConflict, "demo_provenance_unavailable")
			if !reflect.DeepEqual(before, demoReadback(t, other)) {
				t.Fatal("malformed manifest mutated workspace")
			}
			demoExec(t, other, "UPDATE tenants SET settings = ? WHERE id = ?", original, other.tenant)
		}
	})
}

func TestR162DemoInboundAndChangedRows(t *testing.T) {
	for _, scenario := range []string{"changed-message", "missing-result", "unverified-channel", "foreign-child", "busy-channel", "busy-run",
		"input", "collation-equivalent-input", "new-message", "result", "snapshot", "case", "delivery-set", "execution"} {
		t.Run(scenario, func(t *testing.T) {
			r := newDemoRig(t, "{}")
			match, manifest := r.imported(t)
			ids := manifest.ids()
			_, _, _, job, run := r.realRows(t)
			code := "demo_reset_conflict"
			switch scenario {
			case "changed-message":
				demoExec(t, r, "UPDATE messages SET content = 'changed' WHERE id = ?", ids.messages[0])
			case "missing-result":
				demoExec(t, r, "DELETE FROM job_results WHERE id = ?", ids.results[0])
			case "unverified-channel":
				demoExec(t, r, "UPDATE channels SET is_demo_fixture = false WHERE id = ?", ids.channels[0])
			case "foreign-child":
				demoExec(t, r, "UPDATE messages SET tenant_id = 'synthetic-misbound-tenant' WHERE id = ?", ids.messages[0])
				t.Cleanup(func() { demoExec(t, r, "UPDATE messages SET tenant_id = ? WHERE id = ?", r.tenant, ids.messages[0]) })
			case "busy-channel":
				demoExec(t, r, "UPDATE channels SET sync_run_id = ?, sync_lease_until = NOW(), last_sync_status = 'syncing' WHERE id = ?", pkg.NewUUID(), ids.channels[0])
			case "busy-run":
				demoExec(t, r, "UPDATE job_runs SET status = 'running' WHERE id = ?", ids.runs[0])
			case "input":
				demoExec(t, r, "UPDATE jobs SET input_channel_ids = JSON_ARRAY(?) WHERE id = ?", ids.channels[0], job)
			case "collation-equivalent-input":
				upper := strings.ToUpper(ids.channels[0])
				var matching int64
				if r.db.Model(&models.Channel{}).Where("id = ?", upper).Count(&matching).Error != nil || matching != 1 || upper == ids.channels[0] {
					t.Fatal("fixture did not exercise the native case-insensitive ID lookup")
				}
				demoExec(t, r, "UPDATE jobs SET input_channel_ids = JSON_ARRAY(?) WHERE id = ?", upper, job)
			case "new-message":
				demoExec(t, r, `INSERT INTO messages (id,tenant_id,conversation_id,external_message_id,sender_type,content_type,attachments,sent_at,created_at)
					VALUES (?,?,?,'extra','customer','text','[]',NOW(),NOW())`, pkg.NewUUID(), r.tenant, ids.conversations[0])
			case "result":
				demoExec(t, r, "INSERT INTO job_results (id,tenant_id,job_run_id,conversation_id,result_type,created_at) VALUES (?,?,?,?,'qc_violation',NOW())",
					pkg.NewUUID(), r.tenant, run, ids.conversations[0])
			case "snapshot":
				demoExec(t, r, `INSERT INTO analysis_snapshots (id,tenant_id,job_run_id,conversation_id,schema_version,digest,coverage,coverage_reasons,message_count,manifest,created_at)
					VALUES (?,?,?,?,'fixture','fixture','complete','[]',1,'{}',NOW())`, pkg.NewUUID(), r.tenant, run, ids.conversations[0])
			case "case":
				r.interventionCase(t, job, run, ids.conversations[0], nil)
			case "delivery-set":
				demoExec(t, r, `INSERT INTO notification_delivery_manifests (id,tenant_id,job_id,job_run_id,manifest_hash,configuration_hash,captured_result_ids,required_output_keys,created_at)
					VALUES (?,?,?,?,'fixture','fixture',JSON_ARRAY(?),'[]',NOW())`, pkg.NewUUID(), r.tenant, job, run, ids.results[0])
			case "execution":
				r.execution(t, job, run, ids.conversations[0])
				code = "intervention_history_in_use"
			}
			before := demoReadback(t, r)
			checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, match), http.StatusConflict, code)
			if !reflect.DeepEqual(before, demoReadback(t, r)) {
				t.Fatal("reset mutated data before reporting conflict")
			}
		})
	}
}

func TestR162DemoImportRaceAndStaleWitness(t *testing.T) {
	r := newDemoRig(t, "{}")
	start := make(chan struct{})
	replies := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			<-start
			replies <- r.call(http.MethodPost, "/demo/import", nil)
		}()
	}
	close(start)
	one, two := <-replies, <-replies
	if one.Code != http.StatusOK {
		one, two = two, one
	}
	checkDemoReply(t, one, http.StatusOK, "")
	checkDemoReply(t, two, http.StatusConflict, "tenant_has_data")
	old := checkDemoReply(t, r.call(http.MethodGet, "/demo/status", nil), http.StatusOK, "").ResetWitness
	checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, fmt.Sprintf("%q", old)), http.StatusOK, "reset")
	fresh, _ := r.imported(t)
	if fresh == fmt.Sprintf("%q", old) {
		t.Fatal("new import reused an earlier witness")
	}
	before := demoReadback(t, r)
	checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, fmt.Sprintf("%q", old)), http.StatusConflict, "demo_reset_conflict")
	if !reflect.DeepEqual(before, demoReadback(t, r)) {
		t.Fatal("stale reset deleted or modified the new import")
	}
	t.Run("channel-before-import", func(t *testing.T) { checkDemoChannelImportOrder(t, false) })
	t.Run("import-before-channel", func(t *testing.T) { checkDemoChannelImportOrder(t, true) })
}

func checkDemoChannelImportOrder(t *testing.T, importFirst bool) {
	t.Helper()
	r := newDemoRig(t, "{}")
	originalLoad := loadChannelSecurityConfig
	loadChannelSecurityConfig = func() (*config.Config, error) {
		return &config.Config{Env: "test", EncryptionKey: strings.Repeat("x", 32)}, nil
	}
	t.Cleanup(func() { loadChannelSecurityConfig = originalLoad })

	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	importCtx := context.WithValue(ctx, demoBarrierRole{}, "import")
	reached, attempted, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var holding, trying, releasing sync.Once
	unblock := func() { releasing.Do(func() { close(release) }) }
	defer unblock()
	hold := func() {
		holding.Do(func() {
			close(reached)
			select {
			case <-release:
			case <-ctx.Done():
			}
		})
	}
	arrive := func() { trying.Do(func() { close(attempted) }) }
	creations := r.db.Callback().Create()
	const name = "Synthetic concurrently created channel"
	if err := creations.Before("gorm:create").Register("r162:channel_before", func(tx *gorm.DB) {
		if importFirst {
			if tx.Statement.Context.Value(demoBarrierRole{}) == "import" && tx.Statement.Table == "channels" {
				hold()
			}
			if row, ok := tx.Statement.Dest.(*models.Channel); ok && row.Name == name {
				arrive()
			}
		}
	}); err != nil {
		t.Fatal("could not observe channel write arrival")
	}
	t.Cleanup(func() { _ = creations.Remove("r162:channel_before") })
	if err := creations.After("gorm:create").Before("gorm:commit_or_rollback_transaction").Register("r162:channel_after", func(tx *gorm.DB) {
		if row, ok := tx.Statement.Dest.(*models.Channel); !importFirst && ok && row.Name == name && tx.Error == nil {
			hold()
		}
	}); err != nil {
		t.Fatal("could not hold channel create until its parent FK is locked")
	}
	t.Cleanup(func() { _ = creations.Remove("r162:channel_after") })
	queries := r.db.Callback().Query()
	if err := queries.Before("gorm:query").Register("r162:import_tenant", func(tx *gorm.DB) {
		if !importFirst && tx.Statement.Context.Value(demoBarrierRole{}) == "import" && tx.Statement.Table == "tenants" {
			arrive()
		}
	}); err != nil {
		t.Fatal("could not observe import tenant lock arrival")
	}
	t.Cleanup(func() { _ = queries.Remove("r162:import_tenant") })

	postChannel := func() *httptest.ResponseRecorder {
		return r.request(ctx, http.MethodPost, "/channels", r.owner, gin.H{
			"name": name, "channel_type": "zalo_oa", "credentials": gin.H{"synthetic": true},
		})
	}
	postImport := func() *httptest.ResponseRecorder {
		return r.request(importCtx, http.MethodPost, "/demo/import", r.owner, nil)
	}
	first, second := postChannel, postImport
	firstResult, secondResult := make(chan *httptest.ResponseRecorder, 1), make(chan *httptest.ResponseRecorder, 1)
	if importFirst {
		first, second = postImport, postChannel
	}
	go func() { firstResult <- first() }()
	expectDemoBarrier(t, reached, "first channel/import writer")
	go func() { secondResult <- second() }()
	expectDemoBarrier(t, attempted, "second channel/import writer")
	unblock()
	firstReply, secondReply := <-firstResult, <-secondResult
	if importFirst {
		checkDemoReply(t, firstReply, http.StatusOK, "")
		if secondReply.Code != http.StatusCreated {
			t.Fatalf("channel after import returned HTTP %d", secondReply.Code)
		}
		witness := checkDemoReply(t, r.call(http.MethodGet, "/demo/status", nil), http.StatusOK, "").ResetWitness
		checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, fmt.Sprintf("%q", witness)), http.StatusOK, "reset")
	} else {
		if firstReply.Code != http.StatusCreated {
			t.Fatalf("channel before import returned HTTP %d", firstReply.Code)
		}
		checkDemoReply(t, secondReply, http.StatusConflict, "tenant_has_data")
	}
	var channels []models.Channel
	if r.db.Where("tenant_id = ?", r.tenant).Find(&channels).Error != nil || len(channels) != 1 ||
		channels[0].Name != name || channels[0].IsDemoFixture {
		t.Fatal("the concurrent independently created channel was not preserved")
	}
}

func TestR162DemoJobInputLegacyAndReservations(t *testing.T) {
	r := newDemoRig(t, "{}")
	witness, manifest := r.imported(t)
	ids := manifest.ids()
	realChannel, _, _, otherJob, _ := r.realRows(t)
	path := "/jobs/" + otherJob
	for _, wrong := range []any{nil, true, []any{nil}, []string{""}, map[string]any{"id": "x"}} {
		checkDemoReply(t, r.call(http.MethodPut, path, gin.H{"input_channel_ids": wrong}), http.StatusBadRequest, "invalid_job_input_channels")
	}
	dangling := pkg.NewUUID()
	demoExec(t, r, "UPDATE jobs SET input_channel_ids = JSON_ARRAY(?) WHERE id = ?", dangling, otherJob)
	var before models.Job
	if r.db.Where("id = ?", otherJob).Take(&before).Error != nil {
		t.Fatal("could not read legacy fixture")
	}
	wrapped, _ := json.Marshal([]string{dangling, dangling})
	checkDemoReply(t, r.call(http.MethodPut, path, gin.H{"input_channel_ids": string(wrapped), "name": "Preserved dangling IDs"}), http.StatusOK, "")
	var after models.Job
	if r.db.Where("id = ?", otherJob).Take(&after).Error != nil || after.InputChannelIDs != before.InputChannelIDs || after.Name != "Preserved dangling IDs" {
		t.Fatal("unchanged dangling set did not preserve stored bytes")
	}
	checkDemoReply(t, r.call(http.MethodPut, path, gin.H{"input_channel_ids": []string{pkg.NewUUID()}}), http.StatusConflict, "job_input_channel_unavailable")
	checkDemoReply(t, r.call(http.MethodPut, path, gin.H{"input_channel_ids": []string{dangling, realChannel}}), http.StatusOK, "")
	checkDemoReply(t, r.call(http.MethodPut, path, gin.H{"input_channel_ids": []string{dangling, realChannel, pkg.NewUUID()}}),
		http.StatusConflict, "job_input_channel_unavailable")
	checkDemoReply(t, r.call(http.MethodPut, path, gin.H{"input_channel_ids": []string{realChannel}}), http.StatusOK, "")

	job := models.Job{ID: ids.jobs[0], TenantID: r.tenant}
	if r.db.Where("id = ?", job.ID).Take(&job).Error != nil {
		t.Fatal("could not read demo job")
	}
	reservation, err := engine.ReserveJobRun(context.Background(), job, 10*time.Second)
	if err != nil {
		t.Fatal("normal admission did not obtain reservation")
	}
	checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusConflict, "demo_reset_conflict")
	if err := reservation.Abort(job, "synthetic test complete"); err != nil {
		t.Fatal("could not release synthetic reservation")
	}
	demoExec(t, r, "DELETE FROM job_runs WHERE id = ?", reservation.RunID())
	// The run abort updated job bookkeeping; restore the exact import values.
	demoExec(t, r, "UPDATE jobs SET last_run_status = ?, last_run_at = ? WHERE id = ?", job.LastRunStatus, job.LastRunAt, job.ID)
	checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusOK, "reset")
	if _, err := engine.ReserveJobRun(context.Background(), job, 10*time.Second); !errors.Is(err, engine.ErrJobMissing) {
		t.Fatal("stale normal admission did not see removed job")
	}
	checkDemoReply(t, r.call(http.MethodPut, path, gin.H{"input_channel_ids": []string{ids.channels[0]}}), http.StatusConflict, "job_input_channel_unavailable")
	create := gin.H{"name": "Create synthetic", "job_type": "qc_analysis", "input_channel_ids": []string{ids.channels[0]},
		"outputs": []any{}, "output_schedule": "none", "schedule_type": "manual"}
	checkDemoReply(t, r.call(http.MethodPost, "/jobs", create), http.StatusConflict, "job_input_channel_unavailable")
}

type demoBarrierRole struct{}

func expectDemoBarrier(t *testing.T, ch <-chan struct{}, stage string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(8 * time.Second):
		t.Fatalf("native lock barrier did not reach %s", stage)
	}
}

func TestR162DemoWriterLockOrder(t *testing.T) {
	for _, lead := range []string{"create", "edit", "reset-before-create", "reset-before-edit",
		"reset-before-admission", "admission-before-reset", "child-before-reset", "reset-before-import", "import-before-reset"} {
		t.Run(lead, func(t *testing.T) {
			r := newDemoRig(t, "{}")
			witness, manifest := r.imported(t)
			ids := manifest.ids()
			var independentJob string
			importScenario := strings.Contains(lead, "import")
			if !importScenario {
				_, _, _, independentJob, _ = r.realRows(t)
			}
			if lead == "import-before-reset" {
				checkDemoReply(t, r.call(http.MethodDelete, "/demo/reset", nil, witness), http.StatusOK, "reset")
			}

			ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
			defer cancel()
			leader := context.WithValue(ctx, demoBarrierRole{}, "lead")
			follower := context.WithValue(ctx, demoBarrierRole{}, "follow")
			reached, attempted, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
			var holdOnce, attemptOnce, releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(release) }) }
			defer unblock()
			hold := func() {
				holdOnce.Do(func() {
					close(reached)
					select {
					case <-release:
					case <-ctx.Done():
					}
				})
			}
			query := r.db.Callback().Query()
			if err := query.Before("gorm:query").Register("r162:arrival", func(tx *gorm.DB) {
				tag := tx.Statement.Context.Value(demoBarrierRole{})
				table := tx.Statement.Table
				followerTable := "tenants"
				switch lead {
				case "child-before-reset":
					followerTable = "channels"
				case "admission-before-reset":
					followerTable = "jobs"
				}
				if (tag == "follow" && table == followerTable) ||
					(lead == "reset-before-admission" && tag == nil && table == "jobs") {
					attemptOnce.Do(func() { close(attempted) })
				}
			}); err != nil {
				t.Fatal("could not observe the native lock query")
			}
			t.Cleanup(func() { _ = query.Remove("r162:arrival") })
			stopLead := func(tx *gorm.DB) {
				if tx.Statement.Context.Value(demoBarrierRole{}) == "lead" {
					hold()
				}
			}
			switch lead {
			case "create", "import-before-reset":
				callbacks := r.db.Callback().Create()
				if err := callbacks.Before("gorm:create").Register("r162:hold", stopLead); err != nil {
					t.Fatal("could not hold job create at write")
				}
				t.Cleanup(func() { _ = callbacks.Remove("r162:hold") })
			case "edit":
				callbacks := r.db.Callback().Update()
				if err := callbacks.Before("gorm:update").Register("r162:hold", stopLead); err != nil {
					t.Fatal("could not hold job edit at write")
				}
				t.Cleanup(func() { _ = callbacks.Remove("r162:hold") })
			case "admission-before-reset":
				callbacks := r.db.Callback().Create()
				if err := callbacks.Before("gorm:create").Register("r162:hold", func(tx *gorm.DB) {
					if run, ok := tx.Statement.Dest.(*models.JobRun); ok && run.JobID == ids.jobs[0] && run.TenantID == r.tenant {
						hold()
					}
				}); err != nil {
					t.Fatal("could not hold normal admission while it owns the job parent")
				}
				t.Cleanup(func() { _ = callbacks.Remove("r162:hold") })
			case "child-before-reset":
				// This writer follows the production sync contract and locks its parent channel before inserting.
			default:
				callbacks := r.db.Callback().Delete()
				if err := callbacks.Before("gorm:delete").Register("r162:hold", stopLead); err != nil {
					t.Fatal("could not hold reset before its first delete")
				}
				t.Cleanup(func() { _ = callbacks.Remove("r162:hold") })
			}

			reset := func(ctx context.Context) *httptest.ResponseRecorder {
				return r.request(ctx, http.MethodDelete, "/demo/reset", r.owner, nil, witness)
			}
			edit := func(ctx context.Context) *httptest.ResponseRecorder {
				return r.request(ctx, http.MethodPut, "/jobs/"+independentJob, r.owner, gin.H{"input_channel_ids": []string{ids.channels[0]}})
			}
			create := func(ctx context.Context) *httptest.ResponseRecorder {
				job := gin.H{"name": "Synthetic concurrent job", "job_type": "qc_analysis", "input_channel_ids": []string{ids.channels[0]},
					"outputs": []any{}, "output_schedule": "none", "schedule_type": "manual"}
				return r.request(ctx, http.MethodPost, "/jobs", r.owner, job)
			}
			reimport := func(ctx context.Context) *httptest.ResponseRecorder {
				return r.request(ctx, http.MethodPost, "/demo/import", r.owner, nil)
			}
			if lead == "child-before-reset" {
				child := make(chan error, 1)
				go func() {
					child <- r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
						var channel models.Channel
						parent := manifest.Conversations[0]
						if err := demoCurrent(tx).Where("id = ?", parent.Parents[0]).Take(&channel).Error; err != nil {
							return err
						}
						hold()
						return tx.Create(&models.Message{ID: pkg.NewUUID(), TenantID: r.tenant, ConversationID: parent.ID,
							ExternalMessageID: "held-synthetic-child", SenderType: "customer", Attachments: "[]", RawData: "{}", SentAt: time.Now()}).Error
					})
				}()
				expectDemoBarrier(t, reached, "child channel ownership")
				reply := make(chan *httptest.ResponseRecorder, 1)
				go func() { reply <- reset(follower) }()
				expectDemoBarrier(t, attempted, "reset channel lock")
				unblock()
				if err := <-child; err != nil {
					var server *mysql.MySQLError
					if errors.As(err, &server) {
						t.Fatalf("child writer failed before reset (MySQL errno %d, SQLSTATE %s)", server.Number, server.SQLState)
					}
					t.Fatalf("child writer failed before reset (%T)", err)
				}
				checkDemoReply(t, <-reply, http.StatusConflict, "demo_reset_conflict")
				var surviving int64
				if err := r.db.Model(&models.Message{}).Where("tenant_id = ? AND external_message_id = ?", r.tenant, "held-synthetic-child").
					Count(&surviving).Error; err != nil || surviving != 1 {
					t.Fatal("reset did not preserve the separately committed child")
				}
				return
			}
			if lead == "admission-before-reset" {
				type admissionOutcome struct {
					reservation *engine.JobRunReservation
					err         error
				}
				job := models.Job{ID: ids.jobs[0], TenantID: r.tenant}
				admission := make(chan admissionOutcome, 1)
				go func() {
					reservation, err := engine.ReserveJobRun(ctx, job, 18*time.Second)
					admission <- admissionOutcome{reservation: reservation, err: err}
				}()
				expectDemoBarrier(t, reached, "admission job ownership")
				reply := make(chan *httptest.ResponseRecorder, 1)
				go func() { reply <- reset(follower) }()
				expectDemoBarrier(t, attempted, "reset job lock")
				unblock()
				outcome := <-admission
				if outcome.err != nil || outcome.reservation == nil {
					t.Fatal("normal admission failed to commit while reset waited")
				}
				t.Cleanup(func() {
					if err := outcome.reservation.Abort(job, "synthetic admission barrier finished"); err != nil {
						t.Error("could not release synthetic job reservation")
					}
				})
				checkDemoReply(t, <-reply, http.StatusConflict, "demo_reset_conflict")
				var running int64
				if err := r.db.Model(&models.JobRun{}).Where("id = ? AND status = ?", outcome.reservation.RunID(), "running").
					Count(&running).Error; err != nil || running != 1 {
					t.Fatal("reset did not preserve the admitted run")
				}
				return
			}
			first, second := make(chan *httptest.ResponseRecorder, 1), make(chan *httptest.ResponseRecorder, 1)
			if lead == "reset-before-admission" {
				go func() { first <- reset(leader) }()
				expectDemoBarrier(t, reached, "reset first delete")
				admission := make(chan error, 1)
				go func() {
					job := models.Job{ID: ids.jobs[0], TenantID: r.tenant}
					reservation, err := engine.ReserveJobRun(ctx, job, 5*time.Second)
					if reservation != nil {
						_ = reservation.Abort(job, "unexpected synthetic reservation")
					}
					admission <- err
				}()
				expectDemoBarrier(t, attempted, "normal job admission")
				unblock()
				checkDemoReply(t, <-first, http.StatusOK, "reset")
				if !errors.Is(<-admission, engine.ErrJobMissing) {
					t.Fatal("admitting a stale job after reset should report missing")
				}
				return
			}

			write := edit
			writeStatus := http.StatusOK
			if strings.Contains(lead, "create") {
				write = create
				writeStatus = http.StatusCreated
			}
			if importScenario {
				write = reimport
			}
			firstCall, secondCall := write, reset
			resetWon := strings.HasPrefix(lead, "reset-")
			if resetWon {
				firstCall, secondCall = reset, write
			}
			go func() { first <- firstCall(leader) }()
			expectDemoBarrier(t, reached, "first writer under tenant lock")
			go func() { second <- secondCall(follower) }()
			expectDemoBarrier(t, attempted, "second writer at tenant lock")
			unblock()
			if resetWon {
				checkDemoReply(t, <-first, http.StatusOK, "reset")
				if importScenario {
					checkDemoReply(t, <-second, http.StatusOK, "")
				} else {
					checkDemoReply(t, <-second, http.StatusConflict, "job_input_channel_unavailable")
				}
			} else {
				// Job create returns the public job, which includes its tenant identifier.
				if reply := <-first; reply.Code != writeStatus {
					t.Fatalf("first job writer status %d, wanted %d", reply.Code, writeStatus)
				}
				checkDemoReply(t, <-second, http.StatusConflict, "demo_reset_conflict")
			}
			if importScenario {
				status := checkDemoReply(t, r.call(http.MethodGet, "/demo/status", nil), http.StatusOK, "")
				if status.ResetState != "ready" || !demoHex(status.ResetWitness) || fmt.Sprintf("%q", status.ResetWitness) == witness {
					t.Fatal("ordered import/reset did not preserve the new revision")
				}
			}
		})
	}
}

func TestR162CanonicalDemoJSON(t *testing.T) {
	r := newDemoRig(t, "{}")
	_, m := r.imported(t)
	id := m.Channels[0].ID
	project := func(raw string) string {
		t.Helper()
		demoExec(t, r, "UPDATE channels SET metadata = ? WHERE id = ?", raw, id)
		entries, err := makeDemoRows(r.db, r.tenant, []string{id}, demoChannel)
		if err != nil {
			t.Fatal("could not project synthetic channel metadata")
		}
		return entries[0].Digest
	}
	first := project(`{"z":9007199254740993,"a":{"v":[1,2,3]}}`)
	reordered := project(`{"a":{"v":[1,2,3]},"z":9007199254740993}`)
	different := project(`{"a":{"v":[1,2,3]},"z":9007199254740992}`)
	if first != reordered || first == different {
		t.Fatal("canonical row hashing lost object equality or integer precision")
	}
}
