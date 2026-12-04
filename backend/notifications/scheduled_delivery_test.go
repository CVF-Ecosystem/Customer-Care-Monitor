package notifications

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func f06Time(value string) time.Time {
	valueTime, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic("invalid F06 static fixture clock")
	}
	return valueTime
}

func TestF06OutputScheduleClock(t *testing.T) {
	parseZone := func(name string) *time.Location {
		location, err := time.LoadLocation(name)
		if err != nil {
			t.Fatal("could not load the embedded test timezone")
		}
		return location
	}
	vietnam := parseZone("Asia/Ho_Chi_Minh")
	newYork := parseZone("America/New_York")
	at := f06Time("2026-12-04T18:00:00+07:00")
	for _, test := range []struct {
		name      string
		schedule  OutputSchedule
		finish    string
		zone      *time.Location
		expectDue string
	}{
		{"instant_at_completion", OutputSchedule{Mode: "instant"}, "2026-12-04T01:00:00Z", vietnam, "2026-12-04T01:00:00Z"},
		{"one_time_future", OutputSchedule{Mode: "scheduled", At: &at}, "2026-12-04T09:00:00Z", vietnam, "2026-12-04T11:00:00Z"},
		{"one_time_past", OutputSchedule{Mode: "scheduled", At: &at}, "2026-12-04T12:00:00Z", vietnam, "2026-12-04T12:00:00Z"},
		{"cron_at_boundary", OutputSchedule{Mode: "cron", Cron: "0 8 * * *"}, "2026-12-04T01:00:00Z", vietnam, "2026-12-04T01:00:00Z"},
		{"cron_before_boundary", OutputSchedule{Mode: "cron", Cron: "0 8 * * *"}, "2026-12-04T00:59:59.999Z", vietnam, "2026-12-04T01:00:00Z"},
		{"workspace_midnight", OutputSchedule{Mode: "cron", Cron: "0 0 * * *"}, "2026-12-04T16:59:59Z", vietnam, "2026-12-04T17:00:00Z"},
		{"dst_gap", OutputSchedule{Mode: "cron", Cron: "30 2 * * *"}, "2026-03-08T06:00:00Z", newYork, "2026-03-09T06:30:00Z"},
		{"dst_overlap", OutputSchedule{Mode: "cron", Cron: "30 1 * * *"}, "2026-11-01T05:30:00.001Z", newYork, "2026-11-01T06:30:00Z"},
	} {
		t.Run(test.name, func(t *testing.T) {
			schedule, err := ValidateOutputSchedule(test.schedule)
			if err != nil {
				t.Fatal("valid test schedule was rejected")
			}
			due, err := schedule.DueAt(f06Time(test.finish), test.zone)
			if err != nil || due.Location() != time.UTC || !due.Equal(f06Time(test.expectDue)) {
				t.Fatalf("wrong actual UTC due instant: %v", due)
			}
			if test.name == "dst_overlap" {
				first, err := schedule.DueAt(f06Time("2026-11-01T05:30:00Z"), newYork)
				if err != nil || !first.Equal(f06Time("2026-11-01T05:30:00Z")) {
					t.Fatal("exact first overlap occurrence was lost")
				}
				lordHowe := parseZone("Australia/Lord_Howe")
				partialHourShift := OutputSchedule{Mode: "cron", Cron: "0 2 * * *"}
				due, err := partialHourShift.DueAt(f06Time("2026-04-04T15:15:00Z"), lordHowe)
				if err != nil || !due.Equal(f06Time("2026-04-04T15:30:00Z")) {
					t.Fatal("half-hour fallback skipped the next matching wall minute")
				}
			}
		})
	}
	t.Run("no_occurrence", func(t *testing.T) {
		schedule := OutputSchedule{Mode: "cron", Cron: "0 0 31 2 *"}
		if _, err := ValidateOutputSchedule(schedule); !errors.Is(err, ErrInvalidOutputSchedule) {
			t.Fatal("an undiscoverable expression passed validation")
		}
		if _, err := schedule.DueAt(at, vietnam); !errors.Is(err, ErrInvalidOutputSchedule) {
			t.Fatal("enrollment accepted a time with no future occurrence")
		}
	})
	t.Run("reject_invalid_grammar", func(t *testing.T) {
		for _, schedule := range []OutputSchedule{
			{Mode: "unknown"}, {Mode: "instant", At: &at}, {Mode: "none", Cron: "* * * * *"},
			{Mode: "scheduled"}, {Mode: "scheduled", At: &at, Cron: "* * * * *"},
			{Mode: "cron", Cron: "CRON_TZ=UTC 0 0 * * *"}, {Mode: "cron", Cron: "@daily"},
			{Mode: "cron", Cron: "0 0 0 * * *"}, {Mode: "cron", Cron: "60 0 * * *"}, {Mode: "cron", At: &at, Cron: "* * * * *"},
		} {
			if _, err := ValidateOutputSchedule(schedule); !errors.Is(err, ErrInvalidOutputSchedule) {
				t.Fatal("invalid schedule grammar or conflicting companion passed")
			}
		}
		normalized, err := ValidateOutputSchedule(OutputSchedule{Mode: "cron", Cron: " 3,17  4 * * 1-5 "})
		if err != nil || normalized.Cron != "3,17 4 * * 1-5" {
			t.Fatal("valid custom cron was lost")
		}
	})
	t.Run("invalid_zone_or_read_failure", func(t *testing.T) {
		f := r091NewOutboundFixture(t, "[]")
		q := f06QuietDB()
		ctx := context.Background()
		location, err := ReadOutputTimezone(ctx, q, f.job.TenantID)
		if err != nil || location.String() != "Asia/Ho_Chi_Minh" {
			t.Fatal("missing setting did not yield Vietnam workspace default")
		}
		setting := models.AppSetting{ID: pkg.NewUUID(), TenantID: f.job.TenantID, SettingKey: "timezone", ValuePlain: "America/New_York"}
		f06Must(t, q.Create(&setting).Error)
		t.Cleanup(func() { f06Must(t, q.Delete(&setting).Error) })
		location, err = ReadOutputTimezone(ctx, q, f.job.TenantID)
		if err != nil || location.String() != "America/New_York" {
			t.Fatal("explicit workspace location was lost")
		}
		for _, invalid := range []string{"", "Local", "Invalid/Timezone"} {
			f06Must(t, q.Model(&setting).Update("value_plain", invalid).Error)
			if _, err := ReadOutputTimezone(ctx, q, f.job.TenantID); !errors.Is(err, ErrInvalidOutputTimezone) {
				t.Fatal("present invalid workspace zone looked absent")
			}
		}
		const injectName = "f06_zone_read"
		f06Must(t, q.Callback().Query().Before("gorm:query").Register(injectName, func(tx *gorm.DB) {
			if tx.Statement.Table == "app_settings" {
				tx.AddError(errors.New("synthetic blocked timezone query"))
			}
		}))
		defer func() { f06Must(t, q.Callback().Query().Remove(injectName)) }()
		if _, err := ReadOutputTimezone(ctx, q, f.job.TenantID); !errors.Is(err, ErrOutputScheduleUnavailable) {
			t.Fatal("an unavailable timezone read looked absent")
		}
	})
	fmt.Println("F06-WITNESS utc_clock_workspace_dst")
}

