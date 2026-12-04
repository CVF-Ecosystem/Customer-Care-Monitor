package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/engine"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/notifications"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func f06APICheck(t *testing.T, ok bool, code string) {
	t.Helper()
	if !ok {
		parts := strings.Split(t.Name(), "/")
		fmt.Printf("F06-DIAG %s %s\n", parts[len(parts)-1], code)
		t.Fatal("F06 mounted API assertion failed")
	}
}

type f06API struct {
	*r090Rig
	t         *testing.T
	channelID string
}

func newF06API(t *testing.T) *f06API {
	t.Helper()
	parsed, err := mysql.ParseDSN(os.Getenv("TEST_DB_DSN"))
	f06APICheck(t, err == nil && parsed.Net == "tcp" && parsed.Addr == "127.0.0.1:3306" && parsed.User == "r169worker" &&
		parsed.DBName == "r169f06" && parsed.Passwd != "" && parsed.ParseTime, "SETUP")
	r := newR090Rig(t)
	var schema, version string
	f06APICheck(t, db.DB.Raw("SELECT DATABASE(), VERSION()").Row().Scan(&schema, &version) == nil && schema == "r169f06" && version == "8.0.46", "SETUP")
	channelID := pkg.NewUUID()
	err = db.DB.Create(&models.Channel{ID: channelID, TenantID: r.tenantID, Name: "F06 synthetic", ChannelType: "pancake",
		ExternalID: channelID, IsActive: true, CredentialsEncrypted: []byte{1}, Metadata: "{}"}).Error
	f06APICheck(t, err == nil, "SETUP")
	t.Cleanup(func() {
		for _, row := range []any{&models.NotificationDeliveryReceipt{}, &models.NotificationDeliveryManifest{}} {
			f06APICheck(t, db.DB.Where("tenant_id = ?", r.tenantID).Delete(row).Error == nil, "SETUP")
		}
	})
	return &f06API{r090Rig: r, t: t, channelID: channelID}
}

func (f *f06API) jobs() string { return "/api/v1/tenants/" + f.tenantID + "/jobs" }

func f06Email(recipient string, port int) map[string]any {
	return map[string]any{"type": "email", "smtp_host": "127.0.0.1", "smtp_port": port,
		"from": "sender@example.invalid", "to": recipient, "secret_action": "clear"}
}

func (f *f06API) create(mode, cron string, at any, port int) models.Job {
	f.t.Helper()
	res := f.request(http.MethodPost, f.jobs(), f.ownerID, map[string]any{
		"name": "F06 synthetic job", "job_type": "qc_analysis", "schedule_type": "manual", "rules_config": []any{},
		"input_channel_ids": []string{f.channelID}, "outputs": []any{f06Email("before@example.invalid", port)},
		"output_schedule": mode, "output_at": at, "output_cron": cron,
	}, "")
	var reply struct {
		ID string `json:"id"`
	}
	f06APICheck(f.t, res.Code == http.StatusCreated && json.Unmarshal(res.Body.Bytes(), &reply) == nil && reply.ID != "", "SCHEDULE_FIELDS")
	return f.job(reply.ID)
}

func (f *f06API) job(id string) models.Job {
	f.t.Helper()
	var job models.Job
	f06APICheck(f.t, db.DB.Where("id = ? AND tenant_id = ?", id, f.tenantID).Take(&job).Error == nil, "PERSISTENCE")
	return job
}

func (f *f06API) update(job models.Job, patch map[string]any, status int) {
	f.t.Helper()
	res := f.request(http.MethodPut, f.jobs()+"/"+job.ID, f.ownerID, patch, "")
	f06APICheck(f.t, res.Code == status, "SCHEDULE_FIELDS")
}

