package api_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/notifications"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	driver "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

const r172SyntheticPassword = "R172Fixture9-offline-only" // cvf-allow-secret-fixture

type r172Rig struct {
	*r090Rig
	t         *testing.T
	channelID string
	utc       *gorm.DB
	eastern   *gorm.DB
}

func r172Check(t *testing.T, ok bool, code string) {
	t.Helper()
	if !ok {
		_, name, _ := strings.Cut(t.Name(), "/")
		fmt.Printf("R172-DIAG %s %s\n", name, code)
		t.Fatal("R172 mounted API assertion failed")
	}
}

func newR172Rig(t *testing.T) *r172Rig {
	t.Helper()
	cfg, err := driver.ParseDSN(os.Getenv("TEST_DB_DSN"))
	r172Check(t, err == nil && cfg.Net == "tcp" && cfg.Addr == "127.0.0.1:3306" &&
		cfg.User == "r172worker" && cfg.DBName == "r172f06" && cfg.Passwd != "" &&
		cfg.ParseTime && cfg.Loc == time.UTC, "SETUP")

	previous := db.DB
	t.Cleanup(func() { db.DB = previous })
	rig := newR090Rig(t)
	utc := db.DB
	east, err := time.LoadLocation("America/New_York")
	r172Check(t, err == nil, "SETUP")
	cfg.Loc = east
	eastern, err := gorm.Open(gormmysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Discard})
	r172Check(t, err == nil, "SETUP")
	ownedPool, err := eastern.DB()
	r172Check(t, err == nil, "SETUP")
	t.Cleanup(func() {
		db.DB = utc
		r172Check(t, ownedPool.Close() == nil, "SETUP")
	})
	for _, connection := range []*gorm.DB{utc, eastern} {
		var schema, version string
		err := connection.Raw("SELECT DATABASE(), VERSION()").Row().Scan(&schema, &version)
		r172Check(t, err == nil && schema == "r172f06" && version == "8.0.46", "SETUP")
	}

	channelID := pkg.NewUUID()
	err = utc.Create(&models.Channel{ID: channelID, TenantID: rig.tenantID, Name: "R172 synthetic",
		ChannelType: "pancake", ExternalID: channelID, IsActive: true,
		CredentialsEncrypted: []byte{1}, Metadata: "{}"}).Error
	r172Check(t, err == nil, "SETUP")
	t.Cleanup(func() {
		for _, row := range []any{&models.NotificationDeliveryReceipt{}, &models.NotificationDeliveryManifest{}} {
			r172Check(t, utc.Where("tenant_id = ?", rig.tenantID).Delete(row).Error == nil, "SETUP")
		}
	})
	return &r172Rig{r090Rig: rig, t: t, channelID: channelID, utc: utc, eastern: eastern}
}

func (r *r172Rig) jobs() string { return "/api/v1/tenants/" + r.tenantID + "/jobs" }

type r172PublicJob struct {
	ID       string     `json:"id"`
	OutputAt *time.Time `json:"output_at"`
	Outputs  string     `json:"outputs"`
}

func (r *r172Rig) checkPublic(body []byte, job r172PublicJob, id string, at time.Time, canonical bool) {
	r.t.Helper()
	var outputs []struct {
		ID               string `json:"id"`
		SecretConfigured bool   `json:"secret_configured"`
	}
	r172Check(r.t, job.ID == id && job.OutputAt != nil && job.OutputAt.Equal(at) &&
		(!canonical || job.OutputAt.Location() == time.UTC) &&
		json.Unmarshal([]byte(job.Outputs), &outputs) == nil && len(outputs) == 1 &&
		outputs[0].ID != "" && outputs[0].SecretConfigured &&
		!bytes.Contains(body, []byte(r172SyntheticPassword)) &&
		!bytes.Contains(body, []byte("smtp_pass")) && !bytes.Contains(body, []byte("output_at_utc_ms")), "PROJECTION")
}