func f06QuietDB() *gorm.DB { return db.DB.Session(&gorm.Session{Logger: logger.Discard}) }

func f06Must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal("synthetic database or delivery operation failed")
	}
}

func f06Expect(t *testing.T, ok bool, why string) {
	t.Helper()
	if !ok {
		t.Fatal(why)
	}
}

func f06Outputs(t *testing.T, outputs ...storedJobOutput) string {
	t.Helper()
	encoded, err := json.Marshal(outputs)
	f06Must(t, err)
	return string(encoded)
}

func f06Email(port int, recipient string) storedJobOutput {
	return storedJobOutput{ID: pkg.NewUUID(), OutputConfig: OutputConfig{
		Type: "email", SMTPHost: "127.0.0.1", SMTPPort: port,
		From: "sender@example.invalid", To: recipient + "@example.invalid",
	}}
}

func f06Key(f *r091OutboundFixture) DeliveryRunKey {
	return DeliveryRunKey{TenantID: f.job.TenantID, JobID: f.job.ID, RunID: f.run.ID}
}

func f06Enroll(t *testing.T, f *r091OutboundFixture, schedule OutputSchedule, finish time.Time) {
	t.Helper()
	err := f06QuietDB().Transaction(func(tx *gorm.DB) error {
		job, run, err := lockScheduledParents(tx, f06Key(f))
		if err != nil {
			return err
		}
		job.OutputSchedule, job.OutputAt, job.OutputCron = schedule.Mode, schedule.At, schedule.Cron
		job.OutputsVersion = pkg.NewUUID()
		if err := tx.Model(&models.Job{}).Where("tenant_id = ? AND id = ?", job.TenantID, job.ID).
			Updates(map[string]any{"output_schedule": schedule.Mode, "output_at": schedule.At, "output_cron": schedule.Cron, "outputs_version": job.OutputsVersion}).Error; err != nil {
			return err
		}
		run.FinishedAt = &finish
		if err := tx.Model(&run).Update("finished_at", finish).Error; err != nil {
			return err
		}
		enrollment, err := EnrollFinalizedRun(tx, job, run)
		if err != nil || enrollment.State != DeliveryStatePending {
			return errors.New("expected fixture enrollment to be pending")
		}
		f.job, f.run = job, run
		return nil
	})
	f06Must(t, err)
}

func f06Inventory(t *testing.T, f *r091OutboundFixture) (models.NotificationDeliveryManifest, []models.NotificationDeliveryReceipt) {
	t.Helper()
	manifest, rows, err := readScheduledInventory(f06QuietDB(), f06Key(f))
	f06Must(t, err)
	return manifest, rows
}

func f06Receipt(t *testing.T, f *r091OutboundFixture) models.NotificationDeliveryReceipt {
	t.Helper()
	_, rows := f06Inventory(t, f)
	f06Expect(t, len(rows) == 1, "fixture lacks its single durable receipt")
	return rows[0]
}

