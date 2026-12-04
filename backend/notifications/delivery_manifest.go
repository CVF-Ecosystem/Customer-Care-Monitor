package notifications

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type deliverySet struct {
	job      models.Job
	run      models.JobRun
	manifest models.NotificationDeliveryManifest
	results  []models.JobResult
	outputs  []resolvedOutput
}

type manifestDigestInput struct {
	TenantID          string   `json:"tenant_id"`
	JobID             string   `json:"job_id"`
	JobRunID          string   `json:"job_run_id"`
	ConfigurationHash string   `json:"configuration_hash"`
	ResultIDs         []string `json:"result_ids"`
	OutputKeys        []string `json:"output_keys"`
}

func parseOutputConfigs(raw string) ([]OutputConfig, error) {
	var outputs []OutputConfig
	if err := json.Unmarshal([]byte(raw), &outputs); err == nil {
		return outputs, nil
	}
	var wrapped string
	if err := json.Unmarshal([]byte(raw), &wrapped); err != nil {
		return nil, errors.New("invalid notification output configuration")
	}
	if err := json.Unmarshal([]byte(wrapped), &outputs); err != nil {
		return nil, errors.New("invalid notification output configuration")
	}
	return outputs, nil
}

func freezeDeliverySet(ctx context.Context, requestedJob models.Job, requestedRun models.JobRun) (*deliverySet, error) {
	var result *deliverySet
	err := db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var job models.Job
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ?", requestedJob.ID, requestedJob.TenantID).First(&job).Error; err != nil {
			return errors.New("notification job binding could not be verified")
		}
		var run models.JobRun
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND job_id = ?", requestedRun.ID, job.TenantID, job.ID).First(&run).Error; err != nil {
			return errors.New("notification run binding could not be verified")
		}
		configs, err := parseOutputConfigs(job.Outputs)
		if err != nil {
			return err
		}
		outputs, configHash, err := resolveOutputs(configs)
		if err != nil {
			return errors.New("notification output identity could not be derived")
		}
		var existing models.NotificationDeliveryManifest
		err = tx.Where("job_run_id = ? AND tenant_id = ? AND job_id = ?", run.ID, job.TenantID, job.ID).First(&existing).Error
		hasManifest := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("notification manifest could not be read")
		}
		if hasManifest && existing.ScheduleVersion != 0 {
			return errors.New("scheduled notification requires a due claim")
		}
		if !hasManifest && len(outputs) == 0 {
			result = nil // An empty output list is not a delivery and has no completion marker.
			return nil
		}
		outputKeys := make([]string, 0, len(outputs))
		outputTypes := make(map[string]string, len(outputs))
		for _, output := range outputs {
			outputKeys = append(outputKeys, output.Key)
			outputTypes[output.Key] = output.Identity.Type
		}
		sort.Strings(outputKeys)
		if hasManifest {
			if existing.ConfigurationHash != configHash {
				return errors.New("notification output configuration conflicts with the frozen run manifest")
			}
			var frozenKeys []string
			if err := json.Unmarshal([]byte(existing.RequiredOutputKeys), &frozenKeys); err != nil {
				return errors.New("notification manifest is invalid")
			}
			sort.Strings(frozenKeys)
			if !equalStrings(frozenKeys, outputKeys) || existing.JobRunID != run.ID || existing.TenantID != job.TenantID || existing.JobID != job.ID {
				return errors.New("notification output configuration conflicts with the frozen run manifest")
			}
		}
		var results []models.JobResult
		if hasManifest {
			var resultIDs []string
			if err := json.Unmarshal([]byte(existing.CapturedResultIDs), &resultIDs); err != nil || len(resultIDs) == 0 {
				return errors.New("notification manifest result set is invalid")
			}
			if err := tx.Where("tenant_id = ? AND job_run_id = ? AND id IN ?", job.TenantID, run.ID, resultIDs).Order("id ASC").Find(&results).Error; err != nil {
				return errors.New("captured notification results could not be read")
			}
			if len(results) != len(resultIDs) {
				return errors.New("captured notification result set no longer matches the run manifest")
			}
			actualIDs := make([]string, 0, len(results))
			for _, r := range results {
				actualIDs = append(actualIDs, r.ID)
			}
			sort.Strings(actualIDs)
			if !equalStrings(actualIDs, resultIDs) {
				return errors.New("captured notification result set no longer matches the run manifest")
			}
			if manifestHash(job.TenantID, job.ID, run.ID, configHash, resultIDs, outputKeys) != existing.ManifestHash {
				return errors.New("notification manifest integrity check failed")
			}
		} else {
			if err := tx.Where("tenant_id = ? AND job_run_id = ? AND notified_at IS NULL", job.TenantID, run.ID).Order("id ASC").Find(&results).Error; err != nil {
				return errors.New("unnotified run results could not be read")
			}
			if len(results) == 0 {
				result = nil
				return nil
			}
			resultIDs := make([]string, 0, len(results))
			for _, r := range results {
				resultIDs = append(resultIDs, r.ID)
			}
			sort.Strings(resultIDs)
			keysJSON, _ := json.Marshal(outputKeys)
			idsJSON, _ := json.Marshal(resultIDs)
			manifest := models.NotificationDeliveryManifest{
				ID: pkg.NewUUID(), TenantID: job.TenantID, JobID: job.ID, JobRunID: run.ID,
				ManifestHash:      manifestHash(job.TenantID, job.ID, run.ID, configHash, resultIDs, outputKeys),
				ConfigurationHash: configHash, CapturedResultIDs: string(idsJSON), RequiredOutputKeys: string(keysJSON), CreatedAt: time.Now().UTC(),
			}
			if err := tx.Create(&manifest).Error; err != nil {
				return errors.New("notification manifest could not be persisted")
			}
			for _, output := range outputs {
				receipt := models.NotificationDeliveryReceipt{
					ID: pkg.NewUUID(), TenantID: job.TenantID, JobID: job.ID, JobRunID: run.ID,
					ManifestHash: manifest.ManifestHash, OutputKey: output.Key, ChannelType: output.Identity.Type,
					Status: deliveryPending, CreatedAt: manifest.CreatedAt, UpdatedAt: manifest.CreatedAt,
				}
				if err := tx.Create(&receipt).Error; err != nil {
					return errors.New("notification receipts could not be initialized")
				}
			}
			existing = manifest
		}
		if existing.ConfigurationHash != configHash {
			return errors.New("notification output configuration conflicts with the frozen run manifest")
		}
		result = &deliverySet{job: job, run: run, manifest: existing, results: results, outputs: outputs}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