func (f *f06API) scheduledRun(job models.Job, finish time.Time) models.JobRun {
	f.t.Helper()
	run := models.JobRun{ID: pkg.NewUUID(), JobID: job.ID, TenantID: job.TenantID,
		StartedAt: finish.Add(-time.Minute), FinishedAt: &finish, Status: "success", Summary: `{"conversations_analyzed":1,"conversations_passed":1}`}
	conversation := models.Conversation{ID: pkg.NewUUID(), TenantID: job.TenantID, ChannelID: f.channelID,
		ExternalConversationID: pkg.NewUUID(), CustomerName: "synthetic", Metadata: "{}"}
	result := models.JobResult{ID: pkg.NewUUID(), TenantID: job.TenantID, JobRunID: run.ID, ConversationID: conversation.ID,
		ResultType: "conversation_evaluation", Severity: "PASS", Evidence: "synthetic", Detail: `{"score":90,"summary":"synthetic"}`}
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		var lockedJob models.Job
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ?", job.ID, job.TenantID).Take(&lockedJob).Error; err != nil {
			return err
		}
		for _, row := range []any{&conversation, &run, &result} {
			if err := tx.Create(row).Error; err != nil {
				return err
			}
		}
		_, err := notifications.EnrollFinalizedRun(tx, lockedJob, run)
		return err
	})
	f06APICheck(f.t, err == nil, "ENROLLMENT")
	return run
}

func (f *f06API) receipt(run models.JobRun) models.NotificationDeliveryReceipt {
	f.t.Helper()
	var receipt models.NotificationDeliveryReceipt
	f06APICheck(f.t, db.DB.Where("tenant_id = ? AND job_id = ? AND job_run_id = ?", f.tenantID, run.JobID, run.ID).
		Take(&receipt).Error == nil, "PERSISTENCE")
	return receipt
}

func (f *f06API) recipientPatch(job models.Job, recipient string, port int) map[string]any {
	f.t.Helper()
	res := f.request(http.MethodGet, f.jobs()+"/"+job.ID, f.ownerID, nil, "")
	var view struct {
		Outputs string `json:"outputs"`
	}
	var outputs []struct {
		ID string `json:"id"`
	}
	f06APICheck(f.t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &view) == nil &&
		json.Unmarshal([]byte(view.Outputs), &outputs) == nil && len(outputs) == 1 && outputs[0].ID != "", "PROJECTION")
	output := f06Email(recipient, port)
	output["id"] = outputs[0].ID
	return map[string]any{"outputs": []any{output}, "outputs_version": job.OutputsVersion}
}

