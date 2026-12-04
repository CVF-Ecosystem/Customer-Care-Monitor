package notifications

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DeliveryRunKey struct {
	TenantID string
	JobID    string
	RunID    string
}

type RunEnrollment struct {
	State        DeliveryState
	ScheduleMode string
	ManifestHash string
}

type DeliveryState string
type DeliveryReason string

const (
	DeliveryStateNone      DeliveryState = "none"
	DeliveryStatePending   DeliveryState = "pending"
	DeliveryStateSending   DeliveryState = "sending"
	DeliveryStateSent      DeliveryState = "sent"
	DeliveryStateCancelled DeliveryState = "cancelled"
	DeliveryStateHeld      DeliveryState = "held"
	DeliveryStateUnknown   DeliveryState = "unknown"

	ReasonJobDeleted     DeliveryReason = "job_deleted"
	ReasonResultsRemoved DeliveryReason = "results_removed"

	reasonOutputDisabled     DeliveryReason = "output_disabled"
	reasonOutputRemoved      DeliveryReason = "output_removed"
	reasonRecipientChanged   DeliveryReason = "recipient_changed"
	reasonTemplateChanged    DeliveryReason = "template_changed"
	reasonInvalidSchedule    DeliveryReason = "invalid_output_schedule"
	reasonInvalidZone        DeliveryReason = "invalid_output_timezone"
	reasonInvalidOutputs     DeliveryReason = "invalid_output_configuration"
	reasonKnownUnsent        DeliveryReason = "known_unsent"
	reasonCatchupExhausted   DeliveryReason = "catchup_exhausted"
	reasonAcceptanceUnknown  DeliveryReason = "acceptance_unknown"
	reasonTransportHeld      DeliveryReason = "transport_configuration"
	reasonBindingUnavailable DeliveryReason = "delivery_binding_unavailable"

	// This threshold affects readback only. A sending receipt is never claimable.
	sendingVisibleFor = 2 * time.Minute
	maxDueSweep       = 100
)

type RunDeliveryState struct {
	State  DeliveryState  `json:"state"`
	DueAt  *time.Time     `json:"due_at,omitempty"`
	Reason DeliveryReason `json:"reason,omitempty"`
}

type DueSweep struct {
	Now       time.Time
	StartedAt time.Time
	Limit     int
}

var errScheduledAttemptIncomplete = errors.New("scheduled_delivery_incomplete")

func enrollmentHeldReason(reason DeliveryReason) bool {
	return reason == reasonInvalidSchedule || reason == reasonInvalidZone || reason == reasonInvalidOutputs
}

func scheduledDB(ctx context.Context, db *gorm.DB) *gorm.DB {
	return db.WithContext(ctx).Session(&gorm.Session{Logger: logger.Discard})
}

func lockScheduledParents(tx *gorm.DB, key DeliveryRunKey) (models.Job, models.JobRun, error) {
	var job models.Job
	var run models.JobRun
	if err := lockedRows(tx).Where("tenant_id = ? AND id = ?", key.TenantID, key.JobID).Take(&job).Error; err != nil {
		return job, run, err
	}
	err := lockedRows(tx).Where("tenant_id = ? AND job_id = ? AND id = ?", key.TenantID, key.JobID, key.RunID).Take(&run).Error
	return job, run, err
}

func findScheduledReceipt(rows []models.NotificationDeliveryReceipt, key string) (models.NotificationDeliveryReceipt, bool) {
	index, found := slices.BinarySearchFunc(rows, key, func(row models.NotificationDeliveryReceipt, key string) int {
		return strings.Compare(row.OutputKey, key)
	})
	if !found {
		return models.NotificationDeliveryReceipt{}, false
	}
	return rows[index], true
}

func dueReceipt(row models.NotificationDeliveryReceipt, sweep DueSweep) (eligible, catchup bool) {
	if row.DueAt == nil || row.DueAt.After(sweep.Now) || row.SentAt != nil {
		return false, false
	}
	switch {
	case isQueued(row):
		// Enrollment's bound finish is always at or before its due instant.
		overdue := !sweep.StartedAt.IsZero() && row.DueAt.Before(sweep.StartedAt)
		return !row.CatchupUsed, overdue
	case isKnownUnsent(row):
		catchup = !sweep.StartedAt.IsZero() && !row.CatchupUsed && row.AttemptCount == 1 && row.AttemptEndedAt.Before(sweep.StartedAt)
		return catchup, catchup
	default:
		return false, false
	}
}