const scheduledDeliveryVersion = 1

type scheduledOutput struct {
	entry       storedJobOutput
	destination string
	template    string
	key         string
}

func scheduledOutputs(job models.Job) ([]scheduledOutput, error) {
	entries, err := readStoredJobOutputs(job)
	if err != nil {
		return nil, err
	}
	outputs := make([]scheduledOutput, 0, len(entries))
	for _, entry := range entries {
		cfg := entry.OutputConfig
		type destination struct {
			Type, Host, Account, From, Chat string
			Port                            int
			Recipients                      []string
		}
		target := destination{Type: cfg.Type}
		switch cfg.Type {
		case "telegram":
			target.Chat = strings.TrimSpace(cfg.ChatID)
			if target.Chat == "" || strings.TrimSpace(cfg.BotToken) == "" {
				return nil, ErrInvalidJobOutputs
			}
		case "email":
			target.Host, target.Port = strings.ToLower(strings.TrimSpace(cfg.SMTPHost)), cfg.SMTPPort
			target.Account, target.From = cfg.SMTPUser, strings.TrimSpace(cfg.From)
			target.Recipients = splitComma(cfg.To)
			sort.Strings(target.Recipients)
			target.Recipients = slices.Compact(target.Recipients)
			if target.Host == "" || target.Port < 1 || target.Port > 65535 || target.From == "" ||
				len(target.Recipients) == 0 || (target.Account != "" && strings.TrimSpace(cfg.SMTPPass) == "") {
				return nil, ErrInvalidJobOutputs
			}
		}
		destinationJSON, _ := json.Marshal(target)
		template := "default"
		if cfg.Template == "custom" && cfg.CustomTemplate != "" {
			template = digest([]byte(cfg.CustomTemplate))
		}
		destinationHash := digest(destinationJSON)
		identity, _ := json.Marshal([]string{"scheduled-v1", entry.ID, destinationHash, template})
		outputs = append(outputs, scheduledOutput{entry: entry, destination: destinationHash, template: template, key: digest(identity)})
	}
	slices.SortFunc(outputs, func(a, b scheduledOutput) int { return strings.Compare(a.key, b.key) })
	return outputs, nil
}

