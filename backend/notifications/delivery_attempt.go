package notifications

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type scheduledClaim struct {
	key     DeliveryRunKey
	job     models.Job
	run     models.JobRun
	results []models.JobResult
	output  scheduledOutput
	receipt models.NotificationDeliveryReceipt
	logID   string
}

func persistScheduledClaim(tx *gorm.DB, receipt models.NotificationDeliveryReceipt, now time.Time, useCatchup bool) (string, error) {
	logID := pkg.NewUUID()
	entry := models.NotificationLog{
		ID: logID, TenantID: receipt.TenantID, JobID: receipt.JobID, JobRunID: receipt.JobRunID,
		ChannelType: receipt.ChannelType, Status: deliverySending, SentAt: now, CreatedAt: now,
		DeliveryOutputKey: receipt.OutputKey, DeliveryAttempt: receipt.AttemptCount + 1,
	}
	if err := tx.Create(&entry).Error; err != nil {
		return "", ErrOutputScheduleUnavailable
	}
	changed := receiptCondition(tx, receipt).Updates(map[string]any{
		"status": deliverySending, "attempt_count": receipt.AttemptCount + 1,
		"active_attempt_id": logID, "safe_error": "", "reason": "", "updated_at": now,
		"catchup_used": receipt.CatchupUsed || useCatchup, "claimed_at": now.UnixMilli(), "attempt_ended_at": nil,
	})
	if changed.Error != nil || changed.RowsAffected != 1 {
		return "", ErrOutputScheduleUnavailable
	}
	var verified int64
	key := DeliveryRunKey{TenantID: receipt.TenantID, JobID: receipt.JobID, RunID: receipt.JobRunID}
	if err := runScope(tx.Model(&models.NotificationDeliveryReceipt{}), key).
		Where("id = ? AND output_key = ? AND manifest_hash = ? AND status = ? AND active_attempt_id = ? AND attempt_count = ? AND catchup_used = ? AND claimed_at = ?",
			receipt.ID, receipt.OutputKey, receipt.ManifestHash, deliverySending, logID, receipt.AttemptCount+1, receipt.CatchupUsed || useCatchup, now.UnixMilli()).
		Count(&verified).Error; err != nil || verified != 1 {
		return "", ErrOutputScheduleUnavailable
	}
	if err := runScope(tx.Model(&models.NotificationLog{}), key).
		Where("id = ? AND delivery_output_key = ? AND delivery_attempt = ? AND status = ?", logID, receipt.OutputKey, receipt.AttemptCount+1, deliverySending).
		Count(&verified).Error; err != nil || verified != 1 {
		return "", ErrOutputScheduleUnavailable
	}
	return logID, nil
}

func receiptCondition(tx *gorm.DB, row models.NotificationDeliveryReceipt) *gorm.DB {
	key := DeliveryRunKey{TenantID: row.TenantID, JobID: row.JobID, RunID: row.JobRunID}
	return runScope(tx.Model(&models.NotificationDeliveryReceipt{}), key).
		Where("id = ? AND manifest_hash = ? AND output_key = ? AND status = ? AND attempt_count = ? AND catchup_used = ?",
			row.ID, row.ManifestHash, row.OutputKey, row.Status, row.AttemptCount, row.CatchupUsed)
}

// A retryable row must carry the typed evidence written by the same transaction
// that finished the existing attempt log. Legacy failed rows cannot qualify.
func verifyKnownUnsentAttempt(tx *gorm.DB, row models.NotificationDeliveryReceipt) (bool, error) {
	var count int64
	key := DeliveryRunKey{TenantID: row.TenantID, JobID: row.JobID, RunID: row.JobRunID}
	err := runScope(tx.Model(&models.NotificationLog{}), key).
		Where("id = ? AND delivery_output_key = ? AND delivery_attempt = ? AND status = ? AND error_message = ?",
			row.ActiveAttemptID, row.OutputKey, row.AttemptCount, deliveryFailedStatus, reasonKnownUnsent).
		Count(&count).Error
	return count == 1, err
}

