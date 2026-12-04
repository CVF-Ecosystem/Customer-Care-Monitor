package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/notifications"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/go-co-op/gocron/v2"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

func requireF06EngineFixture(t *testing.T) {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil || cfg.Net != "tcp" || cfg.Addr != "127.0.0.1:3306" || cfg.DBName != "r169f06" ||
		cfg.User != "r169worker" || cfg.Passwd == "" || !cfg.ParseTime {
		t.Fatal("F06 requires the owned MySQL fixture")
	}
}

func f06EngineCheck(t *testing.T, ok bool, code string) {
	t.Helper()
	if !ok {
		parts := strings.Split(t.Name(), "/")
		fmt.Printf("F06-DIAG %s %s\n", parts[len(parts)-1], code)
		t.Fatal("F06 engine assertion failed")
	}
}

func f06EngineJob(t *testing.T, count int, mode string) *incFixture {
	t.Helper()
	requireF06EngineFixture(t)
	f := setupIncFixture(t, false, "qc_analysis")
	var schema, version string
	f06EngineCheck(t, db.DB.Raw("SELECT DATABASE(), VERSION()").Row().Scan(&schema, &version) == nil && schema == "r169f06" && version == "8.0.46", "SETUP")
	outputs, err := notifications.NewJobOutputs(json.RawMessage(`[{"type":"email","smtp_host":"127.0.0.1","smtp_port":9,"from":"sender@example.invalid","to":"recipient@example.invalid"}]`))
	f06EngineCheck(t, err == nil, "SETUP")
	var outputAt *time.Time
	if mode == "scheduled" {
		at := f.clock.Add(time.Hour)
		outputAt = &at
	}
	f.exec(t, "UPDATE jobs SET outputs = ?, outputs_version = ?, output_schedule = ?, output_at = ? WHERE id = ? AND tenant_id = ?",
		outputs, pkg.NewUUID(), mode, outputAt, f.jobID, f.tenantID)
	f.exec(t, "UPDATE jobs SET last_run_at = ? WHERE id = ? AND tenant_id = ?", f.clock.Add(-24*time.Hour).Truncate(time.Second), f.jobID, f.tenantID)
	for i := range count {
		f.addConv(t, f.tenantID, f.channelID, fmt.Sprintf("f06-%d", i), []time.Time{f.clock.Add(time.Duration(i-count) * time.Hour)})
	}
	t.Cleanup(func() {
		for _, row := range []any{&models.NotificationDeliveryReceipt{}, &models.NotificationDeliveryManifest{}} {
			f06EngineCheck(t, db.DB.Where("tenant_id = ? AND job_id = ?", f.tenantID, f.jobID).Delete(row).Error == nil, "SETUP")
		}
	})
	return f
}

func f06DeliveryScheduler(t *testing.T) *Scheduler {
	t.Helper()
	clock, sweep := deliveryNow, deliverySweep
	t.Cleanup(func() { deliveryNow, deliverySweep = clock, sweep })
	scheduler, err := gocron.NewScheduler()
	f06EngineCheck(t, err == nil, "SETUP")
	s := &Scheduler{scheduler: scheduler, cfg: &config.Config{}}
	t.Cleanup(s.Stop)
	return s
}