func TestF06OutputScheduleRoutesAndReadback(t *testing.T) {
	const instant = "2026-11-27T12:30:00+07:00"
	t.Run("all_modes_create_edit_reload", func(t *testing.T) {
		f := newF06API(t)
		for _, mode := range []string{"none", "instant", "scheduled", "cron"} {
			var at any
			var cron string
			if mode == "scheduled" {
				at = instant
			}
			if mode == "cron" {
				cron = "0 0 * * *"
			}
			job := f.create(mode, cron, at, 9)
			res := f.request(http.MethodGet, f.jobs()+"/"+job.ID, f.ownerID, nil, "")
			var view models.Job
			f06APICheck(t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &view) == nil && view.OutputSchedule == mode && view.OutputCron == cron, "SCHEDULE_FIELDS")
			if mode == "scheduled" {
				want, _ := time.Parse(time.RFC3339, instant)
				f06APICheck(t, view.OutputAt != nil && view.OutputAt.Equal(want), "SCHEDULE_FIELDS")
			} else {
				f06APICheck(t, view.OutputAt == nil, "SCHEDULE_FIELDS")
			}
			f.update(job, map[string]any{"output_schedule": "none", "output_at": nil, "output_cron": ""}, http.StatusOK)
			stored := f.job(job.ID)
			f06APICheck(t, stored.OutputSchedule == "none" && stored.OutputCron == "" && stored.OutputAt == nil && stored.OutputsVersion == job.OutputsVersion, "PERSISTENCE")
		}
	})
	t.Run("reject_cross_mode_fields", func(t *testing.T) {
		f := newF06API(t)
		job := f.create("scheduled", "", instant, 9)
		for _, patch := range []map[string]any{
			{"output_schedule": "instant", "output_at": instant},
			{"output_schedule": "scheduled", "output_at": "2026-11-27T12:30", "output_cron": "0 0 * * *"},
			{"output_schedule": "cron", "output_cron": "CRON_TZ=UTC 0 0 * * *"},
		} {
			f.update(job, patch, http.StatusBadRequest)
		}
		stored := f.job(job.ID)
		f06APICheck(t, stored.OutputSchedule == job.OutputSchedule && stored.OutputCron == job.OutputCron && stored.OutputAt != nil && stored.OutputAt.Equal(*job.OutputAt), "PERSISTENCE")
	})
	t.Run("partial_update_keeps_tuple", func(t *testing.T) {
		f := newF06API(t)
		job := f.create("scheduled", "", instant, 9)
		f.update(job, map[string]any{"description": "synthetic"}, http.StatusOK)
		after := f.job(job.ID)
		f06APICheck(t, after.OutputSchedule == "scheduled" && after.OutputAt != nil && after.OutputAt.Equal(*job.OutputAt), "SCHEDULE_FIELDS")
		f.update(job, map[string]any{"output_schedule": "cron", "output_cron": "7 5 * * *"}, http.StatusOK)
		after = f.job(job.ID)
		f06APICheck(t, after.OutputSchedule == "cron" && after.OutputAt == nil && after.OutputCron == "7 5 * * *", "SCHEDULE_FIELDS")
	})
	t.Run("output_only_does_not_reload_analysis_cron", func(t *testing.T) {
		f := newF06API(t)
		job := f.create("none", "", nil, 9)
		s, err := engine.NewScheduler(&config.Config{})
		f06APICheck(t, err == nil, "SETUP")
		previous := engine.GetDefaultScheduler()
		engine.SetDefaultScheduler(s)
		t.Cleanup(func() { engine.SetDefaultScheduler(previous); s.Stop() })
		var reloads int
		const hook = "f06_count_analysis_reload"
		callbacks := db.DB.Callback().Query()
		err = callbacks.After("gorm:query").Register(hook, func(tx *gorm.DB) {
			if tx.Statement.Table == "jobs" && strings.Contains(tx.Statement.SQL.String(), "schedule_type =") && strings.Contains(tx.Statement.SQL.String(), "is_active =") {
				reloads++
			}
		})
		f06APICheck(t, err == nil, "SETUP")
		t.Cleanup(func() { _ = callbacks.Remove(hook) })
		f.update(job, map[string]any{"output_schedule": "instant", "schedule_type": "manual", "schedule_cron": ""}, http.StatusOK)
		f06APICheck(t, reloads == 0, "SCHEDULE_FIELDS")
		f.update(job, map[string]any{"schedule_type": "cron", "schedule_cron": "0 9 * * *"}, http.StatusOK)
		f06APICheck(t, reloads == 1, "SCHEDULE_FIELDS")
	})
	t.Run("workspace_timezone_visible_to_jobs_writer", func(t *testing.T) {
		f := newF06API(t)
		f.setPermissions(t, f.memberID, `{"jobs":"rw"}`)
		setting := models.AppSetting{ID: pkg.NewUUID(), TenantID: f.tenantID, SettingKey: "timezone", ValuePlain: "America/New_York"}
		f06APICheck(t, db.DB.Create(&setting).Error == nil, "SETUP")
		res := f.request(http.MethodGet, "/api/v1/tenants/"+f.tenantID, f.memberID, nil, "")
		var view map[string]any
		f06APICheck(t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &view) == nil && view["output_timezone"] == "America/New_York", "TIMEZONE")
		denied := f.request(http.MethodGet, "/api/v1/tenants/"+f.tenantID+"/settings", f.memberID, nil, "")
		f06APICheck(t, denied.Code == http.StatusForbidden, "PROJECTION")
		f06APICheck(t, db.DB.Model(&setting).Update("value_plain", "invalid/workspace-zone").Error == nil, "SETUP")
		res = f.request(http.MethodGet, "/api/v1/tenants/"+f.tenantID, f.memberID, nil, "")
		f06APICheck(t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &view) == nil && strings.Contains(res.Body.String(), `"output_timezone":null`), "TIMEZONE")
	})
	t.Run("legacy_invalid_schedule_visible", func(t *testing.T) {
		f := newF06API(t)
		job := f.create("scheduled", "", instant, 9)
		f06APICheck(t, job.OutputAt != nil && job.OutputAtUTCMS != nil, "SETUP")
		cleared := db.DB.Model(&models.Job{}).Where("tenant_id = ? AND id = ?", f.tenantID, job.ID).
			Updates(map[string]any{"output_at": nil, "output_at_utc_ms": nil})
		f06APICheck(t, cleared.Error == nil && cleared.RowsAffected == 1, "SETUP")
		job = f.job(job.ID)
		f06APICheck(t, job.OutputSchedule == "scheduled" && job.OutputAt == nil && job.OutputAtUTCMS == nil &&
			job.EffectiveOutputAt() == nil, "SETUP")
		run := f.scheduledRun(job, time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC))
		f.update(job, map[string]any{"description": "legacy unaffected"}, http.StatusOK)
		stored := f.job(job.ID)
		f06APICheck(t, stored.OutputSchedule == "scheduled" && stored.OutputAt == nil && stored.OutputAtUTCMS == nil &&
			stored.EffectiveOutputAt() == nil, "PERSISTENCE")
		res := f.request(http.MethodGet, f.jobs()+"/"+job.ID+"/runs", f.ownerID, nil, "")
		var rows []struct {
			ID       string                         `json:"id"`
			Delivery notifications.RunDeliveryState `json:"delivery"`
		}
		f06APICheck(t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &rows) == nil && len(rows) == 1 && rows[0].ID == run.ID &&
			rows[0].Delivery.State == notifications.DeliveryStateHeld && rows[0].Delivery.DueAt == nil &&
			rows[0].Delivery.Reason == notifications.DeliveryReason("invalid_output_schedule") &&
			!strings.Contains(res.Body.String(), "manifest_hash") && !strings.Contains(res.Body.String(), "output_key") && !strings.Contains(res.Body.String(), "smtp_pass"), "PROJECTION")
	})
	if !t.Failed() {
		fmt.Println("F06-WITNESS saved_tuple_validation_and_privacy")
		fmt.Println("F06-WITNESS jobs_writer_reads_workspace_zone")
	}
}