func isQueued(row models.NotificationDeliveryReceipt) bool {
	return row.Status == deliveryPending && row.AttemptCount == 0 && row.ActiveAttemptID == "" &&
		row.Reason == "" && row.ClaimedAt == nil && row.AttemptEndedAt == nil
}

func isKnownUnsent(row models.NotificationDeliveryReceipt) bool {
	return row.Status == deliveryFailedStatus && row.Reason == string(reasonKnownUnsent) && row.AttemptCount > 0 &&
		row.ActiveAttemptID != "" && row.ClaimedAt != nil && row.AttemptEndedAt != nil
}

func isAccepted(row models.NotificationDeliveryReceipt) bool {
	return row.Status == deliverySent && row.Reason == "" && row.SentAt != nil && row.AttemptCount > 0 &&
		row.ActiveAttemptID != "" && row.ClaimedAt != nil && row.AttemptEndedAt != nil
}

func changeUnclaimedReceipt(tx *gorm.DB, row models.NotificationDeliveryReceipt, state DeliveryState, reason DeliveryReason, now time.Time) error {
	if !isQueued(row) && !isKnownUnsent(row) {
		return nil
	}
	change := receiptCondition(tx, row).Where("due_at IS NOT NULL AND sent_at IS NULL").
		Updates(map[string]any{"status": state, "reason": reason, "updated_at": now})
	if change.Error != nil || change.RowsAffected != 1 {
		return ErrOutputScheduleUnavailable
	}
	return nil
}

func readCapturedResults(tx *gorm.DB, key DeliveryRunKey, ids []string) ([]models.JobResult, bool, error) {
	var results []models.JobResult
	err := lockedRows(tx).Where("tenant_id = ? AND job_run_id = ? AND id IN ?", key.TenantID, key.RunID, ids).
		Order("id ASC").Find(&results).Error
	if err != nil || len(ids) != len(results) {
		return nil, false, err
	}
	for i := range results {
		if results[i].ID != ids[i] {
			return nil, false, nil
		}
	}
	return results, true, nil
}

func claimScheduledOutput(ctx context.Context, db *gorm.DB, key DeliveryRunKey, outputKey string, sweep DueSweep, instantOnly bool) (*scheduledClaim, error) {
	var claim *scheduledClaim
	err := scheduledDB(ctx, db).Transaction(func(tx *gorm.DB) error {
		job, run, parentErr := lockScheduledParents(tx, key)
		if parentErr != nil && !errors.Is(parentErr, gorm.ErrRecordNotFound) {
			return ErrOutputScheduleUnavailable
		}
		manifest, rows, err := readScheduledInventory(lockedRows(tx), key)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return ErrOutputScheduleUnavailable
		}
		if manifest.ScheduleVersion != scheduledDeliveryVersion || manifest.Reason != "" || (instantOnly && manifest.ScheduleMode != "instant") {
			return nil
		}
		receipt, found := findScheduledReceipt(rows, outputKey)
		eligible, catchup := dueReceipt(receipt, sweep)
		if !found || !eligible {
			return nil
		}
		ids, valid := verifyScheduledInventory(manifest, rows)
		if !valid || parentErr != nil || !deliverableRunStatus(run.Status) || run.FinishedAt == nil {
			return changeUnclaimedReceipt(tx, receipt, DeliveryStateHeld, reasonBindingUnavailable, sweep.Now)
		}
		finishWall, err := readRunFinishWall(tx, key)
		if err != nil {
			return err
		}
		if finishWall != manifest.RunFinishedWall {
			return changeUnclaimedReceipt(tx, receipt, DeliveryStateHeld, reasonBindingUnavailable, sweep.Now)
		}
		if !job.IsActive || job.OutputSchedule == "none" {
			return changeUnclaimedReceipt(tx, receipt, DeliveryStateCancelled, reasonOutputDisabled, sweep.Now)
		}
		outputs, err := scheduledOutputs(job)
		if err != nil {
			return changeUnclaimedReceipt(tx, receipt, DeliveryStateHeld, reasonInvalidOutputs, sweep.Now)
		}
		index, found := slices.BinarySearchFunc(outputs, outputKey, func(output scheduledOutput, key string) int {
			return strings.Compare(output.key, key)
		})
		if !found || outputs[index].entry.Type != receipt.ChannelType {
			return changeUnclaimedReceipt(tx, receipt, DeliveryStateHeld, reasonBindingUnavailable, sweep.Now)
		}
		results, complete, err := readCapturedResults(tx, key, ids)
		if err != nil {
			return ErrOutputScheduleUnavailable
		}
		if !complete {
			return changeUnclaimedReceipt(tx, receipt, DeliveryStateHeld, ReasonResultsRemoved, sweep.Now)
		}
		if isKnownUnsent(receipt) {
			known, err := verifyKnownUnsentAttempt(tx, receipt)
			if err != nil {
				return ErrOutputScheduleUnavailable
			}
			if !known {
				return changeUnclaimedReceipt(tx, receipt, DeliveryStateHeld, reasonBindingUnavailable, sweep.Now)
			}
		}
		logID, err := persistScheduledClaim(tx, receipt, sweep.Now, catchup)
		if err != nil {
			return err
		}
		claim = &scheduledClaim{key: key, job: job, run: run, results: results, output: outputs[index], receipt: receipt, logID: logID}
		return nil
	})
	if err != nil {
		// The result of an ambiguous COMMIT cannot initiate transport.
		return nil, ErrOutputScheduleUnavailable
	}
	return claim, nil
}