func f06Marked(t *testing.T, f *r091OutboundFixture) bool {
	t.Helper()
	var result models.JobResult
	f06Must(t, f06QuietDB().Where("tenant_id = ? AND job_run_id = ? AND id = ?", f.job.TenantID, f.run.ID, f.result.ID).Take(&result).Error)
	return result.NotifiedAt != nil
}

func f06State(t *testing.T, f *r091OutboundFixture, state DeliveryState, reason DeliveryReason) {
	t.Helper()
	projected, err := ListDeliveryStates(context.Background(), f06QuietDB(), f.job.TenantID, f.job.ID, []string{f.run.ID})
	f06Must(t, err)
	view, found := projected[f.run.ID]
	f06Expect(t, found && view.State == state && view.Reason == reason && (view.DueAt != nil) == (state == DeliveryStatePending),
		"scoped readback projected the wrong delivery state, due or reason")
}

func f06EditOutputs(t *testing.T, f *r091OutboundFixture, change func(models.Job) (string, error)) {
	t.Helper()
	err := f06QuietDB().Transaction(func(tx *gorm.DB) error {
		before, _, err := lockScheduledParents(tx, f06Key(f))
		if err != nil {
			return err
		}
		after := before
		after.Outputs, err = change(before)
		if err != nil {
			return err
		}
		after.OutputsVersion = pkg.NewUUID()
		if err := CancelPendingForJobEdit(tx, before, after, time.Now()); err != nil {
			return err
		}
		if err := tx.Model(&before).Where("tenant_id = ?", before.TenantID).
			Updates(map[string]any{"outputs": after.Outputs, "outputs_version": after.OutputsVersion}).Error; err != nil {
			return err
		}
		f.job = after
		return nil
	})
	f06Must(t, err)
}

func f06SecondRun(t *testing.T, first *r091OutboundFixture) *r091OutboundFixture {
	t.Helper()
	next := *first
	next.run.ID = pkg.NewUUID()
	next.run.FinishedAt = nil
	next.result.ID, next.result.JobRunID = pkg.NewUUID(), next.run.ID
	f06Must(t, f06QuietDB().Create(&next.run).Error)
	f06Must(t, f06QuietDB().Create(&next.result).Error)
	return &next
}

func f06WitnessCheck(t *testing.T, code string, ok bool, failure string) {
	t.Helper()
	if !ok {
		fmt.Printf("F06-DIAG %s %s\n", path.Base(t.Name()), code)
		t.Fatal(failure)
	}
}

const f06RestartChild = "F06_RESTART_CHILD"

type f06RestartInput struct {
	Key  DeliveryRunKey
	Zone string
}

func TestF06DueWorkerChild(t *testing.T) {
	raw := os.Getenv(f06RestartChild)
	if raw == "" {
		t.Skip("owned restart child requires the named parent fixture")
	}
	var input f06RestartInput
	f06Must(t, json.Unmarshal([]byte(raw), &input))
	f06Expect(t, input.Zone == "Pacific/Honolulu" || input.Zone == "Asia/Ho_Chi_Minh", "unexpected child fixture timezone")
	// Only the owned restart case enters here. Children inherit the synthetic
	// DB DSN, run in the same loopback namespace, and never start a listener.
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Fatal("missing owned DB fixture")
	}
	configuration, err := mysql.ParseDSN(dsn)
	f06Must(t, err)
	f06Expect(t, configuration.Net == "tcp" && configuration.Addr == "127.0.0.1:3306" &&
		configuration.DBName == "r169f06" && configuration.User == "r169worker", "unexpected child fixture database")
	configuration.Loc, err = time.LoadLocation(input.Zone)
	f06Must(t, err)
	f06Must(t, db.Connect(configuration.FormatDSN(), true))
	defer db.Close()
	now := time.Now().UTC()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	q := f06QuietDB()
	manifest, rows, err := readScheduledInventory(q.WithContext(ctx), input.Key)
	f06Must(t, err)
	_, valid := verifyScheduledInventory(manifest, rows)
	f06Expect(t, valid && len(rows) == 1 && manifest.DueAt.Before(now), "child did not observe an overdue durable enrollment")
	first := input.Zone == "Pacific/Honolulu"
	f06Expect(t, (first && isQueued(rows[0]) && !rows[0].CatchupUsed) ||
		(!first && isAccepted(rows[0]) && rows[0].CatchupUsed), "child observed the wrong startup cohort")
	priorAttempt := rows[0].ActiveAttemptID
	f06Must(t, NewDispatcher().SweepDue(ctx, q, DueSweep{Now: now, StartedAt: now, Limit: 8}))
	after, rows, err := readScheduledInventory(q.WithContext(ctx), input.Key)
	f06Must(t, err)
	f06Expect(t, after.ManifestHash == manifest.ManifestHash && after.MarkedAt != nil && len(rows) == 1 &&
		isAccepted(rows[0]) && rows[0].CatchupUsed && rows[0].AttemptCount == 1 &&
		(first || rows[0].ActiveAttemptID == priorAttempt), "child sweep altered or failed to complete the single catch-up")
}