type f06SMTPSink struct {
	listener net.Listener
	data     chan string
	release  chan struct{}
	done     chan struct{}
	once     sync.Once
	sessions atomic.Int32
	accepted atomic.Int32
}

func newF06SMTPSink(t *testing.T) *f06SMTPSink {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	f06APICheck(t, err == nil, "SETUP")
	s := &f06SMTPSink{listener: listener, data: make(chan string, 2), release: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(s.done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			s.sessions.Add(1)
			_ = conn.SetDeadline(time.Now().Add(8 * time.Second))
			s.serve(conn)
			_ = conn.Close()
		}
	}()
	t.Cleanup(func() {
		s.allow()
		_ = listener.Close()
		select {
		case <-s.done:
		case <-time.After(9 * time.Second):
			f06APICheck(t, false, "TRANSPORT")
		}
	})
	return s
}

func (s *f06SMTPSink) allow() { s.once.Do(func() { close(s.release) }) }

func (s *f06SMTPSink) serve(conn net.Conn) {
	_, _ = io.WriteString(conn, "220 F06 synthetic loopback\r\n")
	scanner := bufio.NewScanner(conn)
	var recipient string
	var inData bool
	for scanner.Scan() {
		line := scanner.Text()
		if inData {
			if line != "." {
				continue
			}
			inData = false
			select {
			case s.data <- recipient:
			case <-s.release:
				return
			}
			select {
			case <-s.release:
			case <-time.After(8 * time.Second):
				return
			}
			s.accepted.Add(1)
			if _, err := io.WriteString(conn, "250 accepted\r\n"); err != nil {
				s.accepted.Add(-1)
				return
			}
			continue
		}
		upper := strings.ToUpper(line)
		reply := "250 OK\r\n"
		switch {
		case strings.HasPrefix(upper, "EHLO "):
			reply = "502 EHLO is not supported\r\n"
		case strings.HasPrefix(upper, "HELO "), strings.HasPrefix(upper, "MAIL FROM:"), upper == "RSET":
		case strings.HasPrefix(upper, "RCPT TO:"):
			recipient = strings.TrimSpace(line[len("RCPT TO:"):])
		case upper == "DATA":
			inData = true
			reply = "354 continue\r\n"
		case upper == "QUIT":
			_, _ = io.WriteString(conn, "221 closing\r\n")
			return
		default:
			reply = "500 unsupported\r\n"
		}
		if _, err := io.WriteString(conn, reply); err != nil {
			return
		}
	}
}