func enrollmentDigest(manifest models.NotificationDeliveryManifest, resultIDs, outputKeys []string) string {
	// MySQL may reformat its JSON columns. Hash the decoded, sorted inventory.
	value := struct {
		Version                                int
		Tenant, Job, Run, Mode, Revision, Zone string
		Reason, FinishWall, Configuration      string
		Finish, Due                            *time.Time
		ResultIDs, OutputKeys                  []string
	}{
		manifest.ScheduleVersion, manifest.TenantID, manifest.JobID, manifest.JobRunID,
		manifest.ScheduleMode, manifest.OutputsRevision, manifest.OutputTimezone, manifest.Reason, manifest.RunFinishedWall, manifest.ConfigurationHash,
		utcTimePointer(manifest.RunFinishedAt), utcTimePointer(manifest.DueAt), resultIDs, outputKeys,
	}
	encoded, _ := json.Marshal(value)
	return digest(encoded)
}

func scheduledConfigurationHash(keys, channels []string) string {
	encoded, _ := json.Marshal([2][]string{keys, channels})
	return digest(encoded)
}

func utcTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func lockedRows(tx *gorm.DB) *gorm.DB {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"})
}

func runScope(tx *gorm.DB, key DeliveryRunKey) *gorm.DB {
	return tx.Session(&gorm.Session{}).Where("tenant_id = ? AND job_id = ? AND job_run_id = ?", key.TenantID, key.JobID, key.RunID)
}

// JobRun.FinishedAt uses the existing driver's local DATETIME convention.
// Capture the exact SQL wall value independently of how the current worker's
// process timezone decodes it. The enrollment separately binds the UTC instant.
func readRunFinishWall(tx *gorm.DB, key DeliveryRunKey) (string, error) {
	var wall string
	result := tx.Model(&models.JobRun{}).
		Where("tenant_id = ? AND job_id = ? AND id = ? AND finished_at IS NOT NULL", key.TenantID, key.JobID, key.RunID).
		Select("CAST(finished_at AS CHAR)").Scan(&wall)
	if result.Error != nil || result.RowsAffected != 1 || wall == "" {
		return "", ErrOutputScheduleUnavailable
	}
	return wall, nil
}

func readScheduledInventory(query *gorm.DB, key DeliveryRunKey) (models.NotificationDeliveryManifest, []models.NotificationDeliveryReceipt, error) {
	var manifest models.NotificationDeliveryManifest
	if err := runScope(query, key).Take(&manifest).Error; err != nil {
		return manifest, nil, err
	}
	var receipts []models.NotificationDeliveryReceipt
	err := runScope(query, key).Order("output_key ASC").Find(&receipts).Error
	return manifest, receipts, err
}

// verifyScheduledInventory permits valid state transitions after enrollment.
// Identity, channel, due time and attempt provenance must still fit the enrollment.
func verifyScheduledInventory(manifest models.NotificationDeliveryManifest, receipts []models.NotificationDeliveryReceipt) ([]string, bool) {
	var ids, keys []string
	if manifest.ScheduleVersion != scheduledDeliveryVersion || manifest.RunFinishedAt == nil || manifest.RunFinishedWall == "" ||
		json.Unmarshal([]byte(manifest.CapturedResultIDs), &ids) != nil ||
		json.Unmarshal([]byte(manifest.RequiredOutputKeys), &keys) != nil ||
		len(ids) == 0 || len(keys) != len(receipts) ||
		!slices.IsSorted(ids) || !slices.IsSorted(keys) ||
		manifest.ManifestHash != enrollmentDigest(manifest, ids, keys) {
		return nil, false
	}
	for i, id := range ids {
		if id == "" || (i > 0 && ids[i-1] == id) {
			return nil, false
		}
	}
	if manifest.Reason != "" {
		return ids, manifest.DueAt == nil && len(keys) == 0 &&
			manifest.ConfigurationHash == scheduledConfigurationHash(keys, []string{}) && enrollmentHeldReason(DeliveryReason(manifest.Reason))
	}
	if manifest.DueAt == nil || manifest.DueAt.Before(*manifest.RunFinishedAt) || len(keys) == 0 ||
		(manifest.ScheduleMode != "instant" && manifest.ScheduleMode != "scheduled" && manifest.ScheduleMode != "cron") {
		return nil, false
	}
	if manifest.ScheduleMode == "instant" && !manifest.DueAt.Equal(*manifest.RunFinishedAt) {
		return nil, false
	}
	channels := make([]string, 0, len(receipts))
	for i, row := range receipts {
		if keys[i] != row.OutputKey || (i > 0 && keys[i-1] == keys[i]) ||
			row.TenantID != manifest.TenantID || row.JobID != manifest.JobID || row.JobRunID != manifest.JobRunID ||
			row.ManifestHash != manifest.ManifestHash || row.DueAt == nil || !row.DueAt.Equal(*manifest.DueAt) ||
			(row.ChannelType != "email" && row.ChannelType != "telegram") {
			return nil, false
		}
		channels = append(channels, row.ChannelType)
	}
	return ids, manifest.ConfigurationHash == scheduledConfigurationHash(keys, channels)
}