func (r *r172Rig) create(mode string, target any) (string, r172PublicJob, []byte) {
	r.t.Helper()
	res := r.request(http.MethodPost, r.jobs(), r.ownerID, map[string]any{
		"name": "R172 synthetic", "job_type": "qc_analysis", "schedule_type": "manual",
		"input_channel_ids": []string{r.channelID}, "rules_config": []any{},
		"outputs": []any{map[string]any{"type": "email", "smtp_host": "127.0.0.1", "smtp_port": 1,
			"smtp_user": "synthetic", "from": "sender@example.invalid", "to": "operator@example.invalid",
			"secret_action": "replace", "smtp_pass": r172SyntheticPassword}},
		"output_schedule": mode, "output_at": target, "output_cron": "",
	}, "")
	var reply r172PublicJob
	r172Check(r.t, res.Code == http.StatusCreated && json.Unmarshal(res.Body.Bytes(), &reply) == nil &&
		reply.ID != "", "SCHEDULE_FIELDS")
	return reply.ID, reply, res.Body.Bytes()
}

func (r *r172Rig) edit(id string, patch map[string]any, status int) {
	r.t.Helper()
	res := r.request(http.MethodPut, r.jobs()+"/"+id, r.ownerID, patch, "")
	r172Check(r.t, res.Code == status, "SCHEDULE_FIELDS")
	if status == http.StatusBadRequest {
		var body struct {
			Error string `json:"error"`
		}
		r172Check(r.t, json.Unmarshal(res.Body.Bytes(), &body) == nil &&
			body.Error == "invalid_output_schedule", "SCHEDULE_FIELDS")
	}
}

func (r *r172Rig) job(id string) models.Job {
	r.t.Helper()
	var job models.Job
	err := db.DB.Session(&gorm.Session{Logger: logger.Discard}).
		Where("id = ? AND tenant_id = ?", id, r.tenantID).Take(&job).Error
	r172Check(r.t, err == nil && strings.Contains(job.Outputs, r172SyntheticPassword), "EPOCH_STORAGE")
	return job
}

type r172PhysicalTarget struct {
	wall  sql.NullString
	epoch sql.NullInt64
}

func (r *r172Rig) physical(id string) r172PhysicalTarget {
	r.t.Helper()
	var value r172PhysicalTarget
	err := db.DB.Raw("SELECT CAST(output_at AS CHAR), output_at_utc_ms FROM jobs WHERE id = ? AND tenant_id = ?",
		id, r.tenantID).Row().Scan(&value.wall, &value.epoch)
	r172Check(r.t, err == nil, "EPOCH_STORAGE")
	return value
}

func (r *r172Rig) checkViews(id string, at time.Time, canonical bool) {
	r.t.Helper()
	res := r.request(http.MethodGet, r.jobs()+"/"+id, r.ownerID, nil, "")
	var detail r172PublicJob
	r172Check(r.t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &detail) == nil, "PROJECTION")
	r.checkPublic(res.Body.Bytes(), detail, id, at, canonical)

	res = r.request(http.MethodGet, r.jobs(), r.ownerID, nil, "")
	var list []r172PublicJob
	r172Check(r.t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &list) == nil, "PROJECTION")
	var listed r172PublicJob
	for _, item := range list {
		if item.ID == id {
			listed = item
			break
		}
	}
	r.checkPublic(res.Body.Bytes(), listed, id, at, canonical)

	public, err := notifications.ProjectJobs([]models.Job{r.job(id)})
	r172Check(r.t, err == nil && len(public) == 1, "PROJECTION")
	wire, err := json.Marshal(public[0])
	var view r172PublicJob
	r172Check(r.t, err == nil && json.Unmarshal(wire, &view) == nil, "PROJECTION")
	r.checkPublic(wire, view, id, at, canonical)
}

func (r *r172Rig) enroll(id string, finish time.Time) string {
	r.t.Helper()
	run := models.JobRun{ID: pkg.NewUUID(), JobID: id, TenantID: r.tenantID,
		StartedAt: finish.Add(-time.Minute), FinishedAt: &finish, Status: "success", Summary: "{}"}
	conversation := models.Conversation{ID: pkg.NewUUID(), TenantID: r.tenantID, ChannelID: r.channelID,
		ExternalConversationID: pkg.NewUUID(), CustomerName: "synthetic", Metadata: "{}"}
	result := models.JobResult{ID: pkg.NewUUID(), TenantID: r.tenantID, JobRunID: run.ID,
		ConversationID: conversation.ID, ResultType: "conversation_evaluation", Severity: "PASS", Evidence: "synthetic",
		Detail: `{"score":90,"summary":"synthetic"}`}
	err := db.DB.Session(&gorm.Session{Logger: logger.Discard}).Transaction(func(tx *gorm.DB) error {
		var job models.Job
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND tenant_id = ?", id, r.tenantID).Take(&job).Error; err != nil {
			return err
		}
		for _, row := range []any{&conversation, &run, &result} {
			if err := tx.Create(row).Error; err != nil {
				return err
			}
		}
		_, err := notifications.EnrollFinalizedRun(tx, job, run)
		return err
	})
	r172Check(r.t, err == nil, "DUE")
	return run.ID
}