func TestF06SchedulerDueTaskLifecycle(t *testing.T) {
	started := time.Date(2026, 11, 27, 4, 32, 0, 0, time.UTC)
	t.Run("startup_once", func(t *testing.T) {
		s := f06DeliveryScheduler(t)
		deliveryNow = func() time.Time { return started }
		calls := make(chan notifications.DueSweep, 2)
		deliverySweep = func(_ context.Context, sweep notifications.DueSweep) error { calls <- sweep; return nil }
		f06EngineCheck(t, s.registerDeliveryTask() == nil && s.registerDeliveryTask() == nil && len(s.scheduler.Jobs()) == 1, "SETUP")
		s.scheduler.Start()
		select {
		case got := <-calls:
			f06EngineCheck(t, got.StartedAt.Equal(started) && got.Now.Equal(started) && got.Limit == deliverySweepLimit, "DUE")
		case <-time.After(3 * time.Second):
			f06EngineCheck(t, false, "DUE")
		}
	})
	t.Run("repeat_tick_bounded", func(t *testing.T) {
		s := f06DeliveryScheduler(t)
		now := started
		deliveryNow = func() time.Time { return now }
		var calls []notifications.DueSweep
		deliverySweep = func(ctx context.Context, sweep notifications.DueSweep) error {
			deadline, ok := ctx.Deadline()
			f06EngineCheck(t, ok && time.Until(deadline) > 0 && time.Until(deadline) <= deliverySweepTimeout, "DUE")
			calls = append(calls, sweep)
			return nil
		}
		s.deliveryTick(context.Background(), started)
		now = now.Add(deliveryInterval)
		s.deliveryTick(context.Background(), started)
		f06EngineCheck(t, len(calls) == 2 && calls[0].Limit == deliverySweepLimit && calls[1].Limit == deliverySweepLimit &&
			calls[0].StartedAt.Equal(started) && calls[1].StartedAt.Equal(started) && calls[1].Now.Equal(now), "DUE")
	})
	t.Run("analysis_reload_leaves_delivery_task", func(t *testing.T) {
		f := f06EngineJob(t, 0, "none")
		f.exec(t, "UPDATE jobs SET schedule_type = 'cron', schedule_cron = '0 9 * * *' WHERE id = ?", f.jobID)
		s := f06DeliveryScheduler(t)
		f06EngineCheck(t, s.registerDeliveryTask() == nil, "SETUP")
		before := s.scheduler.Jobs()[0].ID()
		s.ReloadJobs()
		s.ReloadJobs()
		var unchanged, analysis bool
		for _, job := range s.scheduler.Jobs() {
			unchanged = unchanged || job.Name() == deliveryTaskName && job.ID() == before
			analysis = analysis || job.Name() == "job-"+f.jobID
		}
		f06EngineCheck(t, unchanged && analysis, "DUE")
	})
	t.Run("shutdown_stops_new_claims", func(t *testing.T) {
		s := f06DeliveryScheduler(t)
		called := make(chan context.Context, 1)
		stopped := make(chan struct{}, 1)
		deliverySweep = func(ctx context.Context, _ notifications.DueSweep) error {
			called <- ctx
			<-ctx.Done()
			stopped <- struct{}{}
			return nil
		}
		f06EngineCheck(t, s.registerDeliveryTask() == nil, "SETUP")
		s.scheduler.Start()
		var active context.Context
		select {
		case active = <-called:
		case <-time.After(3 * time.Second):
			f06EngineCheck(t, false, "SHUTDOWN")
		}
		s.stopDeliveryTask()
		select {
		case <-stopped:
		case <-time.After(3 * time.Second):
			f06EngineCheck(t, false, "SHUTDOWN")
		}
		s.Stop()
		deliverySweep = func(context.Context, notifications.DueSweep) error {
			t.Error("cancelled task attempted a further sweep")
			return nil
		}
		s.deliveryTick(active, started)
		f06EngineCheck(t, errors.Is(active.Err(), context.Canceled), "SHUTDOWN")
	})
	if !t.Failed() {
		fmt.Println("F06-WITNESS startup_due_task_and_shutdown")
	}
}