func (f *f06API) sweep(now time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return notifications.NewDispatcher().SweepDue(ctx, db.DB, notifications.DueSweep{Now: now, StartedAt: now.Add(-24 * time.Hour), Limit: 8})
}

func TestF06OutputEditCancelsPendingAtomically(t *testing.T) {
	due := time.Date(2026, 11, 27, 7, 0, 0, 0, time.UTC)
	finish := due.Add(-time.Hour)
	var listenerStarts, sessions int32
	for _, name := range []string{
		"disabled_before_claim", "recipient_changed_before_claim", "claim_before_edit", "a_b_a_does_not_resurrect",
		"stale_output_version_no_cancel", "edit_failure_rollback", "timing_only_edit_preserves_due",
	} {
		t.Run(name, func(t *testing.T) {
			f := newF06API(t)
			port := 9
			var sink *f06SMTPSink
			if name == "claim_before_edit" {
				sink = newF06SMTPSink(t)
				listenerStarts++
				port = sink.listener.Addr().(*net.TCPAddr).Port
			}
			job := f.create("scheduled", "", due.Format(time.RFC3339), port)
			run := f.scheduledRun(job, finish)
			initial := f.receipt(run)
			f06APICheck(t, initial.Status == "pending" && initial.DueAt != nil && initial.DueAt.Equal(due), "ENROLLMENT")
			switch name {
			case "disabled_before_claim":
				f.update(job, map[string]any{"output_schedule": "none"}, http.StatusOK)
				f.update(job, map[string]any{"output_schedule": "scheduled", "output_at": due.Format(time.RFC3339)}, http.StatusOK)
				f.checkCancelled(run, "output_disabled", due)
			case "recipient_changed_before_claim":
				f.update(job, f.recipientPatch(job, "after@example.invalid", port), http.StatusOK)
				f.checkCancelled(run, "recipient_changed", due)
			case "a_b_a_does_not_resurrect":
				f.update(job, f.recipientPatch(job, "after@example.invalid", port), http.StatusOK)
				revised := f.job(job.ID)
				f.update(revised, f.recipientPatch(revised, "before@example.invalid", port), http.StatusOK)
				f.checkCancelled(run, "recipient_changed", due)
			case "stale_output_version_no_cancel":
				patch := f.recipientPatch(job, "after@example.invalid", port)
				patch["outputs_version"] = pkg.NewUUID()
				patch["output_schedule"] = "none"
				f.update(job, patch, http.StatusConflict)
				f.checkEditUnchanged(job, run, initial)
			case "edit_failure_rollback":
				trigger := "r169_edit_" + job.ID[len(job.ID)-8:]
				f06APICheck(t, db.DB.Exec("CREATE TRIGGER "+trigger+" BEFORE UPDATE ON notification_delivery_receipts FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'synthetic edit failure'").Error == nil, "SETUP")
				t.Cleanup(func() { f06APICheck(t, db.DB.Exec("DROP TRIGGER IF EXISTS "+trigger).Error == nil, "SETUP") })
				patch := f.recipientPatch(job, "after@example.invalid", port)
				patch["output_schedule"] = "none"
				f.update(job, patch, http.StatusInternalServerError)
				f.checkEditUnchanged(job, run, initial)
			case "timing_only_edit_preserves_due":
				newDue := due.Add(24 * time.Hour)
				f.update(job, map[string]any{"output_at": newDue.Format(time.RFC3339)}, http.StatusOK)
				changed, receipt := f.job(job.ID), f.receipt(run)
				f06APICheck(t, changed.OutputAt != nil && changed.OutputAt.Equal(newDue) && receipt.DueAt != nil && receipt.DueAt.Equal(due) && receipt.Status == "pending" && receipt.AttemptCount == 0, "DUE")
				res := f.request(http.MethodGet, f.jobs()+"/"+job.ID+"/runs", f.ownerID, nil, "")
				var rows []struct {
					ID       string                         `json:"id"`
					Delivery notifications.RunDeliveryState `json:"delivery"`
				}
				f06APICheck(t, res.Code == http.StatusOK && json.Unmarshal(res.Body.Bytes(), &rows) == nil && len(rows) == 1 &&
					rows[0].ID == run.ID && rows[0].Delivery.State == notifications.DeliveryStatePending && rows[0].Delivery.DueAt != nil &&
					rows[0].Delivery.DueAt.Equal(due) && !strings.Contains(res.Body.String(), "output_key"), "PROJECTION")
			case "claim_before_edit":
				f.claimThenEdit(job, run, due, sink, port)
				sessions += sink.sessions.Load()
				fmt.Printf("F06-CASE %s %d %d 0\n", name, sink.sessions.Load(), sink.accepted.Load())
				return
			}
			fmt.Printf("F06-CASE %s 0 0 0\n", name)
		})
	}
	if !t.Failed() {
		f06APICheck(t, listenerStarts == 1 && sessions == 1, "TRANSPORT")
		fmt.Printf("F06-SINK %d %d %d\n", listenerStarts, listenerStarts, sessions)
		fmt.Println("F06-WITNESS edit_and_cancel_same_transaction")
		fmt.Println("F06-WITNESS claim_winner_keeps_pre_edit_output")
	}
}