func (d *Dispatcher) attemptScheduledOutput(ctx context.Context, db *gorm.DB, key DeliveryRunKey, outputKey string, sweep DueSweep, instantOnly bool) error {
	claim, err := claimScheduledOutput(ctx, db, key, outputKey, sweep, instantOnly)
	if err != nil || claim == nil {
		return err
	}
	cfg := claim.output.entry.OutputConfig
	baseURL := ""
	if cfg.Template == "custom" && cfg.CustomTemplate != "" {
		baseURL = deliveryBaseURL(scheduledDB(ctx, db), key.TenantID)
	}
	subject, body := d.renderDelivery(claim.job, claim.run, claim.results, cfg.Type, cfg, baseURL)
	notifier, err := d.createNotifier(cfg)
	if err != nil {
		err = failedDelivery("configuration")
	} else {
		err = notifier.Send(ctx, subject, body)
	}
	status, reason := scheduledOutcome(cfg.Type, err)
	if err := finishScheduledAttempt(ctx, db, *claim, status, reason); err != nil {
		return err
	}
	if status != deliverySent {
		return errScheduledAttemptIncomplete
	}
	markCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return reconcileScheduledRun(markCtx, db, key, instantOnly)
}

// SendDueRun is the optional fast path for one just-finalized instant run.
// A sweep or another fast path may win the same claim.
func (d *Dispatcher) SendDueRun(ctx context.Context, db *gorm.DB, key DeliveryRunKey, now time.Time) error {
	if now.IsZero() || key.TenantID == "" || key.JobID == "" || key.RunID == "" {
		return ErrOutputScheduleUnavailable
	}
	var keys []string
	if err := runScope(scheduledDB(ctx, db).Model(&models.NotificationDeliveryReceipt{}), key).
		Where("due_at <= ? AND status = ?", now.UnixMilli(), deliveryPending).
		Order("output_key ASC").Pluck("output_key", &keys).Error; err != nil {
		return ErrOutputScheduleUnavailable
	}
	var result error
	for _, outputKey := range keys {
		if ctx.Err() != nil {
			return ErrOutputScheduleUnavailable
		}
		if err := d.attemptScheduledOutput(ctx, db, key, outputKey, DueSweep{Now: now.UTC()}, true); err != nil {
			result = err
		}
	}
	if err := reconcileScheduledRun(ctx, db, key, true); err != nil {
		return err
	}
	return result
}