func (r *r172Rig) pendingDue(jobID, runID string, due time.Time) models.NotificationDeliveryReceipt {
	r.t.Helper()
	const scope = "tenant_id = ? AND job_id = ? AND job_run_id = ?"
	var manifest models.NotificationDeliveryManifest
	err := db.DB.Where(scope, r.tenantID, jobID, runID).Take(&manifest).Error
	r172Check(r.t, err == nil && manifest.DueAt != nil && manifest.DueAt.Equal(due), "DUE")
	var receipts []models.NotificationDeliveryReceipt
	err = db.DB.Where(scope, r.tenantID, jobID, runID).Find(&receipts).Error
	r172Check(r.t, err == nil && len(receipts) == 1 && receipts[0].DueAt != nil && receipts[0].DueAt.Equal(due) &&
		receipts[0].Status == "pending" && receipts[0].AttemptCount == 0 && receipts[0].ClaimedAt == nil &&
		receipts[0].SentAt == nil, "DUE")
	return receipts[0]
}

func TestR172AbsoluteOutputTargetAcrossMySQLLocations(t *testing.T) {
	t.Run("new_target_survives_driver_location", func(t *testing.T) {
		r := newR172Rig(t)
		early := time.Date(2026, 11, 1, 5, 30, 0, 321000000, time.UTC)
		late := early.Add(time.Hour)
		finish := time.Date(2026, 11, 1, 4, 0, 0, 0, time.UTC)

		initial, _, _ := r.create("instant", nil)
		r172Check(t, r.physical(initial) == (r172PhysicalTarget{}), "EPOCH_STORAGE")
		err := db.DB.Model(&models.Job{}).Where("id = ? AND tenant_id = ?", initial, r.tenantID).
			UpdateColumns(map[string]any{"output_at": early, "output_at_utc_ms": early.UnixMilli()}).Error
		r172Check(t, err == nil, "SETUP")
		stale := r.physical(initial)
		r172Check(t, stale.wall.Valid && stale.epoch.Valid && stale.epoch.Int64 == early.UnixMilli(), "EPOCH_STORAGE")
		r.edit(initial, map[string]any{"output_schedule": "scheduled"}, http.StatusBadRequest)
		r172Check(t, r.job(initial).OutputSchedule == "instant" && r.physical(initial) == stale, "EPOCH_STORAGE")
		r.edit(initial, map[string]any{"output_schedule": "instant"}, http.StatusOK)
		r172Check(t, r.physical(initial) == (r172PhysicalTarget{}), "EPOCH_STORAGE")

		id, created, wire := r.create("scheduled", "2026-11-01T01:30:00.321-04:00")
		r.checkPublic(wire, created, id, early, true)
		before := r.physical(id)
		r172Check(t, before.wall.Valid && before.epoch.Valid && before.epoch.Int64 == early.UnixMilli(), "EPOCH_STORAGE")
		r.checkViews(id, early, true)
		db.DB = r.eastern
		job := r.job(id)
		r172Check(t, r.physical(id) == before && job.OutputAt != nil && !job.OutputAt.Equal(early) &&
			job.OutputAtUTCMS != nil && *job.OutputAtUTCMS == early.UnixMilli(), "EPOCH_STORAGE")
		r.checkViews(id, early, true)
		fmt.Println("R172-WITNESS epoch_survives_driver_location")

		first := r.enroll(id, finish)
		original := r.pendingDue(id, first, early)
		r.edit(id, map[string]any{"output_at": "2026-11-01T01:30:00.321-05:00"}, http.StatusOK)
		edited := r.physical(id)
		r172Check(t, edited.wall.Valid && edited.epoch.Valid && edited.epoch.Int64 == late.UnixMilli() &&
			edited.epoch.Int64-before.epoch.Int64 == time.Hour.Milliseconds(), "EPOCH_STORAGE")
		r.checkViews(id, late, true)

		db.DB = r.utc
		r172Check(t, r.physical(id) == edited, "EPOCH_STORAGE")
		r.checkViews(id, late, true)
		fmt.Println("R172-WITNESS distinct_overlap_offsets")
		second := r.enroll(id, finish)
		_ = r.pendingDue(id, second, late)
		firstReadback := r.pendingDue(id, first, early)
		r172Check(t, firstReadback.ID == original.ID && firstReadback.ManifestHash == original.ManifestHash, "DUE")

		err = db.DB.Create(&models.AppSetting{ID: pkg.NewUUID(), TenantID: r.tenantID,
			SettingKey: "timezone", ValuePlain: "Asia/Tokyo"}).Error
		r172Check(t, err == nil, "SETUP")
		r.checkViews(id, late, true)
		r.pendingDue(id, first, early)
		r.pendingDue(id, second, late)
		fmt.Println("R172-WITNESS public_views_and_due_utc")

		r.edit(id, map[string]any{"output_schedule": "scheduled", "output_at_utc_ms": 0}, http.StatusOK)
		r172Check(t, r.physical(id) == edited, "EPOCH_STORAGE")
		r.edit(id, map[string]any{"output_at": "r172-invalid-time"}, http.StatusBadRequest)
		r172Check(t, r.physical(id) == edited, "EPOCH_STORAGE")
		r.edit(id, map[string]any{"output_schedule": "instant"}, http.StatusOK)
		r172Check(t, r.physical(id) == (r172PhysicalTarget{}), "EPOCH_STORAGE")
		r.pendingDue(id, first, early)
		r.pendingDue(id, second, late)
		fmt.Println("R172-WITNESS rejected_edit_and_mode_clear")
		fmt.Println("R172-CASE new_target_survives_driver_location 2")
	})

	t.Run("legacy_nil_keeps_current_fallback", func(t *testing.T) {
		r := newR172Rig(t)
		legacyAt := time.Date(2026, 11, 2, 13, 15, 0, 321000000, time.UTC)
		id, _, _ := r.create("scheduled", legacyAt)
		err := db.DB.Model(&models.Job{}).Where("id = ? AND tenant_id = ?", id, r.tenantID).
			UpdateColumn("output_at_utc_ms", nil).Error
		r172Check(t, err == nil, "SETUP")
		legacy := r.physical(id)
		r172Check(t, legacy.wall.Valid && !legacy.epoch.Valid, "LEGACY_FALLBACK")
		r.checkViews(id, legacyAt, false)

		db.DB = r.eastern
		job := r.job(id)
		r172Check(t, job.OutputAt != nil && !job.OutputAt.Equal(legacyAt) && job.OutputAtUTCMS == nil, "LEGACY_FALLBACK")
		driverAt := *job.OutputAt
		r.checkViews(id, driverAt, false)
		r.edit(id, map[string]any{"name": "R172 legacy edit"}, http.StatusOK)
		r172Check(t, r.physical(id) == legacy, "LEGACY_FALLBACK")
		r.edit(id, map[string]any{"output_schedule": "scheduled", "output_cron": ""}, http.StatusOK)
		r172Check(t, r.physical(id) == legacy, "LEGACY_FALLBACK")
		finish := legacyAt.Add(-time.Hour)
		first := r.enroll(id, finish)
		r.pendingDue(id, first, driverAt)
		fmt.Println("R172-WITNESS legacy_nil_preserved")

		promoted := legacyAt.Add(2 * time.Hour)
		r.edit(id, map[string]any{"output_at": promoted}, http.StatusOK)
		physical := r.physical(id)
		r172Check(t, physical.wall.Valid && physical.epoch.Valid &&
			physical.epoch.Int64 == promoted.UnixMilli(), "EPOCH_STORAGE")
		r.checkViews(id, promoted, true)
		db.DB = r.utc
		r172Check(t, r.physical(id) == physical, "EPOCH_STORAGE")
		r.checkViews(id, promoted, true)
		r.pendingDue(id, first, driverAt)
		r.pendingDue(id, r.enroll(id, finish), promoted)
		fmt.Println("R172-WITNESS legacy_explicit_write_promotes")
		fmt.Println("R172-CASE legacy_nil_keeps_current_fallback 2")
	})
	if !t.Failed() {
		fmt.Println("R172-HTTP-LISTENERS 0")
	}
}