// Only explicit SMTP rejection or a typed pre-DATA stage can demonstrate
// nonacceptance. A reply after DATA with an unexpected class is ambiguous.
func scheduledOutcome(channel string, err error) (string, DeliveryReason) {
	if err == nil {
		return deliverySent, ""
	}
	typed, ok := err.(*deliveryError)
	if !ok || typed.status != deliveryFailedStatus || channel != "email" {
		return deliveryUnknown, reasonAcceptanceUnknown
	}
	stage := typed.stage
	code := 0
	if i := strings.LastIndexByte(stage, '_'); i >= 0 {
		if number, parseErr := strconv.Atoi(stage[i+1:]); parseErr == nil && number >= 100 && number <= 599 {
			stage, code = stage[:i], number
		}
	}
	switch stage {
	case "configuration", "auth_unavailable", "auth", "starttls":
		return string(DeliveryStateHeld), reasonTransportHeld
	case "connect", "deadline", "greeting", "hello", "mail_from", "recipient", "data_command":
		return deliveryFailedStatus, reasonKnownUnsent
	case "data_reply":
		if code >= 400 && code <= 599 {
			return deliveryFailedStatus, reasonKnownUnsent
		}
	}
	return deliveryUnknown, reasonAcceptanceUnknown
}

func finishScheduledAttempt(ctx context.Context, db *gorm.DB, claim scheduledClaim, status string, reason DeliveryReason) error {
	// A stopped sweep still gets a short chance to record the outcome of its
	// winning claim. Failure leaves durable sending and never creates a retry.
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := scheduledDB(finishCtx, db).Transaction(func(tx *gorm.DB) error {
		_, run, err := lockScheduledParents(tx, claim.key)
		if err != nil || !deliverableRunStatus(run.Status) {
			return ErrOutputScheduleUnavailable
		}
		manifest, rows, err := readScheduledInventory(lockedRows(tx), claim.key)
		if err != nil || manifest.ManifestHash != claim.receipt.ManifestHash {
			return ErrOutputScheduleUnavailable
		}
		if _, valid := verifyScheduledInventory(manifest, rows); !valid {
			return ErrOutputScheduleUnavailable
		}
		row, found := findScheduledReceipt(rows, claim.receipt.OutputKey)
		if !found || row.ID != claim.receipt.ID || row.Status != deliverySending ||
			row.ActiveAttemptID != claim.logID || row.AttemptCount != claim.receipt.AttemptCount+1 {
			return ErrOutputScheduleUnavailable
		}
		now := time.Now().UTC().Round(time.Millisecond)
		updates := map[string]any{"status": status, "reason": reason, "safe_error": reason, "updated_at": now, "attempt_ended_at": now.UnixMilli()}
		if status == deliverySent {
			updates["sent_at"] = now
		}
		changed := receiptCondition(tx, row).Where("active_attempt_id = ?", claim.logID).Updates(updates)
		if changed.Error != nil || changed.RowsAffected != 1 {
			return ErrOutputScheduleUnavailable
		}
		logged := runScope(tx.Model(&models.NotificationLog{}), claim.key).
			Where("id = ? AND delivery_output_key = ? AND delivery_attempt = ? AND status = ?",
				claim.logID, row.OutputKey, row.AttemptCount, deliverySending).
			Updates(map[string]any{"status": status, "error_message": reason})
		if logged.Error != nil || logged.RowsAffected != 1 {
			return ErrOutputScheduleUnavailable
		}
		return nil
	})
	if err != nil {
		return ErrOutputScheduleUnavailable
	}
	return nil
}

type deliveryClaim struct {
	claimed bool
	logID   string
}