func (d *Dispatcher) SweepDue(ctx context.Context, db *gorm.DB, sweep DueSweep) error {
	if sweep.Limit <= 0 || sweep.Now.IsZero() || sweep.StartedAt.IsZero() || sweep.Now.Before(sweep.StartedAt) {
		return ErrOutputScheduleUnavailable
	}
	limit := min(sweep.Limit, maxDueSweep)
	sweep.Now, sweep.StartedAt = sweep.Now.UTC(), sweep.StartedAt.UTC()
	var due []models.NotificationDeliveryReceipt
	query := scheduledDB(ctx, db).Model(&models.NotificationDeliveryReceipt{}).
		Select("tenant_id", "job_id", "job_run_id", "output_key").
		Where("due_at <= ? AND sent_at IS NULL", sweep.Now.UnixMilli()).
		Where("EXISTS (SELECT 1 FROM notification_delivery_manifests m WHERE m.job_run_id = notification_delivery_receipts.job_run_id AND m.job_id = notification_delivery_receipts.job_id AND m.tenant_id = notification_delivery_receipts.tenant_id AND m.schedule_version = ?)", scheduledDeliveryVersion).
		Where("catchup_used = ? AND ((status = ? AND attempt_count = 0 AND claimed_at IS NULL AND attempt_ended_at IS NULL) OR (status = ? AND reason = ? AND attempt_count = 1 AND claimed_at IS NOT NULL AND attempt_ended_at < ?))",
			false, deliveryPending, deliveryFailedStatus, reasonKnownUnsent, sweep.StartedAt.UnixMilli())
	if err := query.Order("due_at ASC, tenant_id ASC, job_id ASC, job_run_id ASC, output_key ASC").Limit(limit).Find(&due).Error; err != nil {
		return ErrOutputScheduleUnavailable
	}
	var result error
	for _, row := range due {
		if ctx.Err() != nil {
			return ErrOutputScheduleUnavailable
		}
		key := DeliveryRunKey{TenantID: row.TenantID, JobID: row.JobID, RunID: row.JobRunID}
		if err := d.attemptScheduledOutput(ctx, db, key, row.OutputKey, sweep, false); err != nil {
			result = err
		}
	}
	// Leave a bounded portion of every tick for marker-only reconciliation,
	// including after a crash or marker write failure.
	if err := sweepScheduledMarkers(ctx, db, limit); err != nil {
		return err
	}
	return result
}

func sweepScheduledMarkers(ctx context.Context, db *gorm.DB, limit int) error {
	var candidates []models.NotificationDeliveryManifest
	err := scheduledDB(ctx, db).Select("tenant_id", "job_id", "job_run_id").
		Where("schedule_version = ? AND marked_at IS NULL AND marker_blocked = ? AND due_at IS NOT NULL", scheduledDeliveryVersion, false).
		Where("EXISTS (SELECT 1 FROM notification_delivery_receipts r WHERE r.job_run_id = notification_delivery_manifests.job_run_id AND r.job_id = notification_delivery_manifests.job_id AND r.tenant_id = notification_delivery_manifests.tenant_id)").
		Where("NOT EXISTS (SELECT 1 FROM notification_delivery_receipts r WHERE r.job_run_id = notification_delivery_manifests.job_run_id AND r.job_id = notification_delivery_manifests.job_id AND r.tenant_id = notification_delivery_manifests.tenant_id AND (r.status <> ? OR r.sent_at IS NULL))", deliverySent).
		Order("job_run_id ASC").Limit(limit).Find(&candidates).Error
	if err != nil {
		return ErrOutputScheduleUnavailable
	}
	var result error
	for _, row := range candidates {
		if ctx.Err() != nil {
			return ErrOutputScheduleUnavailable
		}
		key := DeliveryRunKey{TenantID: row.TenantID, JobID: row.JobID, RunID: row.JobRunID}
		if err := reconcileScheduledRun(ctx, db, key, false); err != nil {
			result = err
		}
	}
	return result
}