// EnrollFinalizedRun runs inside the finalizer transaction under the scoped job
// and run locks. Nothing from this transaction initiates transport.
func EnrollFinalizedRun(tx *gorm.DB, current models.Job, terminal models.JobRun) (RunEnrollment, error) {
	tx = tx.Session(&gorm.Session{Logger: logger.Discard})
	none := RunEnrollment{State: DeliveryStateNone}
	if current.ID == "" || current.TenantID == "" || terminal.ID == "" ||
		terminal.JobID != current.ID || terminal.TenantID != current.TenantID {
		return RunEnrollment{}, ErrOutputScheduleUnavailable
	}
	if !current.IsActive || current.OutputSchedule == "none" || !deliverableRunStatus(terminal.Status) {
		return none, nil
	}
	if terminal.FinishedAt == nil || terminal.FinishedAt.IsZero() {
		return RunEnrollment{}, ErrOutputScheduleUnavailable
	}
	outputs, outputErr := scheduledOutputs(current)
	if outputErr == nil && len(outputs) == 0 {
		return none, nil
	}
	key := DeliveryRunKey{TenantID: current.TenantID, JobID: current.ID, RunID: terminal.ID}
	// Check/lock the enrollment slots before locking the captured result rows.
	if _, _, err := readScheduledInventory(lockedRows(tx), key); !errors.Is(err, gorm.ErrRecordNotFound) {
		return RunEnrollment{}, ErrOutputScheduleUnavailable
	}
	var ids []string
	if err := lockedRows(tx).Model(&models.JobResult{}).Where("tenant_id = ? AND job_run_id = ?", key.TenantID, key.RunID).
		Order("id ASC").Pluck("id", &ids).Error; err != nil {
		return RunEnrollment{}, ErrOutputScheduleUnavailable
	}
	if len(ids) == 0 {
		return none, nil
	}
	finishWall, err := readRunFinishWall(tx, key)
	if err != nil {
		return RunEnrollment{}, err
	}
	finish := terminal.FinishedAt.UTC().Round(time.Millisecond)
	mode := current.OutputSchedule
	// GORM's former default was instant; an explicitly stored invalid legacy
	// value is held, and its arbitrary text never enters the manifest.
	if mode != "instant" && mode != "scheduled" && mode != "cron" {
		mode = ""
	}
	manifest := models.NotificationDeliveryManifest{
		ID: pkg.NewUUID(), TenantID: key.TenantID, JobID: key.JobID, JobRunID: key.RunID,
		ScheduleVersion: scheduledDeliveryVersion, ScheduleMode: mode, OutputsRevision: jobOutputsVersion(current),
		RunFinishedAt: &finish, RunFinishedWall: finishWall, CreatedAt: finish,
	}
	schedule, scheduleErr := ValidateOutputSchedule(OutputSchedule{Mode: current.OutputSchedule, At: current.EffectiveOutputAt(), Cron: current.OutputCron})
	switch {
	case outputErr != nil:
		manifest.Reason = string(reasonInvalidOutputs)
	case scheduleErr != nil:
		manifest.Reason = string(reasonInvalidSchedule)
	default:
		zone, err := ReadOutputTimezone(tx.Statement.Context, tx, key.TenantID)
		switch {
		case errors.Is(err, ErrInvalidOutputTimezone):
			manifest.Reason = string(reasonInvalidZone)
		case err != nil:
			return RunEnrollment{}, ErrOutputScheduleUnavailable
		default:
			manifest.OutputTimezone = zone.String()
			due, err := schedule.DueAt(finish, zone)
			if err != nil {
				manifest.Reason = string(reasonInvalidSchedule)
			} else {
				manifest.DueAt = &due
			}
		}
	}
	keys := make([]string, 0, len(outputs))
	channels := make([]string, 0, len(outputs))
	if manifest.Reason != "" {
		outputs = nil
	}
	for _, output := range outputs {
		keys = append(keys, output.key)
		channels = append(channels, output.entry.Type)
	}
	keyJSON, _ := json.Marshal(keys)
	idsJSON, _ := json.Marshal(ids)
	manifest.CapturedResultIDs, manifest.RequiredOutputKeys = string(idsJSON), string(keyJSON)
	manifest.ConfigurationHash = scheduledConfigurationHash(keys, channels)
	manifest.ManifestHash = enrollmentDigest(manifest, ids, keys)
	if err := tx.Create(&manifest).Error; err != nil {
		return RunEnrollment{}, ErrOutputScheduleUnavailable
	}
	for _, output := range outputs {
		receipt := models.NotificationDeliveryReceipt{
			ID: pkg.NewUUID(), TenantID: key.TenantID, JobID: key.JobID, JobRunID: key.RunID,
			ManifestHash: manifest.ManifestHash, OutputKey: output.key, ChannelType: output.entry.Type,
			DueAt: manifest.DueAt, Status: deliveryPending, CreatedAt: finish, UpdatedAt: finish,
		}
		if err := tx.Create(&receipt).Error; err != nil {
			return RunEnrollment{}, ErrOutputScheduleUnavailable
		}
	}
	state := DeliveryStatePending
	if manifest.Reason != "" {
		state = DeliveryStateHeld
	}
	enrollment := RunEnrollment{State: state, ScheduleMode: mode, ManifestHash: manifest.ManifestHash}
	verified, err := VerifyRunEnrollment(tx, key, enrollment)
	if err != nil || !verified {
		return RunEnrollment{}, ErrOutputScheduleUnavailable
	}
	return enrollment, nil
}