func f06JoinRestart(t *testing.T, input f06RestartInput) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	binary, err := os.Executable()
	f06Must(t, err)
	f06Expect(t, binary == "/tests/notifications.test", "restart executable is outside the reviewed read-only mount")
	data, err := json.Marshal(input)
	f06Must(t, err)
	command := exec.CommandContext(ctx, binary, "-test.run=^TestF06DueWorkerChild$", "-test.count=1", "-test.parallel=1", "-test.timeout=12s")
	command.Env = []string{"TEST_DB_DSN=" + os.Getenv("TEST_DB_DSN"), f06RestartChild + "=" + string(data)}
	command.Stdout, command.Stderr = io.Discard, io.Discard
	f06Must(t, command.Start())
	pid := command.Process.Pid
	f06Must(t, command.Wait())
	f06Expect(t, pid > 0 && pid != os.Getpid(), "restart did not join a distinct child process")
	return pid
}

func f06AtDataBoundary(t *testing.T, sink *r091DeliverySMTPServer, gate *r091SMTPGate, key r091SMTPDataKey, send func(context.Context) error, observe func()) error {
	t.Helper()
	before := sink.connectionCount()
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	result, joined := make(chan error, 1), make(chan struct{})
	go func() {
		defer close(joined)
		result <- send(ctx)
	}()
	defer func() {
		gate.release()
		cancel()
		<-joined
	}()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case seen := <-sink.gatedDataReady:
		f06WitnessCheck(t, "TRANSPORT", seen.connection > before, "DATA did not belong to a new SMTP connection")
		f06WitnessCheck(t, "TRANSPORT", seen.key == key, "DATA did not match the scoped recipient and attempt ordinal")
		f06WitnessCheck(t, "TRANSPORT", seen.gate == gate, "DATA did not reach the expected gate")
	case <-joined:
		f06WitnessCheck(t, "TRANSPORT", false, "delivery returned before its gated DATA boundary")
	case <-timer.C:
		f06WitnessCheck(t, "TRANSPORT", false, "expected gated DATA boundary was not observed")
	}
	observe()
	gate.release()
	return <-result
}