func claimDeliveryOutput(set *deliverySet, output resolvedOutput, subject, body string) (deliveryClaim, error) {
	var claim deliveryClaim
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		var receipt models.NotificationDeliveryReceipt
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(
			"tenant_id = ? AND job_id = ? AND job_run_id = ? AND output_key = ?",
			set.job.TenantID, set.job.ID, set.run.ID, output.Key,
		).First(&receipt).Error; err != nil {
			return errors.New("notification output receipt could not be read")
		}
		if receipt.ManifestHash != set.manifest.ManifestHash {
			return errors.New("notification output receipt does not match the frozen manifest")
		}
		switch receipt.Status {
		case deliverySent:
			return nil
		case deliverySending, deliveryUnknown:
			return nil // Ambiguous outcomes never initiate an automatic retry.
		case deliveryPending, deliveryFailedStatus:
		default:
			return errors.New("notification output receipt has an unsupported state")
		}
		started := time.Now().UTC()
		logID := pkg.NewUUID()
		entry := models.NotificationLog{
			ID: logID, TenantID: set.job.TenantID, JobID: set.job.ID, JobRunID: set.run.ID,
			ChannelType: output.Identity.Type, Recipient: notificationRecipient(output.Config),
			Subject: subject, Body: body, Status: deliverySending, SentAt: started, CreatedAt: started,
			DeliveryOutputKey: output.Key, DeliveryAttempt: receipt.AttemptCount + 1,
		}
		if err := tx.Create(&entry).Error; err != nil {
			return errors.New("notification attempt log could not be created")
		}
		updated := tx.Model(&models.NotificationDeliveryReceipt{}).Where("id = ? AND status IN ?", receipt.ID, []string{deliveryPending, deliveryFailedStatus}).Updates(map[string]interface{}{
			"status": deliverySending, "attempt_count": receipt.AttemptCount + 1,
			"active_attempt_id": logID, "safe_error": "", "updated_at": started,
		})
		if updated.Error != nil {
			return errors.New("notification output claim could not be persisted")
		}
		if updated.RowsAffected != 1 {
			return errors.New("notification output was claimed concurrently")
		}
		claim = deliveryClaim{claimed: true, logID: logID}
		return nil
	})
	if err != nil {
		return deliveryClaim{}, err
	}
	return claim, nil
}

func notificationRecipient(output OutputConfig) string {
	if output.Type == "email" {
		return output.To
	}
	return output.ChatID
}

func finishDeliveryAttempt(set *deliverySet, output resolvedOutput, logID, status, safeError string) error {
	if status != deliverySent && status != deliveryFailedStatus && status != deliveryUnknown {
		status, safeError = deliveryUnknown, "delivery outcome unknown"
	}
	now := time.Now().UTC()
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		var receipt models.NotificationDeliveryReceipt
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(
			"tenant_id = ? AND job_id = ? AND job_run_id = ? AND output_key = ?",
			set.job.TenantID, set.job.ID, set.run.ID, output.Key,
		).First(&receipt).Error; err != nil {
			return errors.New("notification output receipt could not be read after delivery")
		}
		if receipt.Status != deliverySending || receipt.ActiveAttemptID != logID {
			return errors.New("notification output outcome no longer matches its active attempt")
		}
		updates := map[string]interface{}{"status": status, "safe_error": safeError, "updated_at": now}
		if status == deliverySent {
			updates["sent_at"] = now
		}
		changed := tx.Model(&models.NotificationDeliveryReceipt{}).Where("id = ? AND status = ? AND active_attempt_id = ?", receipt.ID, deliverySending, logID).Updates(updates)
		if changed.Error != nil {
			return errors.New("notification output outcome could not be persisted")
		}
		if changed.RowsAffected != 1 {
			return errors.New("notification output outcome lost its active claim")
		}
		logUpdates := map[string]interface{}{"status": status, "error_message": safeError}
		logged := tx.Model(&models.NotificationLog{}).Where("id = ? AND delivery_output_key = ?", logID, output.Key).Updates(logUpdates)
		if logged.Error != nil {
			return errors.New("notification attempt outcome could not be logged")
		}
		if logged.RowsAffected != 1 {
			return errors.New("notification attempt outcome log is missing")
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

func requireAllOutputsSent(set *deliverySet) error {
	keys := make([]string, 0, len(set.outputs))
	for _, output := range set.outputs {
		keys = append(keys, output.Key)
	}
	var receipts []models.NotificationDeliveryReceipt
	if err := db.DB.Where("tenant_id = ? AND job_id = ? AND job_run_id = ? AND manifest_hash = ? AND output_key IN ?",
		set.job.TenantID, set.job.ID, set.run.ID, set.manifest.ManifestHash, keys).Find(&receipts).Error; err != nil {
		return errors.New("notification delivery receipts could not be verified")
	}
	if len(receipts) != len(keys) {
		return errors.New("notification delivery is incomplete: required receipts are missing")
	}
	for _, receipt := range receipts {
		if receipt.Status != deliverySent {
			return errors.New("notification delivery is incomplete: one or more outputs are not confirmed sent")
		}
	}
	return nil
}