func f06EngineInventory(t *testing.T, f *incFixture, run *models.JobRun, state notifications.DeliveryState) models.NotificationDeliveryManifest {
	t.Helper()
	f06EngineCheck(t, run != nil, "ENROLLMENT")
	var stored models.JobRun
	f06EngineCheck(t, db.DB.Where("id = ? AND job_id = ? AND tenant_id = ?", run.ID, f.jobID, f.tenantID).Take(&stored).Error == nil && stored.Status == run.Status, "PERSISTENCE")
	var manifests []models.NotificationDeliveryManifest
	var receipts []models.NotificationDeliveryReceipt
	scope := []any{f.tenantID, f.jobID, run.ID}
	f06EngineCheck(t, db.DB.Where("tenant_id = ? AND job_id = ? AND job_run_id = ?", scope...).Find(&manifests).Error == nil &&
		db.DB.Where("tenant_id = ? AND job_id = ? AND job_run_id = ?", scope...).Find(&receipts).Error == nil, "PERSISTENCE")
	if state == notifications.DeliveryStateNone {
		f06EngineCheck(t, len(manifests) == 0 && len(receipts) == 0, "ENROLLMENT")
		return models.NotificationDeliveryManifest{}
	}
	f06EngineCheck(t, len(manifests) == 1 && manifests[0].ScheduleVersion == 1 && manifests[0].RunFinishedAt != nil &&
		stored.FinishedAt != nil && manifests[0].RunFinishedAt.Equal(*stored.FinishedAt), "ENROLLMENT")
	m := manifests[0]
	var expected []string
	var captured []string
	f06EngineCheck(t, db.DB.Model(&models.JobResult{}).Where("tenant_id = ? AND job_run_id = ?", f.tenantID, run.ID).
		Order("id ASC").Pluck("id", &expected).Error == nil && json.Unmarshal([]byte(m.CapturedResultIDs), &captured) == nil &&
		len(expected) > 0 && slices.Equal(expected, captured), "ENROLLMENT")
	states, err := notifications.ListDeliveryStates(context.Background(), db.DB, f.tenantID, f.jobID, []string{run.ID})
	f06EngineCheck(t, err == nil && states[run.ID].State == state, "PROJECTION")
	if state == notifications.DeliveryStateHeld {
		f06EngineCheck(t, len(receipts) == 0 && m.DueAt == nil && m.Reason != "", "ENROLLMENT")
	} else {
		f06EngineCheck(t, len(receipts) == 1 && receipts[0].Status == "pending" && receipts[0].AttemptCount == 0 &&
			receipts[0].ManifestHash == m.ManifestHash && m.DueAt != nil && receipts[0].DueAt != nil &&
			receipts[0].DueAt.Equal(*m.DueAt), "ENROLLMENT")
	}
	return m
}

func f06Checkpoint(t *testing.T, f *incFixture) time.Time {
	t.Helper()
	checkpoint := f.checkpoint(t)
	f06EngineCheck(t, checkpoint != nil, "PERSISTENCE")
	return *checkpoint
}