func (f *f06API) checkCancelled(run models.JobRun, reason string, due time.Time) {
	f.t.Helper()
	// Sweeping an already due, cancelled output cannot consume a claim.
	f06APICheck(f.t, f.sweep(due) == nil, "CANCEL")
	receipt := f.receipt(run)
	f06APICheck(f.t, receipt.Status == "cancelled" && receipt.Reason == reason && receipt.AttemptCount == 0, "CANCEL")
}

func (f *f06API) checkEditUnchanged(job models.Job, run models.JobRun, original models.NotificationDeliveryReceipt) {
	f.t.Helper()
	stored, receipt := f.job(job.ID), f.receipt(run)
	f06APICheck(f.t, stored.Outputs == job.Outputs && stored.OutputsVersion == job.OutputsVersion && stored.OutputSchedule == job.OutputSchedule &&
		stored.OutputAt != nil && stored.OutputAt.Equal(*job.OutputAt) && receipt.ID == original.ID && receipt.Status == "pending" && receipt.AttemptCount == 0, "CANCEL")
}

func (f *f06API) claimThenEdit(job models.Job, run models.JobRun, due time.Time, sink *f06SMTPSink, port int) {
	f.t.Helper()
	edit := f.recipientPatch(job, "after@example.invalid", port)
	finished := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	var joined bool
	defer func() {
		cancel()
		sink.allow()
		if !joined {
			select {
			case <-finished:
			case <-time.After(5 * time.Second):
				f.t.Error("F06 did not join the owned sweep")
			}
		}
	}()
	go func() {
		finished <- notifications.NewDispatcher().SweepDue(ctx, db.DB, notifications.DueSweep{
			Now: due, StartedAt: due.Add(-24 * time.Hour), Limit: 8,
		})
	}()
	var recipient string
	select {
	case recipient = <-sink.data:
	case <-time.After(4 * time.Second):
		f06APICheck(f.t, false, "TRANSPORT")
	}
	f06APICheck(f.t, recipient == "<before@example.invalid>", "TRANSPORT")
	status := make(chan int, 1)
	go func() { status <- f.request(http.MethodPut, f.jobs()+"/"+job.ID, f.ownerID, edit, "").Code }()
	select {
	case code := <-status:
		f06APICheck(f.t, code == http.StatusOK, "CANCEL")
	case <-time.After(3 * time.Second):
		sink.allow()
		select {
		case <-status:
		case <-time.After(5 * time.Second):
			f.t.Error("F06 did not join the mounted edit")
		}
		f06APICheck(f.t, false, "CLAIM")
	}
	pending := f.receipt(run)
	f06APICheck(f.t, pending.Status == "sending" && pending.AttemptCount == 1, "CLAIM")
	sink.allow()
	select {
	case err := <-finished:
		joined = true
		f06APICheck(f.t, err == nil, "TRANSPORT")
	case <-time.After(4 * time.Second):
		f06APICheck(f.t, false, "TRANSPORT")
	}
	f06APICheck(f.t, f.sweep(due) == nil, "CLAIM")
	sent := f.receipt(run)
	f06APICheck(f.t, sent.Status == "sent" && sent.AttemptCount == 1 && sink.sessions.Load() == 1 && sink.accepted.Load() == 1, "TRANSPORT")
}