func reconcileScheduledRun(ctx context.Context, db *gorm.DB, key DeliveryRunKey, instantOnly bool) error {
	err := scheduledDB(ctx, db).Transaction(func(tx *gorm.DB) error {
		_, run, err := lockScheduledParents(tx, key)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOutputScheduleUnavailable
		}
		parentMissing := errors.Is(err, gorm.ErrRecordNotFound)
		manifest, rows, err := readScheduledInventory(lockedRows(tx), key)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return ErrOutputScheduleUnavailable
		}
		if manifest.ScheduleVersion != scheduledDeliveryVersion || manifest.MarkedAt != nil || manifest.MarkerBlocked || manifest.Reason != "" ||
			(instantOnly && manifest.ScheduleMode != "instant") || len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			if !isAccepted(row) {
				return nil
			}
		}
		ids, valid := verifyScheduledInventory(manifest, rows)
		if !valid || parentMissing || !deliverableRunStatus(run.Status) || run.FinishedAt == nil {
			return blockScheduledMarker(tx, key, manifest)
		}
		finishWall, err := readRunFinishWall(tx, key)
		if err != nil {
			return err
		}
		if finishWall != manifest.RunFinishedWall {
			return blockScheduledMarker(tx, key, manifest)
		}
		results, complete, err := readCapturedResults(tx, key, ids)
		if err != nil {
			return ErrOutputScheduleUnavailable
		}
		if !complete {
			return blockScheduledMarker(tx, key, manifest)
		}
		unmarked := make([]string, 0, len(results))
		for _, result := range results {
			if result.NotifiedAt == nil {
				unmarked = append(unmarked, result.ID)
			}
		}
		now := time.Now().UTC().Round(time.Millisecond)
		if len(unmarked) > 0 {
			marked := tx.Model(&models.JobResult{}).
				Where("tenant_id = ? AND job_run_id = ? AND id IN ? AND notified_at IS NULL", key.TenantID, key.RunID, unmarked).
				Update("notified_at", now)
			if marked.Error != nil || marked.RowsAffected != int64(len(unmarked)) {
				return ErrOutputScheduleUnavailable
			}
		}
		marked := runScope(tx.Model(&models.NotificationDeliveryManifest{}), key).
			Where("id = ? AND manifest_hash = ? AND marked_at IS NULL", manifest.ID, manifest.ManifestHash).
			Update("marked_at", now.UnixMilli())
		if marked.Error != nil || marked.RowsAffected != 1 {
			return ErrOutputScheduleUnavailable
		}
		return nil
	})
	if err != nil {
		return ErrOutputScheduleUnavailable
	}
	return nil
}

func blockScheduledMarker(tx *gorm.DB, key DeliveryRunKey, manifest models.NotificationDeliveryManifest) error {
	// Missing or irreconcilable capture cannot be rebuilt. Exclude it from
	// future bounded sweeps without erasing the accepted transport receipts.
	changed := runScope(tx.Model(&models.NotificationDeliveryManifest{}), key).
		Where("id = ? AND manifest_hash = ? AND marked_at IS NULL AND marker_blocked = ?", manifest.ID, manifest.ManifestHash, false).
		Update("marker_blocked", true)
	if changed.Error != nil || changed.RowsAffected != 1 {
		return ErrOutputScheduleUnavailable
	}
	return nil
}

// CancelPendingForJobEdit receives the complete internal rows under the job
// lock. Timing-only and revision-only changes leave the original due instant.
func CancelPendingForJobEdit(tx *gorm.DB, before, after models.Job, at time.Time) error {
	if before.ID == "" || before.TenantID == "" || before.ID != after.ID || before.TenantID != after.TenantID {
		return ErrOutputScheduleUnavailable
	}
	disabled := !after.IsActive || after.OutputSchedule == "none"
	if !disabled && before.Outputs == after.Outputs {
		return nil
	}
	tx = tx.Session(&gorm.Session{Logger: logger.Discard})
	runIDs, err := cancellableScheduledRuns(tx, before.TenantID, before.ID)
	if err != nil || len(runIDs) == 0 {
		return err
	}
	reasons := make(map[string]DeliveryReason)
	if !disabled {
		oldOutputs, oldErr := scheduledOutputs(before)
		newOutputs, newErr := scheduledOutputs(after)
		if oldErr != nil || newErr != nil {
			return ErrOutputScheduleUnavailable
		}
		byID := make(map[string]scheduledOutput, len(newOutputs))
		for _, output := range newOutputs {
			byID[output.entry.ID] = output
		}
		for _, old := range oldOutputs {
			newOutput, present := byID[old.entry.ID]
			switch {
			case !present:
				reasons[old.key] = reasonOutputRemoved
			case old.destination != newOutput.destination:
				reasons[old.key] = reasonRecipientChanged
			case old.template != newOutput.template:
				reasons[old.key] = reasonTemplateChanged
			}
		}
		if len(reasons) == 0 {
			return nil
		}
	}
	return cancelScheduledRuns(tx, before.TenantID, before.ID, runIDs, at, func(row models.NotificationDeliveryReceipt) DeliveryReason {
		if disabled {
			return reasonOutputDisabled
		}
		return reasons[row.OutputKey]
	})
}