func deliverableRunStatus(status string) bool { return status == "success" || status == "partial" }

func VerifyRunEnrollment(tx *gorm.DB, key DeliveryRunKey, expected RunEnrollment) (bool, error) {
	query := lockedRows(tx.Session(&gorm.Session{Logger: logger.Discard}))
	manifest, receipts, err := readScheduledInventory(query, key)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if expected.State != DeliveryStateNone || expected.ManifestHash != "" || expected.ScheduleMode != "" {
			return false, nil
		}
		if err := runScope(query, key).Order("output_key ASC").Find(&receipts).Error; err != nil {
			return false, ErrOutputScheduleUnavailable
		}
		return len(receipts) == 0, nil
	}
	if err != nil {
		return false, ErrOutputScheduleUnavailable
	}
	if manifest.ManifestHash != expected.ManifestHash || manifest.ScheduleMode != expected.ScheduleMode {
		return false, nil
	}
	if _, valid := verifyScheduledInventory(manifest, receipts); !valid {
		return false, nil
	}
	return (expected.State == DeliveryStateHeld && manifest.Reason != "") ||
		(expected.State == DeliveryStatePending && manifest.Reason == ""), nil
}

func manifestHash(tenantID, jobID, runID, configHash string, resultIDs, outputKeys []string) string {
	ids := append([]string(nil), resultIDs...)
	keys := append([]string(nil), outputKeys...)
	sort.Strings(ids)
	sort.Strings(keys)
	encoded, _ := json.Marshal(manifestDigestInput{TenantID: tenantID, JobID: jobID, JobRunID: runID, ConfigurationHash: configHash, ResultIDs: ids, OutputKeys: keys})
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func updateRunNotifiedAt(set *deliverySet) error {
	if set == nil || len(set.results) == 0 {
		return nil
	}
	ids := make([]string, 0, len(set.results))
	for _, result := range set.results {
		ids = append(ids, result.ID)
	}
	sort.Strings(ids)
	now := time.Now().UTC()
	markedAt := make(map[string]*time.Time, len(ids))
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		var captured []models.JobResult
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id", "notified_at").
			Where("tenant_id = ? AND job_run_id = ? AND id IN ?", set.job.TenantID, set.run.ID, ids).
			Order("id ASC").Find(&captured).Error; err != nil {
			return errors.New("captured notification results could not be verified")
		}
		if len(captured) != len(ids) {
			return errors.New("captured notification result set no longer matches the run manifest")
		}
		unmarkedIDs := make([]string, 0, len(captured))
		for _, result := range captured {
			markedAt[result.ID] = result.NotifiedAt
			if result.NotifiedAt == nil {
				unmarkedIDs = append(unmarkedIDs, result.ID)
			}
		}
		if len(unmarkedIDs) > 0 {
			update := tx.Model(&models.JobResult{}).
				Where("tenant_id = ? AND job_run_id = ? AND id IN ? AND notified_at IS NULL", set.job.TenantID, set.run.ID, unmarkedIDs).
				Update("notified_at", &now)
			if update.Error != nil {
				return errors.New("captured notification results could not be marked delivered")
			}
			if update.RowsAffected != int64(len(unmarkedIDs)) {
				return errors.New("captured notification result set changed while marking delivered")
			}
			for _, id := range unmarkedIDs {
				markedAt[id] = &now
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for i := range set.results {
		set.results[i].NotifiedAt = markedAt[set.results[i].ID]
	}
	return nil
}