func TestF06ScheduledDeliveryCampaign(t *testing.T) {
	// A single loopback listener serves the entire matrix. Distinct synthetic
	// recipients select replies, and only the asserted winning claims use gates.
	claimGate, raceGate := r091NewSMTPGate(), r091NewSMTPGate()
	spentData := r091SMTPDataKey{recipient: "spent@example.invalid", ordinal: 2}
	raceData := r091SMTPDataKey{recipient: "race@example.invalid", ordinal: 1}
	replies := map[string][]string{
		"retry@example.invalid":          {"451 synthetic not accepted", "250 synthetic accepted"},
		"spent@example.invalid":          {"451 synthetic not accepted"},
		"unknown@example.invalid":        {""},
		"marker-unknown@example.invalid": {""},
	}
	const account = "f06-synthetic"
	const rotatedPass = "f06-password-rotated"
	auth := "AUTH PLAIN " + base64.StdEncoding.EncodeToString([]byte("\x00"+account+"\x00"+rotatedPass))
	sink := r091StartDeliverySMTP(t, r091DeliverySMTPPlan{
		defaultDataReply: "250 synthetic accepted", replyByRecipient: replies,
		authRecipient: "rotated@example.invalid", expectedAuth: auth,
		dataGates: map[r091SMTPDataKey]*r091SMTPGate{spentData: claimGate, raceData: raceGate},
	})
	ctx := context.Background()
	dispatcher := NewDispatcher()
	finish := time.Now().UTC().Add(-10 * time.Minute).Round(time.Millisecond)
	normalStart := finish.Add(-time.Minute)
	sweep := func(now, started time.Time) error {
		return dispatcher.SweepDue(ctx, f06QuietDB(), DueSweep{Now: now, StartedAt: started, Limit: 20})
	}
	instant := OutputSchedule{Mode: "instant"}
	makeRun := func(t *testing.T, schedule OutputSchedule, outputs ...storedJobOutput) *r091OutboundFixture {
		t.Helper()
		f := r091NewOutboundFixture(t, f06Outputs(t, outputs...))
		f06Enroll(t, f, schedule, finish)
		return f
	}
	email := func(recipient string) storedJobOutput { return f06Email(sink.port(), recipient) }
	caseRun := func(name string, expectedSessions, expectedAccepted, expectedJoins int, test func(*testing.T) int) {
		t.Run(name, func(t *testing.T) {
			startSessions, startAccepted := sink.outcomeCounts()
			joins := test(t)
			sessions, accepted := sink.outcomeCounts()
			sessions, accepted = sessions-startSessions, accepted-startAccepted
			f06Expect(t, sessions == expectedSessions && accepted == expectedAccepted && joins == expectedJoins,
				"unexpected SMTP session, accepted DATA or joined child count")
			fmt.Printf("F06-CASE %s %d %d %d\n", name, sessions, accepted, joins)
		})
	}

	caseRun("instant_due", 1, 1, 0, func(t *testing.T) int {
		f := makeRun(t, instant, email("instant"))
		f06State(t, f, DeliveryStatePending, "")
		f06Must(t, dispatcher.SendDueRun(ctx, f06QuietDB(), f06Key(f), finish.Add(-time.Millisecond)))
		f06Expect(t, f06Receipt(t, f).AttemptCount == 0, "fast path claimed before the durable due instant")
		const markerFault = "f06_synthetic_marker_failure"
		q := f06QuietDB()
		f06Must(t, q.Callback().Update().Before("gorm:update").Register(markerFault, func(tx *gorm.DB) {
			if tx.Statement.Table == "job_results" {
				tx.AddError(errors.New("synthetic marker write failure"))
			}
		}))
		faultActive := true
		defer func() {
			if faultActive {
				f06Must(t, q.Callback().Update().Remove(markerFault))
			}
		}()
		f06Expect(t, dispatcher.SendDueRun(ctx, q, f06Key(f), finish) != nil, "marker write failure was hidden")
		row := f06Receipt(t, f)
		f06Expect(t, isAccepted(row) && !row.CatchupUsed && !f06Marked(t, f), "marker failure lost independent accepted receipt evidence")
		f06Must(t, q.Callback().Update().Remove(markerFault))
		faultActive = false
		f06Must(t, sweep(finish.Add(time.Second), normalStart))
		manifest, _ := f06Inventory(t, f)
		f06Expect(t, manifest.MarkedAt != nil && f06Marked(t, f), "sweep failed to repair the missing marker without transport")
		f06State(t, f, DeliveryStateSent, "")
		// A marker could also have been interrupted before an authorized purge.
		// The accepted receipt survives, while the missing capture leaves the sweep.
		f06Must(t, q.Model(&manifest).Update("marked_at", nil).Error)
		f06Must(t, q.Delete(&f.result).Error)
		f06Must(t, sweep(finish.Add(2*time.Second), normalStart))
		manifest, _ = f06Inventory(t, f)
		f06Expect(t, manifest.MarkerBlocked && manifest.MarkedAt == nil && isAccepted(f06Receipt(t, f)),
			"purged capture retained a permanent head-of-line marker repair")
		return 0
	})

	caseRun("one_time_due", 1, 1, 0, func(t *testing.T) int {
		at := finish.Add(10 * time.Second)
		f := makeRun(t, OutputSchedule{Mode: "scheduled", At: &at}, email("one-time"))
		f06Must(t, dispatcher.SendDueRun(ctx, f06QuietDB(), f06Key(f), at))
		f06Must(t, sweep(at.Add(-time.Millisecond), normalStart))
		pending := f06Receipt(t, f)
		f06Expect(t, pending.DueAt != nil && pending.DueAt.Equal(at) && isQueued(pending), "scheduled instant was not preserved or an early claim occurred")
		f06Must(t, sweep(at, normalStart))
		f06Expect(t, isAccepted(f06Receipt(t, f)) && f06Marked(t, f), "elapsed one-time due did not deliver")
		return 0
	})

	caseRun("two_runs_same_cron_tick", 2, 2, 0, func(t *testing.T) int {
		schedule := OutputSchedule{Mode: "cron", Cron: "* * * * *"}
		first := makeRun(t, schedule, email("same-tick"))
		second := f06SecondRun(t, first)
		f06Enroll(t, second, schedule, finish)
		row1, row2 := f06Receipt(t, first), f06Receipt(t, second)
		f06Expect(t, row1.ID != row2.ID && row1.OutputKey == row2.OutputKey &&
			row1.ManifestHash != row2.ManifestHash && row1.DueAt.Equal(*row2.DueAt), "same tick coalesced independent run obligations")
		f06Must(t, sweep(*row1.DueAt, normalStart))
		f06Expect(t, f06Marked(t, first) && f06Marked(t, second), "same-minute runs did not both finish")
		fmt.Println("F06-WITNESS two_runs_keep_same_tick_independent")
		return 0
	})

	caseRun("startup_pending_only_once", 1, 1, 2, func(t *testing.T) int {
		f := makeRun(t, instant, email("startup"))
		firstPID := f06JoinRestart(t, f06RestartInput{Key: f06Key(f), Zone: "Pacific/Honolulu"})
		first := f06Receipt(t, f)
		f06Expect(t, isAccepted(first) && first.CatchupUsed && first.AttemptCount == 1 && f06Marked(t, f),
			"first restarted process did not spend the durable startup allowance")
		secondPID := f06JoinRestart(t, f06RestartInput{Key: f06Key(f), Zone: "Asia/Ho_Chi_Minh"})
		f06Expect(t, firstPID != secondPID, "both joined restart children reported the same process identity")
		second := f06Receipt(t, f)
		f06Expect(t, first.ID == second.ID && first.ActiveAttemptID == second.ActiveAttemptID &&
			second.AttemptCount == 1 && second.CatchupUsed, "second restart replayed or altered the completed catch-up")
		return len([]int{firstPID, secondPID})
	})

	caseRun("known_unsent_one_catchup", 2, 1, 0, func(t *testing.T) int {
		f := makeRun(t, instant, email("retry"))
		f06Expect(t, errors.Is(sweep(finish, normalStart), errScheduledAttemptIncomplete), "known SMTP pre-acceptance rejection was hidden")
		first := f06Receipt(t, f)
		f06Expect(t, isKnownUnsent(first) && first.AttemptCount == 1 && !first.CatchupUsed && !f06Marked(t, f), "normal rejection spent catch-up or marked results")
		f06State(t, f, DeliveryStatePending, reasonKnownUnsent)
		restart := time.Now().UTC().Add(time.Second)
		f06Must(t, sweep(restart, normalStart))
		f06Expect(t, f06Receipt(t, f).AttemptCount == 1, "same fixed startup cutoff retried a new failure")
		f06Must(t, sweep(restart, restart))
		final := f06Receipt(t, f)
		f06Expect(t, isAccepted(final) && final.CatchupUsed && final.AttemptCount == 2 && final.ActiveAttemptID != first.ActiveAttemptID &&
			f06Marked(t, f), "next startup did not consume and finish the only eligible catch-up")
		f06Must(t, sweep(restart.Add(time.Second), restart.Add(time.Second)))
		return 0
	})

	caseRun("catchup_consumed_at_claim", 2, 0, 0, func(t *testing.T) int {
		f := makeRun(t, instant, email("spent"))
		f06Expect(t, errors.Is(sweep(finish, normalStart), errScheduledAttemptIncomplete), "initial failure did not persist")
		prior := f06Receipt(t, f)
		f06WitnessCheck(t, "CATCHUP", isKnownUnsent(prior) && prior.AttemptCount == 1 && !prior.CatchupUsed,
			"initial rejection did not leave one known-unsent attempt with catch-up available")
		next := time.Now().UTC().Add(time.Second)
		err := f06AtDataBoundary(t, sink, claimGate, spentData, func(ctx context.Context) error {
			return dispatcher.SweepDue(ctx, f06QuietDB(), DueSweep{Now: next, StartedAt: next, Limit: 10})
		}, func() {
			claim := f06Receipt(t, f)
			f06WitnessCheck(t, "CLAIM", claim.Status == deliverySending, "second attempt was not sending at gated DATA")
			f06WitnessCheck(t, "CATCHUP", claim.CatchupUsed, "catch-up was not durably consumed at the second claim")
			f06WitnessCheck(t, "CLAIM", claim.AttemptCount == 2, "second gated attempt had the wrong durable attempt count")
			f06WitnessCheck(t, "CLAIM", claim.ActiveAttemptID != "", "second gated attempt had no durable active attempt ID")
			f06WitnessCheck(t, "CLAIM", claim.ActiveAttemptID != prior.ActiveAttemptID, "second gated attempt reused the prior attempt ID")
			f06Must(t, sweep(next.Add(time.Second), next.Add(time.Second)))
			competing := f06Receipt(t, f)
			f06WitnessCheck(t, "CLAIM", competing.Status == deliverySending && competing.ActiveAttemptID == claim.ActiveAttemptID &&
				competing.AttemptCount == 2 && competing.CatchupUsed, "competing sweep changed the gated second claim")
		})
		f06Expect(t, errors.Is(err, errScheduledAttemptIncomplete), "second known rejection was hidden")
		f06State(t, f, DeliveryStateHeld, reasonCatchupExhausted)
		f06Must(t, sweep(next.Add(10*time.Second), next.Add(10*time.Second)))
		f06Expect(t, f06Receipt(t, f).AttemptCount == 2 && !f06Marked(t, f), "restart restored catch-up or marked failed results")
		fmt.Println("F06-WITNESS startup_catchup_is_durable")
		return 0
	})

	caseRun("sent_sending_unknown_are_not_replayed", 2, 1, 0, func(t *testing.T) int {
		sent := makeRun(t, instant, email("known-sent"))
		f06Must(t, dispatcher.SendDueRun(ctx, f06QuietDB(), f06Key(sent), finish))
		unknown := makeRun(t, instant, email("unknown"))
		f06Expect(t, errors.Is(dispatcher.SendDueRun(ctx, f06QuietDB(), f06Key(unknown), finish), errScheduledAttemptIncomplete),
			"missing SMTP final response was treated as accepted")
		sending := makeRun(t, instant, email("unconfirmed-inflight"))
		pending := f06Receipt(t, sending)
		claim, err := claimScheduledOutput(ctx, f06QuietDB(), f06Key(sending), pending.OutputKey, DueSweep{Now: finish}, true)
		f06Must(t, err)
		f06Expect(t, claim != nil, "could not persist synthetic crash-left sending claim")
		restart := time.Now().UTC()
		f06Must(t, sweep(restart, restart))
		f06Must(t, dispatcher.SendDueRun(ctx, f06QuietDB(), f06Key(unknown), restart))
		f06Expect(t, isAccepted(f06Receipt(t, sent)) && f06Receipt(t, unknown).Status == deliveryUnknown &&
			f06Receipt(t, sending).Status == deliverySending && !f06Marked(t, sending) && !f06Marked(t, unknown),
			"ambiguity was replayed or rendered complete")
		f06State(t, unknown, DeliveryStateUnknown, reasonAcceptanceUnknown)
		return 0
	})

	caseRun("stable_ids_rotation_reorder", 2, 2, 0, func(t *testing.T) int {
		first, second := email("rotated"), email("rotated")
		first.SMTPUser, second.SMTPUser = account, account
		first.SMTPPass, second.SMTPPass = "f06-password-original", "f06-password-original"
		f := makeRun(t, instant, first, second)
		oldManifest, oldRows := f06Inventory(t, f)
		f06Expect(t, len(oldRows) == 2 && oldRows[0].OutputKey != oldRows[1].OutputKey,
			"identical recipients collapsed independent stable output IDs")
		f06EditOutputs(t, f, func(before models.Job) (string, error) {
			input := func(output storedJobOutput) map[string]any {
				return map[string]any{
					"id": output.ID, "type": "email", "smtp_host": output.SMTPHost, "smtp_port": output.SMTPPort,
					"smtp_user": output.SMTPUser, "from": output.From, "to": output.To,
					"secret_action": "replace", "smtp_pass": rotatedPass,
				}
			}
			raw, _ := json.Marshal([]map[string]any{input(second), input(first)})
			return MergeJobOutputs(before, before.OutputsVersion, raw)
		})
		newManifest, newRows := f06Inventory(t, f)
		f06Expect(t, newManifest.ManifestHash == oldManifest.ManifestHash && newManifest.OutputsRevision == oldManifest.OutputsRevision &&
			newManifest.OutputsRevision != f.job.OutputsVersion && len(newRows) == 2 &&
			newRows[0].ID == oldRows[0].ID && newRows[1].ID == oldRows[1].ID && isQueued(newRows[0]) && isQueued(newRows[1]),
			"credential rotation or reorder silently replaced, edited or cancelled frozen receipt identities")
		before := sink.connectionCount()
		f06Must(t, sweep(finish, normalStart))
		accepted := sink.observedAuthData()
		f06WitnessCheck(t, "TRANSPORT", len(accepted) == 2, "rotation did not record two accepted DATA responses")
		f06WitnessCheck(t, "TRANSPORT", accepted[0].connection > before, "first accepted rotation DATA lacked a new SMTP connection")
		f06WitnessCheck(t, "TRANSPORT", accepted[1].connection > before, "second accepted rotation DATA lacked a new SMTP connection")
		f06WitnessCheck(t, "TRANSPORT", accepted[0].connection != accepted[1].connection, "rotation reused one connection for both acceptance records")
		f06WitnessCheck(t, "TRANSPORT", accepted[0].matchedAuth, "first accepted rotation connection did not use the current credential")
		f06WitnessCheck(t, "TRANSPORT", accepted[1].matchedAuth, "second accepted rotation connection did not use the current credential")
		_, completed := f06Inventory(t, f)
		f06WitnessCheck(t, "PERSISTENCE", len(completed) == 2, "rotation did not retain both durable output receipts")
		for i, row := range completed {
			f06WitnessCheck(t, "PERSISTENCE", row.ID == oldRows[i].ID && row.OutputKey == oldRows[i].OutputKey,
				"rotation acceptance did not complete the original stable receipt")
			f06WitnessCheck(t, "PERSISTENCE", isAccepted(row) && row.AttemptCount == 1,
				"rotation receipt did not durably record its first accepted attempt")
		}
		f06WitnessCheck(t, "PERSISTENCE", completed[0].ActiveAttemptID != completed[1].ActiveAttemptID,
			"two stable receipts shared one active attempt ID")
		f06WitnessCheck(t, "PERSISTENCE", f06Marked(t, f), "rotation did not mark the captured result delivered")
		fmt.Println("F06-WITNESS stable_f01_ids_and_claim_credentials")
		return 0
	})

	caseRun("two_workers_one_claim", 1, 1, 0, func(t *testing.T) int {
		f := makeRun(t, instant, email("race"))
		err := f06AtDataBoundary(t, sink, raceGate, raceData, func(ctx context.Context) error {
			return dispatcher.SendDueRun(ctx, f06QuietDB(), f06Key(f), finish)
		}, func() {
			f06Must(t, sweep(finish, normalStart))
			row := f06Receipt(t, f)
			f06Expect(t, row.Status == deliverySending && row.AttemptCount == 1 && !f06Marked(t, f), "competing worker acquired or completed the claim")
		})
		f06Must(t, err)
		row := f06Receipt(t, f)
		f06Expect(t, isAccepted(row) && row.AttemptCount == 1 && f06Marked(t, f), "winning claim was not uniquely completed")
		return 0
	})

	caseRun("notified_only_after_all", 2, 1, 0, func(t *testing.T) int {
		f := makeRun(t, instant, email("marker-accepted"), email("marker-unknown"))
		f06Expect(t, errors.Is(sweep(finish, normalStart), errScheduledAttemptIncomplete), "mixed acceptance looked complete")
		manifest, rows := f06Inventory(t, f)
		f06Expect(t, len(rows) == 2 && manifest.MarkedAt == nil && !f06Marked(t, f), "partial delivery marked the entire run")
		f06Expect(t, (isAccepted(rows[0]) && rows[1].Status == deliveryUnknown) ||
			(isAccepted(rows[1]) && rows[0].Status == deliveryUnknown), "mixed durable receipts lost acceptance or uncertainty")
		f06State(t, f, DeliveryStateUnknown, reasonAcceptanceUnknown)
		f06Must(t, sweep(time.Now().UTC(), normalStart))
		f06Expect(t, !f06Marked(t, f), "marker reconciliation inferred a send from uncertainty")
		fmt.Println("F06-WITNESS marker_waits_for_all_and_repairs_without_send")
		return 0
	})

	caseRun("missing_parent_or_result_holds", 0, 0, 0, func(t *testing.T) int {
		parent := makeRun(t, instant, email("deleted-parent"))
		result := makeRun(t, instant, email("deleted-result"))
		f06Must(t, f06QuietDB().Delete(&parent.run).Error)
		f06Must(t, f06QuietDB().Delete(&result.result).Error)
		f06Must(t, sweep(finish, normalStart))
		f06State(t, parent, DeliveryStateHeld, reasonBindingUnavailable)
		f06State(t, result, DeliveryStateHeld, ReasonResultsRemoved)
		f06Expect(t, f06Receipt(t, parent).AttemptCount == 0 && f06Receipt(t, result).AttemptCount == 0, "missing binding initiated an attempt")
		return 0
	})

	caseRun("template_changed_cancels", 0, 0, 0, func(t *testing.T) int {
		output := email("template")
		output.Template, output.CustomTemplate = "custom", "original {{content}}"
		f := makeRun(t, instant, output)
		edit := func(value string) {
			f06EditOutputs(t, f, func(before models.Job) (string, error) {
				raw, _ := json.Marshal([]map[string]any{{
					"id": output.ID, "type": "email", "smtp_host": output.SMTPHost, "smtp_port": output.SMTPPort,
					"from": output.From, "to": output.To, "secret_action": "keep", "template": "custom", "custom_template": value,
				}})
				return MergeJobOutputs(before, before.OutputsVersion, raw)
			})
		}
		saved := f06Receipt(t, f)
		edit("different {{content}}")
		f06State(t, f, DeliveryStateCancelled, reasonTemplateChanged)
		edit(output.CustomTemplate)
		f06Must(t, sweep(finish, normalStart))
		now := f06Receipt(t, f)
		f06Expect(t, now.ID == saved.ID && now.OutputKey == saved.OutputKey && now.DueAt.Equal(*saved.DueAt) && now.AttemptCount == 0 && !f06Marked(t, f),
			"restoring the template reactivated the cancelled output")
		f06State(t, f, DeliveryStateCancelled, reasonTemplateChanged)
		return 0
	})

	caseRun("expired_uncertain_claim_holds", 0, 0, 0, func(t *testing.T) int {
		f := makeRun(t, instant, email("expired-inflight"))
		row := f06Receipt(t, f)
		claim, err := claimScheduledOutput(ctx, f06QuietDB(), f06Key(f), row.OutputKey, DueSweep{Now: finish}, true)
		f06Must(t, err)
		f06Expect(t, claim != nil, "could not persist synthetic elapsed claim")
		later := time.Now().UTC()
		f06Must(t, sweep(later, later))
		expired := f06Receipt(t, f)
		f06Expect(t, expired.Status == deliverySending && expired.ActiveAttemptID == claim.logID && expired.AttemptCount == 1 && !f06Marked(t, f), "elapsed uncertainty was replayed")
		f06State(t, f, DeliveryStateUnknown, reasonAcceptanceUnknown)
		fmt.Println("F06-WITNESS elapsed_claim_and_edit_hold_proof")
		return 0
	})

	caseRun("legacy_failed_receipt_excluded", 0, 0, 0, func(t *testing.T) int {
		f := r091NewOutboundFixture(t, f06Outputs(t, email("legacy")))
		set, err := freezeDeliverySet(ctx, f.job, f.run)
		f06Must(t, err)
		f06Expect(t, set != nil && set.manifest.ScheduleVersion == 0, "retained legacy fixture accidentally created a scheduled enrollment")
		row := f06Receipt(t, f)
		f06Must(t, f06QuietDB().Model(&row).Updates(map[string]any{
			"status": deliveryFailedStatus, "attempt_count": 1, "safe_error": "delivery failed at data_reply_451",
		}).Error)
		later := time.Now().UTC()
		f06Must(t, sweep(later, later))
		row = f06Receipt(t, f)
		projected, err := ListDeliveryStates(ctx, f06QuietDB(), f.job.TenantID, f.job.ID, []string{f.run.ID})
		f06Must(t, err)
		f06Expect(t, row.Status == deliveryFailedStatus && row.DueAt == nil && row.AttemptCount == 1 && !row.CatchupUsed &&
			len(projected) == 0 && !f06Marked(t, f), "unsupported old failure acquired a new schedule or state")
		fmt.Println("F06-WITNESS unknown_and_legacy_never_send")
		return 0
	})
}