func cancellableScheduledRuns(tx *gorm.DB, tenantID, jobID string) ([]string, error) {
	var ids []string
	err := tx.Model(&models.NotificationDeliveryReceipt{}).
		Where("tenant_id = ? AND job_id = ? AND due_at IS NOT NULL AND sent_at IS NULL", tenantID, jobID).
		Where("status = ? OR (status = ? AND reason = ?)", deliveryPending, deliveryFailedStatus, reasonKnownUnsent).
		Distinct("job_run_id").Order("job_run_id ASC").Pluck("job_run_id", &ids).Error
	if err != nil {
		return nil, ErrOutputScheduleUnavailable
	}
	return ids, nil
}

func CancelPendingForRunRemoval(tx *gorm.DB, tenantID, jobID string, runIDs []string, reason DeliveryReason, at time.Time) error {
	if len(runIDs) == 0 {
		return nil
	}
	if tenantID == "" || jobID == "" || (reason != ReasonJobDeleted && reason != ReasonResultsRemoved) {
		return ErrOutputScheduleUnavailable
	}
	return cancelScheduledRuns(tx.Session(&gorm.Session{Logger: logger.Discard}), tenantID, jobID, runIDs, at,
		func(models.NotificationDeliveryReceipt) DeliveryReason { return reason })
}