func TestF06TerminalDeliveryEnrollment(t *testing.T) {
	t.Run("ordinary_and_explicit_success", func(t *testing.T) {
		f := f06EngineJob(t, 1, "instant")
		calls := 0
		sendJobNotifications = func(context.Context, models.Job, models.JobRun) error { calls++; return nil }
		clock := f.clock
		run := f.mustRun(t, &incProvider{})
		manifest := f06EngineInventory(t, f, run, notifications.DeliveryStatePending)
		f06EngineCheck(t, run.Status == "success" && calls == 1 && manifest.DueAt.Equal(clock.UTC().Round(time.Millisecond)) &&
			f06Checkpoint(t, f).Equal(clock.Truncate(time.Second)), "ENROLLMENT")
		checkpoint := f06Checkpoint(t, f)
		at := f.clock.Add(time.Hour)
		f.exec(t, "UPDATE jobs SET output_schedule = 'scheduled', output_at = ? WHERE id = ?", at, f.jobID)
		a := NewAnalyzer(&config.Config{})
		a.providerOverride = &incProvider{}
		explicit, err := a.RunJobFull(context.Background(), f.job(t))
		f06EngineCheck(t, err == nil && explicit != nil && explicit.Status == "success", "ENROLLMENT")
		manifest = f06EngineInventory(t, f, explicit, notifications.DeliveryStatePending)
		f06EngineCheck(t, manifest.DueAt.Equal(at.Round(time.Millisecond)) && f06Checkpoint(t, f).Equal(checkpoint) && calls == 1, "ENROLLMENT")
	})
	t.Run("published_partial", func(t *testing.T) {
		f := f06EngineJob(t, 2, "scheduled")
		before := f06Checkpoint(t, f)
		p := &incProvider{}
		p.onCall = func(n int) { p.fail = n == 2 }
		run := f.mustRun(t, p)
		manifest := f06EngineInventory(t, f, run, notifications.DeliveryStatePending)
		f06EngineCheck(t, run.Status == "partial" && len(evaluatedIn(t, run.ID)) == 1 && f06Checkpoint(t, f).Equal(before) && manifest.DueAt != nil, "ENROLLMENT")
	})
	t.Run("no_work_or_cancelled", func(t *testing.T) {
		f := f06EngineJob(t, 0, "scheduled")
		empty := f.mustRun(t, &incProvider{})
		f06EngineInventory(t, f, empty, notifications.DeliveryStateNone)
		f.twoConvs(t)
		p := &incProvider{}
		p.onCall = func(n int) {
			if n == 2 {
				_, err := CancelJobRun(f.tenantID, f.jobID, "")
				f06EngineCheck(t, err == nil, "CANCEL")
			}
		}
		run := f.mustRun(t, p)
		f06EngineInventory(t, f, run, notifications.DeliveryStateNone)
		f06EngineCheck(t, run.Status == "cancelled" && len(evaluatedIn(t, run.ID)) == 1, "CANCEL")
	})
	t.Run("enqueue_failure_rolls_back_terminal", func(t *testing.T) {
		f := f06EngineJob(t, 1, "scheduled")
		before := f06Checkpoint(t, f)
		trigger := "r169_receipt_" + f.jobID[len(f.jobID)-8:]
		f.exec(t, "CREATE TRIGGER "+trigger+" BEFORE INSERT ON notification_delivery_receipts FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'synthetic f06 enrollment failure'")
		t.Cleanup(func() { f.exec(t, "DROP TRIGGER IF EXISTS "+trigger) })
		run, err := f.run(t, &incProvider{})
		f06EngineCheck(t, err != nil && run != nil && run.Status == "error" && f06Checkpoint(t, f).Equal(before), "ENROLLMENT")
		f06EngineInventory(t, f, run, notifications.DeliveryStateNone)
		f06EngineCheck(t, len(evaluatedIn(t, run.ID)) == 1, "PERSISTENCE")
	})
	t.Run("known_commit_readback_no_duplicate", func(t *testing.T) {
		f := f06EngineJob(t, 1, "scheduled")
		previous := runFinalizerTransaction
		t.Cleanup(func() { runFinalizerTransaction = previous })
		commits := 0
		runFinalizerTransaction = func(query *gorm.DB, fn func(*gorm.DB) error) error {
			if err := query.Transaction(fn); err != nil {
				return err
			}
			commits++
			return errors.New("synthetic lost commit acknowledgement")
		}
		run := f.mustRun(t, &incProvider{})
		f06EngineInventory(t, f, run, notifications.DeliveryStatePending)
		f06EngineCheck(t, commits == 1 && run.Status == "success", "ENROLLMENT")
	})
	t.Run("legacy_invalid_enrollment_hold", func(t *testing.T) {
		f := f06EngineJob(t, 1, "scheduled")
		f.exec(t, "UPDATE jobs SET output_at = NULL WHERE id = ?", f.jobID)
		run := f.mustRun(t, &incProvider{})
		f06EngineInventory(t, f, run, notifications.DeliveryStateHeld)
		f06EngineCheck(t, run.Status == "success", "ENROLLMENT")
	})
	t.Run("legacy_rows_not_backfilled", func(t *testing.T) {
		f := f06EngineJob(t, 1, "none")
		old := f.mustRun(t, &incProvider{})
		f06EngineInventory(t, f, old, notifications.DeliveryStateNone)
		legacy := models.NotificationDeliveryManifest{ID: pkg.NewUUID(), TenantID: f.tenantID, JobID: f.jobID, JobRunID: old.ID,
			ManifestHash: strings.Repeat("a", 64), ConfigurationHash: strings.Repeat("b", 64), CapturedResultIDs: "[]", RequiredOutputKeys: "[]"}
		f06EngineCheck(t, db.DB.Create(&legacy).Error == nil, "SETUP")
		f.exec(t, "UPDATE jobs SET output_schedule = 'scheduled', output_at = ? WHERE id = ?", f.clock.Add(time.Hour), f.jobID)
		f.addConv(t, f.tenantID, f.channelID, "f06-new", []time.Time{f.clock.Add(-time.Hour)})
		fresh := f.mustRun(t, &incProvider{})
		f06EngineInventory(t, f, fresh, notifications.DeliveryStatePending)
		var stored models.NotificationDeliveryManifest
		f06EngineCheck(t, db.DB.Where("id = ?", legacy.ID).Take(&stored).Error == nil && stored.ScheduleVersion == 0 && stored.DueAt == nil && stored.ManifestHash == legacy.ManifestHash, "ENROLLMENT")
		states, err := notifications.ListDeliveryStates(context.Background(), db.DB, f.tenantID, f.jobID, []string{old.ID})
		f06EngineCheck(t, err == nil && len(states) == 0, "PROJECTION")
	})
	if !t.Failed() {
		fmt.Println("F06-SINK 0 0 0")
		fmt.Println("F06-WITNESS finalizer_enrolls_exact_results_and_checkpoint")
		fmt.Println("F06-WITNESS atomic_fault_and_commit_readback")
	}
}