func cancelScheduledRuns(tx *gorm.DB, tenantID, jobID string, runIDs []string, at time.Time, reasonFor func(models.NotificationDeliveryReceipt) DeliveryReason) error {
	// Lock all affected parents in stable order before any manifest or receipt.
	var scopedRunIDs []string
	if err := lockedRows(tx).Model(&models.JobRun{}).
		Where("tenant_id = ? AND job_id = ? AND id IN ?", tenantID, jobID, runIDs).
		Order("id ASC").Pluck("id", &scopedRunIDs).Error; err != nil {
		return ErrOutputScheduleUnavailable
	}
	for _, runID := range scopedRunIDs {
		key := DeliveryRunKey{TenantID: tenantID, JobID: jobID, RunID: runID}
		manifest, rows, err := readScheduledInventory(lockedRows(tx), key)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		if err != nil {
			return ErrOutputScheduleUnavailable
		}
		if manifest.ScheduleVersion != scheduledDeliveryVersion || manifest.Reason != "" {
			continue
		}
		if _, valid := verifyScheduledInventory(manifest, rows); !valid {
			return ErrOutputScheduleUnavailable
		}
		for _, row := range rows {
			if reason := reasonFor(row); reason != "" {
				if err := changeUnclaimedReceipt(tx, row, DeliveryStateCancelled, reason, at.UTC().Round(time.Millisecond)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func ListDeliveryStates(ctx context.Context, db *gorm.DB, tenantID, jobID string, runIDs []string) (map[string]RunDeliveryState, error) {
	states := make(map[string]RunDeliveryState, len(runIDs))
	if len(runIDs) == 0 {
		return states, nil
	}
	if tenantID == "" || jobID == "" {
		return nil, ErrOutputScheduleUnavailable
	}
	err := scheduledDB(ctx, db).Transaction(func(tx *gorm.DB) error {
		var manifests []models.NotificationDeliveryManifest
		if err := tx.Where("tenant_id = ? AND job_id = ? AND job_run_id IN ? AND schedule_version = ?",
			tenantID, jobID, runIDs, scheduledDeliveryVersion).Find(&manifests).Error; err != nil {
			return err
		}
		if len(manifests) == 0 {
			return nil
		}
		enrolledIDs := make([]string, 0, len(manifests))
		for _, manifest := range manifests {
			enrolledIDs = append(enrolledIDs, manifest.JobRunID)
		}
		var rows []models.NotificationDeliveryReceipt
		if err := tx.Where("tenant_id = ? AND job_id = ? AND job_run_id IN ?", tenantID, jobID, enrolledIDs).
			Order("job_run_id ASC, output_key ASC").Find(&rows).Error; err != nil {
			return err
		}
		byRun := make(map[string][]models.NotificationDeliveryReceipt, len(manifests))
		for _, row := range rows {
			byRun[row.JobRunID] = append(byRun[row.JobRunID], row)
		}
		now := time.Now().UTC()
		for _, manifest := range manifests {
			states[manifest.JobRunID] = projectScheduledRun(manifest, byRun[manifest.JobRunID], now)
		}
		return nil
	})
	if err != nil {
		return nil, ErrOutputScheduleUnavailable
	}
	return states, nil
}

func projectScheduledRun(manifest models.NotificationDeliveryManifest, rows []models.NotificationDeliveryReceipt, now time.Time) RunDeliveryState {
	if _, valid := verifyScheduledInventory(manifest, rows); !valid {
		return RunDeliveryState{State: DeliveryStateHeld, Reason: reasonBindingUnavailable}
	}
	if manifest.Reason != "" {
		return RunDeliveryState{State: DeliveryStateHeld, Reason: DeliveryReason(manifest.Reason)}
	}
	state := RunDeliveryState{State: DeliveryStateSent}
	for _, row := range rows {
		view := projectScheduledReceipt(row, now)
		if deliveryPriority(view.State) > deliveryPriority(state.State) {
			state = view
		} else if view.State == DeliveryStatePending && state.State == DeliveryStatePending && view.DueAt.Before(*state.DueAt) {
			state.DueAt = view.DueAt
		}
	}
	return state
}

func projectScheduledReceipt(row models.NotificationDeliveryReceipt, now time.Time) RunDeliveryState {
	held := RunDeliveryState{State: DeliveryStateHeld, Reason: reasonBindingUnavailable}
	switch {
	case isAccepted(row):
		return RunDeliveryState{State: DeliveryStateSent}
	case isQueued(row) && !row.CatchupUsed && row.SentAt == nil:
		return RunDeliveryState{State: DeliveryStatePending, DueAt: utcTimePointer(row.DueAt)}
	case isKnownUnsent(row) && row.SentAt == nil:
		if !row.CatchupUsed && row.AttemptCount == 1 {
			return RunDeliveryState{State: DeliveryStatePending, DueAt: utcTimePointer(row.DueAt), Reason: reasonKnownUnsent}
		}
		held.Reason = reasonCatchupExhausted
	case row.Status == deliverySending && row.ActiveAttemptID != "" && row.ClaimedAt != nil && now.Sub(*row.ClaimedAt) < sendingVisibleFor:
		return RunDeliveryState{State: DeliveryStateSending}
	case row.Status == deliverySending || row.Status == deliveryUnknown:
		return RunDeliveryState{State: DeliveryStateUnknown, Reason: reasonAcceptanceUnknown}
	case row.Status == string(DeliveryStateCancelled):
		switch reason := DeliveryReason(row.Reason); reason {
		case reasonOutputDisabled, reasonOutputRemoved, reasonRecipientChanged, reasonTemplateChanged, ReasonJobDeleted, ReasonResultsRemoved:
			return RunDeliveryState{State: DeliveryStateCancelled, Reason: reason}
		}
	case row.Status == string(DeliveryStateHeld):
		switch reason := DeliveryReason(row.Reason); reason {
		case reasonInvalidOutputs, reasonTransportHeld, reasonBindingUnavailable, ReasonResultsRemoved:
			held.Reason = reason
		}
	}
	return held
}

func deliveryPriority(state DeliveryState) int {
	switch state {
	case DeliveryStateUnknown:
		return 5
	case DeliveryStateSending:
		return 4
	case DeliveryStateHeld:
		return 3
	case DeliveryStatePending:
		return 2
	case DeliveryStateCancelled:
		return 1
	default:
		return 0
	}
}
