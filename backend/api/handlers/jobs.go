package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api/middleware"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/engine"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/jobdispatch"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/notifications"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/xuri/excelize/v2"
)

// jobRunTimeout bounds one HTTP-started job run. The worker is owned by the engine coordinator
// (CCMAI-RUNTIME-028) and never uses the short request context. A variable only so tests can shorten it.
var jobRunTimeout = 30 * time.Minute

type CreateJobRequest struct {
	Name            string          `json:"name" binding:"required,min=2,max=255"`
	Description     string          `json:"description"`
	JobType         string          `json:"job_type" binding:"required,oneof=qc_analysis classification"`
	InputChannelIDs json.RawMessage `json:"input_channel_ids"`
	RulesContent    string          `json:"rules_content"`
	RulesConfig     json.RawMessage `json:"rules_config"`
	SkipConditions  string          `json:"skip_conditions"`
	AIProvider      string          `json:"ai_provider" binding:"omitempty,oneof=claude gemini"`
	AIModel         string          `json:"ai_model"`
	Outputs         json.RawMessage `json:"outputs" binding:"required"`
	OutputSchedule  string          `json:"output_schedule" binding:"required,oneof=instant scheduled cron none"`
	OutputCron      string          `json:"output_cron"`
	OutputAt        *time.Time      `json:"output_at"`
	ScheduleType    string          `json:"schedule_type" binding:"required,oneof=cron after_sync manual"`
	ScheduleCron    string          `json:"schedule_cron"`
}

func ListJobs(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	var jobs []models.Job
	if err := db.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&jobs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_outputs_unavailable"})
		return
	}
	public, err := notifications.ProjectJobs(jobs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_outputs_unavailable"})
		return
	}
	c.JSON(http.StatusOK, public)
}

func CreateJob(c *gin.Context) {
	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}

	tenantID := middleware.GetTenantID(c)
	ctx := c.Request.Context()
	schedule, err := checkedOutputSchedule(ctx, db.DB, tenantID, notifications.OutputSchedule{
		Mode: req.OutputSchedule, Cron: req.OutputCron, At: req.OutputAt,
	})
	if err != nil {
		writeOutputScheduleError(c, err)
		return
	}
	outputs, err := notifications.NewJobOutputs(req.Outputs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_job_outputs"})
		return
	}

	inputIDs, err := parseJobInputIDs(req.InputChannelIDs, false)
	if err != nil || len(inputIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_job_input_channels"})
		return
	}
	channelIDsJSON, _ := json.Marshal(inputIDs)
	rulesConfig := "{}"
	if req.RulesConfig != nil {
		rulesConfig = string(req.RulesConfig)
	}

	now := time.Now()
	job := models.Job{
		ID:              pkg.NewUUID(),
		TenantID:        tenantID,
		Name:            req.Name,
		Description:     req.Description,
		JobType:         req.JobType,
		InputChannelIDs: string(channelIDsJSON),
		RulesContent:    req.RulesContent,
		RulesConfig:     rulesConfig,
		SkipConditions:  req.SkipConditions,
		AIProvider:      req.AIProvider,
		AIModel:         req.AIModel,
		Outputs:         outputs,
		OutputsVersion:  pkg.NewUUID(),
		OutputSchedule:  schedule.Mode,
		OutputCron:      schedule.Cron,
		OutputAt:        schedule.At,
		OutputAtUTCMS:   absoluteOutputMillis(schedule.At),
		ScheduleType:    req.ScheduleType,
		ScheduleCron:    req.ScheduleCron,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	public, err := notifications.ProjectJob(job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_outputs_unavailable"})
		return
	}
	// SQL interpolation must never log the credential-bearing outputs column.
	err = db.DB.WithContext(c.Request.Context()).Session(&gorm.Session{Logger: logger.Discard}).
		Transaction(func(tx *gorm.DB) error {
			if _, err := lockDemoTenant(tx, tenantID); err != nil {
				return err
			}
			if err := validateJobInputChannels(tx, tenantID, inputIDs); err != nil {
				return err
			}
			return tx.Create(&job).Error
		})
	if errors.Is(err, errJobInputUnavailable) {
		c.JSON(http.StatusConflict, gin.H{"error": "job_input_channel_unavailable"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create_job_failed"})
		return
	}

	// Reload cron jobs if this is a scheduled job
	if job.ScheduleType == "cron" {
		if sched := engine.GetDefaultScheduler(); sched != nil {
			sched.ReloadJobs()
		}
	}

	// The database can apply defaults to ordinary job fields during insert.
	job.Outputs = ""
	job.OutputAt = job.EffectiveOutputAt()
	public.Job = job
	c.JSON(http.StatusCreated, public)
}

func GetJob(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")

	var job models.Job
	err := db.DB.Where("id = ? AND tenant_id = ?", jobID, tenantID).First(&job).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_outputs_unavailable"})
		return
	}
	public, err := notifications.ProjectJob(job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_outputs_unavailable"})
		return
	}
	c.JSON(http.StatusOK, public)
}

// allowedJobUpdateFields is a whitelist of fields that can be updated via the UpdateJob API.
var allowedJobUpdateFields = map[string]bool{
	"name": true, "description": true, "type": true, "status": true,
	"rules_config":  true,
	"rules_content": true, "skip_conditions": true,
	"ai_provider": true, "ai_model": true, "ai_system_prompt": true,
	"schedule_type": true, "schedule_cron": true, "schedule_enabled": true,
	"date_from": true, "date_to": true, "max_conversations": true,
}

var errJobInputUnavailable = errors.New("job_input_channel_unavailable")

func checkedOutputSchedule(ctx context.Context, query *gorm.DB, tenantID string, schedule notifications.OutputSchedule) (notifications.OutputSchedule, error) {
	normalized, err := notifications.ValidateOutputSchedule(schedule)
	if err != nil || normalized.Mode != "cron" {
		return normalized, err
	}
	zone, err := notifications.ReadOutputTimezone(ctx, query, tenantID)
	if err == nil {
		_, err = normalized.DueAt(time.Now().UTC(), zone)
	}
	return normalized, err
}

func writeOutputScheduleError(c *gin.Context, err error) {
	if errors.Is(err, notifications.ErrOutputScheduleUnavailable) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "output_schedule_unavailable"})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_output_schedule"})
}

func mergeOutputSchedule(current models.Job, raw map[string]json.RawMessage) (notifications.OutputSchedule, bool, error) {
	mode, modeEdited := raw["output_schedule"]
	cron, cronEdited := raw["output_cron"]
	at, atEdited := raw["output_at"]
	schedule := notifications.OutputSchedule{Mode: current.OutputSchedule, Cron: current.OutputCron, At: current.EffectiveOutputAt()}
	if modeEdited {
		var value *string
		if json.Unmarshal(mode, &value) != nil || value == nil {
			return schedule, true, notifications.ErrInvalidOutputSchedule
		}
		schedule.Mode = *value
		if !cronEdited && schedule.Mode != "cron" {
			schedule.Cron = ""
		}
		if !atEdited && schedule.Mode != "scheduled" {
			schedule.At = nil
		}
	}
	if cronEdited {
		var value *string
		if json.Unmarshal(cron, &value) != nil || value == nil {
			return schedule, true, notifications.ErrInvalidOutputSchedule
		}
		schedule.Cron = *value
	}
	if atEdited {
		var value *time.Time
		if json.Unmarshal(at, &value) != nil {
			return schedule, true, notifications.ErrInvalidOutputSchedule
		}
		schedule.At = value
	}
	if schedule.Mode == "scheduled" && current.OutputSchedule != "scheduled" && !atEdited {
		return schedule, true, notifications.ErrInvalidOutputSchedule
	}
	return schedule, modeEdited || cronEdited || atEdited, nil
}

func absoluteOutputMillis(at *time.Time) *int64 {
	if at == nil {
		return nil
	}
	ms := at.UnixMilli()
	return &ms
}

// parseJobInputIDs retains list order for storage and handles the historical
// update payload that wrapped a JSON array in a string.
func parseJobInputIDs(raw []byte, allowWrapped bool) ([]string, error) {
	raw = bytes.TrimSpace(raw)
	if allowWrapped && len(raw) != 0 && raw[0] == '"' {
		var wrapped string
		if err := json.Unmarshal(raw, &wrapped); err != nil {
			return nil, err
		}
		raw = bytes.TrimSpace([]byte(wrapped))
	}
	var ids []string
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &ids) != nil || len(ids) > demoMaxRows {
		return nil, errors.New("invalid input channel array")
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return nil, errors.New("empty input channel ID")
		}
	}
	return ids, nil
}

func canonicalJobInputSet(ids []string) []string {
	ordered := slices.Clone(ids)
	slices.Sort(ordered)
	return slices.Compact(ordered)
}

func validateJobInputChannels(tx *gorm.DB, tenantID string, ids []string) error {
	for chunk := range slices.Chunk(canonicalJobInputSet(ids), demoChunkSize) {
		var rows []models.Channel
		if err := demoCurrent(tx).Select("id", "tenant_id").Where("id IN ?", chunk).
			Order("id ASC").Find(&rows).Error; err != nil {
			return err
		}
		found := make([]string, 0, len(rows))
		for _, row := range rows {
			if row.TenantID != tenantID {
				return errJobInputUnavailable
			}
			found = append(found, row.ID)
		}
		slices.Sort(found)
		if !slices.Equal(found, chunk) {
			return errJobInputUnavailable
		}
	}
	return nil
}

func UpdateJob(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")
	var raw map[string]json.RawMessage
	if err := c.ShouldBindJSON(&raw); err != nil || raw == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}

	// Filter to allowed fields only — prevents mass assignment of tenant_id, id, etc.
	req := make(map[string]interface{})
	for key, val := range raw {
		if allowedJobUpdateFields[key] {
			var value interface{}
			if err := json.Unmarshal(val, &value); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
				return
			}
			req[key] = value
		}
	}

	// JSON-encode array/object rule config stored as a string.
	if v, ok := req["rules_config"]; ok {
		switch v.(type) {
		case []interface{}, map[string]interface{}:
			encoded, _ := json.Marshal(v)
			req["rules_config"] = string(encoded)
		}
	}
	var inputIDs []string
	input, editInputs := raw["input_channel_ids"]
	if editInputs {
		var err error
		inputIDs, err = parseJobInputIDs(input, true)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_job_input_channels"})
			return
		}
	}

	outputs, editOutputs := raw["outputs"]
	var version string
	if editOutputs && raw["outputs_version"] != nil && json.Unmarshal(raw["outputs_version"], &version) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_job_outputs"})
		return
	}
	fixtureLocked := errors.New("intervention_fixture_locked")
	query := db.DB.WithContext(c.Request.Context()).Session(&gorm.Session{Logger: logger.Discard})
	_, editAnalysisType := req["schedule_type"]
	_, editAnalysisCron := req["schedule_cron"]
	var reloadAnalysis bool
	err := query.Transaction(func(tx *gorm.DB) error {
		if editInputs {
			if _, err := lockDemoTenant(tx, tenantID); err != nil {
				return err
			}
		}
		var current models.Job
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND tenant_id = ?", jobID, tenantID).Take(&current).Error; err != nil {
			return err
		}
		if current.JobType == "intervention" {
			return fixtureLocked
		}
		after := current
		schedule, editSchedule, err := mergeOutputSchedule(current, raw)
		if err != nil {
			return err
		}
		if editSchedule {
			schedule, err = checkedOutputSchedule(c.Request.Context(), tx, tenantID, schedule)
			if err != nil {
				return err
			}
			after.OutputSchedule, after.OutputCron = schedule.Mode, schedule.Cron
			req["output_schedule"], req["output_cron"] = schedule.Mode, schedule.Cron
			_, editTarget := raw["output_at"]
			_, editMode := raw["output_schedule"]
			if editTarget || editMode && schedule.Mode != "scheduled" {
				after.OutputAt, after.OutputAtUTCMS = schedule.At, absoluteOutputMillis(schedule.At)
				req["output_at"], req["output_at_utc_ms"] = after.OutputAt, after.OutputAtUTCMS
			}
		}
		if editInputs {
			stored, storedErr := parseJobInputIDs([]byte(current.InputChannelIDs), true)
			oldSet, newSet := canonicalJobInputSet(stored), canonicalJobInputSet(inputIDs)
			if storedErr != nil || !slices.Equal(oldSet, newSet) {
				added := slices.DeleteFunc(slices.Clone(newSet), func(id string) bool {
					_, existed := slices.BinarySearch(oldSet, id)
					return existed
				})
				if err := validateJobInputChannels(tx, tenantID, added); err != nil {
					return err
				}
				encoded, _ := json.Marshal(inputIDs)
				req["input_channel_ids"] = string(encoded)
			}
		}
		if editOutputs {
			revised, err := notifications.MergeJobOutputs(current, version, outputs)
			if err != nil {
				return err
			}
			after.Outputs, after.OutputsVersion = revised, pkg.NewUUID()
			req["outputs"], req["outputs_version"] = after.Outputs, after.OutputsVersion
		}
		updatedAt := time.Now().UTC()
		req["updated_at"] = updatedAt
		result := tx.Model(&models.Job{}).Where("id = ? AND tenant_id = ?", jobID, tenantID).Updates(req)
		if result.Error != nil {
			return result.Error
		}
		if editOutputs && result.RowsAffected != 1 {
			return notifications.ErrJobOutputConflict
		}
		if editAnalysisType || editAnalysisCron {
			var persisted models.Job
			if err := tx.Select("schedule_type", "schedule_cron").
				Where("id = ? AND tenant_id = ?", jobID, tenantID).Take(&persisted).Error; err != nil {
				return err
			}
			reloadAnalysis = persisted.ScheduleType != current.ScheduleType || persisted.ScheduleCron != current.ScheduleCron
		}
		if editOutputs || current.OutputSchedule != after.OutputSchedule && after.OutputSchedule == "none" {
			return notifications.CancelPendingForJobEdit(tx, current, after, updatedAt)
		}
		return nil
	})
	switch {
	case err == nil:
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	case errors.Is(err, fixtureLocked):
		c.JSON(http.StatusForbidden, gin.H{"error": "intervention_fixture_locked"})
		return
	case errors.Is(err, notifications.ErrJobOutputConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "job_outputs_conflict"})
		return
	case errors.Is(err, errJobInputUnavailable):
		c.JSON(http.StatusConflict, gin.H{"error": "job_input_channel_unavailable"})
		return
	case errors.Is(err, notifications.ErrInvalidJobOutputs):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_job_outputs"})
		return
	case errors.Is(err, notifications.ErrInvalidOutputSchedule), errors.Is(err, notifications.ErrInvalidOutputTimezone), errors.Is(err, notifications.ErrOutputScheduleUnavailable):
		writeOutputScheduleError(c, err)
		return
	case errors.Is(err, notifications.ErrJobOutputsUnavailable):
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_outputs_unavailable"})
		return
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update_job_failed"})
		return
	}

	if reloadAnalysis {
		if sched := engine.GetDefaultScheduler(); sched != nil {
			sched.ReloadJobs()
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func DeleteJob(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")

	// Check job exists
	var job models.Job
	if err := db.DB.Where("id = ? AND tenant_id = ?", jobID, tenantID).First(&job).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}

	// Cascade delete: results → runs → usage logs → notification logs → job, all
	// inside one transaction. Job runs are locked (FOR UPDATE) first — same
	// parent-first protocol as DeleteChannel/PurgeChannelConversations — so a
	// concurrent saveResults() holding that lock is waited out, and once it
	// releases, the child deletes below see everything it just wrote.
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := engine.GuardJobMutation(tx, tenantID, jobID); err != nil {
			return err
		}
		var runs []models.JobRun
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Order("id ASC").
			Find(&runs).Error; err != nil {
			return fmt.Errorf("lock job runs: %w", err)
		}
		runIDs := make([]string, len(runs))
		for i, r := range runs {
			runIDs[i] = r.ID
		}
		if err := notifications.CancelPendingForRunRemoval(tx, tenantID, jobID, runIDs, notifications.ReasonJobDeleted, time.Now().UTC()); err != nil {
			return err
		}
		if len(runIDs) > 0 {
			if err := tx.Where("job_run_id IN ? AND tenant_id = ?", runIDs, tenantID).Delete(&models.JobResult{}).Error; err != nil {
				return fmt.Errorf("delete job results: %w", err)
			}
			if err := tx.Where("job_run_id IN ? AND tenant_id = ?", runIDs, tenantID).Delete(&models.AnalysisSnapshot{}).Error; err != nil {
				return fmt.Errorf("delete analysis snapshots: %w", err)
			}
		}
		if err := tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.JobRun{}).Error; err != nil {
			return fmt.Errorf("delete job runs: %w", err)
		}
		if err := tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.AIUsageLog{}).Error; err != nil {
			return fmt.Errorf("delete ai usage logs: %w", err)
		}
		if err := tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.NotificationLog{}).Error; err != nil {
			return fmt.Errorf("delete notification logs: %w", err)
		}
		if err := tx.Where("id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.Job{}).Error; err != nil {
			return fmt.Errorf("delete job: %w", err)
		}
		return nil
	})
	if errors.Is(err, engine.ErrWaitDataLineage) {
		c.JSON(http.StatusConflict, gin.H{"error": "intervention_history_in_use"})
		return
	}
	if errors.Is(err, engine.ErrJobBusy) {
		// An owned or stored running run exists: nothing was deleted or reset.
		c.JSON(http.StatusConflict, gin.H{"error": "job_already_running"})
		return
	}
	if errors.Is(err, engine.ErrJobMissing) {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}
	if err != nil {
		log.Printf("[error] delete job %s cascade: %v", jobID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete_job_failed"})
		return
	}

	// Reload cron jobs after deletion
	if job.ScheduleType == "cron" {
		if sched := engine.GetDefaultScheduler(); sched != nil {
			sched.ReloadJobs()
		}
	}

	db.LogActivity(tenantID, middleware.GetUserID(c), middleware.GetUserEmail(c), "job.delete", "job", jobID, "Deleted job: "+job.Name, "", c.ClientIP())

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func ClearJobResults(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")

	var job models.Job
	if err := db.DB.Where("id = ? AND tenant_id = ?", jobID, tenantID).First(&job).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}
	// Keep the lineage check, parent/run locks and every destructive write in
	// the same transaction. Otherwise admission could race the checked fence.
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := engine.GuardJobMutation(tx, tenantID, jobID); err != nil {
			return err
		}
		var runs []models.JobRun
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Order("id ASC").Find(&runs).Error; err != nil {
			return err
		}
		runIDs := make([]string, 0, len(runs))
		for _, run := range runs {
			runIDs = append(runIDs, run.ID)
		}
		if err := notifications.CancelPendingForRunRemoval(tx, tenantID, jobID, runIDs, notifications.ReasonResultsRemoved, time.Now().UTC()); err != nil {
			return err
		}
		if len(runIDs) > 0 {
			if err := tx.Where("job_run_id IN ? AND tenant_id = ?", runIDs, tenantID).Delete(&models.JobResult{}).Error; err != nil {
				return err
			}
			if err := tx.Where("job_run_id IN ? AND tenant_id = ?", runIDs, tenantID).Delete(&models.AnalysisSnapshot{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.AIUsageLog{}).Error; err != nil {
			return err
		}
		return tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.NotificationLog{}).Error
	})
	if errors.Is(err, engine.ErrWaitDataLineage) || errors.Is(err, engine.ErrJobBusy) {
		c.JSON(http.StatusConflict, gin.H{"error": "intervention_history_in_use"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "clear_results_failed"})
		return
	}

	db.LogActivity(tenantID, middleware.GetUserID(c), middleware.GetUserEmail(c), "job.clear_results", "job", jobID, "Cleared results for job: "+job.Name, "", c.ClientIP())

	c.JSON(http.StatusOK, gin.H{"message": "cleared"})
}

func ClearJobRuns(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")

	var job models.Job
	if err := db.DB.Where("id = ? AND tenant_id = ?", jobID, tenantID).First(&job).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}

	// Cascade delete: results → runs → usage logs → notification logs, all inside
	// one transaction. Job runs are locked (FOR UPDATE) first, same protocol as
	// DeleteJob, so a concurrent saveResults() holding that lock is waited out and
	// its evidence is caught by the child deletes once it releases.
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := engine.GuardJobMutation(tx, tenantID, jobID); err != nil {
			return err
		}
		var runs []models.JobRun
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Order("id ASC").
			Find(&runs).Error; err != nil {
			return fmt.Errorf("lock job runs: %w", err)
		}
		runIDs := make([]string, len(runs))
		for i, r := range runs {
			runIDs[i] = r.ID
		}
		if err := notifications.CancelPendingForRunRemoval(tx, tenantID, jobID, runIDs, notifications.ReasonResultsRemoved, time.Now().UTC()); err != nil {
			return err
		}
		if len(runIDs) > 0 {
			if err := tx.Where("job_run_id IN ? AND tenant_id = ?", runIDs, tenantID).Delete(&models.JobResult{}).Error; err != nil {
				return fmt.Errorf("delete job results: %w", err)
			}
			if err := tx.Where("job_run_id IN ? AND tenant_id = ?", runIDs, tenantID).Delete(&models.AnalysisSnapshot{}).Error; err != nil {
				return fmt.Errorf("delete analysis snapshots: %w", err)
			}
		}
		if err := tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.JobRun{}).Error; err != nil {
			return fmt.Errorf("delete job runs: %w", err)
		}
		if err := tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.AIUsageLog{}).Error; err != nil {
			return fmt.Errorf("delete ai usage logs: %w", err)
		}
		if err := tx.Where("job_id = ? AND tenant_id = ?", jobID, tenantID).Delete(&models.NotificationLog{}).Error; err != nil {
			return fmt.Errorf("delete notification logs: %w", err)
		}
		if err := tx.Model(&job).Updates(map[string]interface{}{
			"last_run_at":     nil,
			"last_run_status": "",
			"updated_at":      time.Now(),
		}).Error; err != nil {
			return fmt.Errorf("reset job run state: %w", err)
		}
		return nil
	})
	if errors.Is(err, engine.ErrWaitDataLineage) {
		c.JSON(http.StatusConflict, gin.H{"error": "intervention_history_in_use"})
		return
	}
	if errors.Is(err, engine.ErrJobBusy) {
		c.JSON(http.StatusConflict, gin.H{"error": "job_already_running"})
		return
	}
	if errors.Is(err, engine.ErrJobMissing) {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}
	if err != nil {
		log.Printf("[error] clear job runs %s: %v", jobID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "clear_runs_failed"})
		return
	}

	db.LogActivity(tenantID, middleware.GetUserID(c), middleware.GetUserEmail(c), "job.clear_runs", "job", jobID, "Cleared all runs for job: "+job.Name, "", c.ClientIP())

	c.JSON(http.StatusOK, gin.H{"message": "cleared"})
}

func TestRunJob(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")

	var job models.Job
	if err := db.DB.Where("id = ? AND tenant_id = ?", jobID, tenantID).First(&job).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}
	if job.JobType == "intervention" {
		c.JSON(http.StatusForbidden, gin.H{"error": "intervention_manual_only"})
		return
	}

	// A job dispatch that cannot get a valid configuration must not be
	// acknowledged: validate before launching any worker. The error is not
	// logged or returned because validation messages describe secret
	// configuration.
	cfg, err := loadJobDispatchConfig()
	if err != nil || cfg == nil {
		log.Printf("[error] test-run for job %s not admitted: configuration invalid", job.Name)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_start_failed"})
		return
	}

	res, ok := reserveJobRunOrRespond(c, job)
	if !ok {
		return
	}
	if err := startTestRunJob(job, cfg, testRunConversationLimit, res); err != nil {
		abortReservedStart(job, res)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_start_failed"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"message": "test_run_started", "run_id": res.RunID()})
}

func TriggerJob(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")

	var job models.Job
	if err := db.DB.Where("id = ? AND tenant_id = ?", jobID, tenantID).First(&job).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}
	if job.JobType == "intervention" {
		c.JSON(http.StatusForbidden, gin.H{"error": "intervention_manual_only"})
		return
	}

	// CCMAI-RUNTIME-027: strict admission, before any configuration load or worker start, so a
	// rejected request has no side effect. mode: "unanalyzed" | "since_last" | "conditional";
	// absent means since_last, or conditional with the legacy full=true alias. full is
	// absent/empty/true/false only and full=true conflicts with an explicit non-conditional mode.
	params, code := parseTriggerParams(c.Request.URL.Query())
	if code != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": code})
		return
	}

	// CCMAI-RUNTIME-044: configuration validation, reservation, worker start and start-failure abort
	// are the shared jobdispatch service, also used by the MCP trigger. Nothing is acknowledged
	// before the run is reserved and its worker handed off.
	runID, err := triggerDispatcher().Dispatch(job, jobdispatch.Params{
		Mode: params.mode, DateFrom: params.dateFrom, DateTo: params.dateTo, Limit: params.maxConv,
	})
	switch {
	case err == nil:
		c.JSON(http.StatusAccepted, gin.H{"message": "job_triggered", "run_id": runID})
	case errors.Is(err, jobdispatch.ErrBusy):
		c.JSON(http.StatusConflict, gin.H{"error": "job_already_running"})
	case errors.Is(err, jobdispatch.ErrMissing):
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_start_failed"})
	}
}

// triggerDispatcher adapts the HTTP seams (loadJobDispatchConfig, startTriggerJob, jobRunTimeout)
// to the shared dispatch service. The seams are read at request time so handler tests can still
// intercept configuration loading and the worker launch.
func triggerDispatcher() *jobdispatch.Service {
	return &jobdispatch.Service{
		Label:      "trigger",
		Timeout:    jobRunTimeout,
		LoadConfig: func() (*config.Config, error) { return loadJobDispatchConfig() },
		Start: func(job models.Job, cfg *config.Config, p jobdispatch.Params, res *engine.JobRunReservation) error {
			return startTriggerJob(job, cfg, triggerJobParams{mode: p.Mode, dateFrom: p.DateFrom, dateTo: p.DateTo, maxConv: p.Limit}, res)
		},
	}
}

// loadJobDispatchConfig loads and validates configuration for a job dispatch
// (test-run or trigger). It is a variable only so handler tests can force a
// load failure without touching real environment/config state.
var loadJobDispatchConfig = config.Load

// testRunConversationLimit caps how many conversations a test run analyzes.
const testRunConversationLimit = 3

// reserveJobRunOrRespond reserves the job synchronously (CCMAI-RUNTIME-028) before the handler may
// answer 202: busy => 409 job_already_running, any admission/DB failure => generic 500
// job_start_failed, a vanished job => 404. The reservation's context is independent of the request.
func reserveJobRunOrRespond(c *gin.Context, job models.Job) (*engine.JobRunReservation, bool) {
	res, err := engine.ReserveJobRun(context.Background(), job, jobRunTimeout)
	switch {
	case err == nil:
		return res, true
	case errors.Is(err, engine.ErrJobBusy):
		c.JSON(http.StatusConflict, gin.H{"error": "job_already_running"})
	case errors.Is(err, engine.ErrJobMissing):
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
	default:
		log.Printf("[error] job %s not admitted", job.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_start_failed"})
	}
	return nil, false
}

// abortReservedStart closes a reservation whose worker could not be started: the stored row is
// finalized as error (checked) or, if that cannot be recorded, stays running and keeps blocking.
func abortReservedStart(job models.Job, res *engine.JobRunReservation) {
	jobdispatch.AbortReservation(job, res)
}

// startTestRunJob launches the background test-run worker for a reservation the handler already
// holds, with the configuration already validated for this request and the conversation limit
// chosen by the handler. It consumes the reservation exactly once. It is a variable only so handler
// tests can observe dispatch without running a real analyzer/provider.
var startTestRunJob = func(job models.Job, cfg *config.Config, limit int, res *engine.JobRunReservation) error {
	return jobdispatch.StartWorker("test-run", newTriggerAnalyzer, job, cfg, jobdispatch.Params{Mode: "test_run", Limit: limit}, res)
}

// newTriggerAnalyzer builds the analyzer for a trigger. It is a variable only so a test can route
// the real trigger worker through a synthetic provider (no real AI call).
var newTriggerAnalyzer = engine.NewAnalyzer

var decimalCapRe = regexp.MustCompile(`^[0-9]+$`)

// parseTriggerParams validates the trigger query. It returns the bounded error code
// ("invalid_run_parameters" or "invalid_date_range") or an empty code. limit absent, empty or zero
// means unlimited; otherwise it is an unsigned decimal integer (no sign, space or fraction).
func parseTriggerParams(q url.Values) (triggerJobParams, string) {
	mode := q.Get("mode")
	full := false
	switch q.Get("full") {
	case "", "false":
	case "true":
		full = true
	default:
		return triggerJobParams{}, "invalid_run_parameters"
	}
	if mode == "" {
		if full {
			mode = "conditional"
		} else {
			mode = "since_last"
		}
	} else if full && mode != "conditional" {
		return triggerJobParams{}, "invalid_run_parameters"
	}
	if mode != "unanalyzed" && mode != "since_last" && mode != "conditional" {
		return triggerJobParams{}, "invalid_run_parameters"
	}
	dateFrom, dateTo := q.Get("from"), q.Get("to")
	if (dateFrom != "" || dateTo != "") && mode != "conditional" {
		return triggerJobParams{}, "invalid_run_parameters"
	}
	if _, err := parseBusinessRange(dateFrom, dateTo); err != nil {
		return triggerJobParams{}, "invalid_date_range"
	}
	maxConv := 0
	if raw := q.Get("limit"); raw != "" {
		if !decimalCapRe.MatchString(raw) {
			return triggerJobParams{}, "invalid_run_parameters"
		}
		n, err := strconv.Atoi(raw)
		if err != nil {
			return triggerJobParams{}, "invalid_run_parameters"
		}
		maxConv = n
	}
	return triggerJobParams{mode: mode, dateFrom: dateFrom, dateTo: dateTo, maxConv: maxConv}, ""
}

// triggerJobParams carries TriggerJob's resolved mode/date/limit parameters
// unchanged into startTriggerJob, so admission never alters trigger semantics.
type triggerJobParams struct {
	mode             string
	dateFrom, dateTo string
	maxConv          int
}

// startTriggerJob launches the background trigger worker for a reservation the handler already
// holds, with the configuration already validated for this request. It consumes the reservation
// exactly once. It is a variable only so handler tests can observe dispatch without running a real
// analyzer/provider.
var startTriggerJob = func(job models.Job, cfg *config.Config, p triggerJobParams, res *engine.JobRunReservation) error {
	return jobdispatch.StartWorker("trigger", newTriggerAnalyzer, job, cfg,
		jobdispatch.Params{Mode: p.mode, DateFrom: p.dateFrom, DateTo: p.dateTo, Limit: p.maxConv}, res)
}

var runIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// CancelJob requests cancellation of the job's current run (CCMAI-RUNTIME-028). The optional
// run_id must be the locally owned current run; omission selects it at the serialization point.
// The request is process-local: this handler signals the exact owner's context and writes nothing;
// the worker records the cancelled terminal state, so 202 job_cancel_requested is not terminal
// cancellation.
func CancelJob(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := middleware.GetUserID(c)
	jobID := c.Param("jobId")

	var job models.Job
	if err := db.DB.Where("id = ? AND tenant_id = ?", jobID, tenantID).First(&job).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job_not_found"})
		return
	}

	runID := ""
	if vals, present := c.Request.URL.Query()["run_id"]; present {
		if len(vals) != 1 || !runIDRe.MatchString(vals[0]) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_run_id"})
			return
		}
		runID = vals[0]
	}

	target, err := engine.CancelJobRun(tenantID, job.ID, runID)
	switch {
	case err == nil:
		log.Printf("[security] job cancel requested: user=%s job=%s run=%s tenant=%s ip=%s", userID, jobID, target, tenantID, c.ClientIP())
		c.JSON(http.StatusAccepted, gin.H{"message": "job_cancel_requested", "run_id": target})
	case errors.Is(err, engine.ErrRunNotRunning):
		c.JSON(http.StatusConflict, gin.H{"error": "job_not_running"})
	case errors.Is(err, engine.ErrRunNotOwned):
		c.JSON(http.StatusConflict, gin.H{"error": "job_run_not_owned"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_cancel_failed"})
	}
}

func ListJobRuns(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")

	var runs []models.JobRun
	ctx := c.Request.Context()
	if err := db.DB.WithContext(ctx).Where("job_id = ? AND tenant_id = ?", jobID, tenantID).
		Order("started_at DESC").Limit(50).Find(&runs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_runs_unavailable"})
		return
	}
	ids := make([]string, len(runs))
	for i, run := range runs {
		ids[i] = run.ID
	}
	states, err := notifications.ListDeliveryStates(ctx, db.DB, tenantID, jobID, ids)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "job_runs_unavailable"})
		return
	}
	type publicRun struct {
		models.JobRun
		Delivery *notifications.RunDeliveryState `json:"delivery,omitempty"`
	}
	result := make([]publicRun, len(runs))
	for i, run := range runs {
		result[i].JobRun = run
		if state, ok := states[run.ID]; ok {
			result[i].Delivery = &state
		}
	}
	c.JSON(http.StatusOK, result)
}

func TestOutput(c *gin.Context) {
	var req struct {
		Type     string `json:"type" binding:"required,oneof=telegram email"`
		BotToken string `json:"bot_token"`
		ChatID   string `json:"chat_id"`
		// Email fields can be added later
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}

	ctx := c.Request.Context()

	switch req.Type {
	case "telegram":
		if req.BotToken == "" || req.ChatID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bot_token and chat_id are required"})
			return
		}
		notifier := notifications.NewTelegramNotifier(req.BotToken, req.ChatID)
		err := notifier.Send(ctx, "Customer Care Monitor AI - Test", "Đây là tin nhắn thử nghiệm từ Customer Care Monitor AI.\nKết nối Telegram thành công!")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "output_test_failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Telegram message sent"})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported output type"})
	}
}

// JobResultWithIntegrity is a job result plus its read-time, local-only
// source-integrity status (CCMAI-RUNTIME-004 semantics). R005 confidence
// fields are carried unchanged by the embedded JobResult.
type JobResultWithIntegrity struct {
	models.JobResult
	SourceIntegrityStatus string `json:"source_integrity_status"`
}

func ListJobResults(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	runID := c.Param("runId")

	var results []models.JobResult
	if err := db.DB.Where("job_run_id = ? AND tenant_id = ?", runID, tenantID).
		Order("created_at DESC").Find(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}

	refs := make([]sourceIntegrityRef, len(results))
	for i, r := range results {
		refs[i] = sourceIntegrityRef{ConversationID: r.ConversationID, JobRunID: r.JobRunID, AnalysisSnapshotID: r.AnalysisSnapshotID}
	}
	statuses, err := computeSourceIntegrity(tenantID, refs)
	if err != nil {
		log.Printf("[jobs] source integrity: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}

	out := make([]JobResultWithIntegrity, len(results))
	for i, r := range results {
		out[i] = JobResultWithIntegrity{JobResult: r, SourceIntegrityStatus: statuses[i]}
	}
	c.JSON(http.StatusOK, out)
}

// JobResultWithConvDate extends JobResult with the conversation's start date,
// customer name and read-time source-integrity status.
type JobResultWithConvDate struct {
	models.JobResult
	ConversationDate      *time.Time `json:"conversation_date"`
	CustomerName          string     `json:"customer_name"`
	SourceIntegrityStatus string     `gorm:"-" json:"source_integrity_status"`
}

// loadJobResultsWithIntegrity loads every result of the job's runs, newest
// first, and attaches source_integrity_status. Any query error is returned so
// callers fail before writing a response body or download headers.
func loadJobResultsWithIntegrity(tenantID, jobID string) ([]JobResultWithConvDate, error) {
	var runIDs []string
	if err := db.DB.Model(&models.JobRun{}).Where("job_id = ? AND tenant_id = ?", jobID, tenantID).
		Pluck("id", &runIDs).Error; err != nil {
		return nil, fmt.Errorf("truy vấn lần chạy: %w", err)
	}
	if len(runIDs) == 0 {
		return []JobResultWithConvDate{}, nil
	}

	var results []JobResultWithConvDate
	if err := db.DB.Model(&models.JobResult{}).
		Select("job_results.*, (SELECT MIN(m.sent_at) FROM messages m WHERE m.conversation_id = job_results.conversation_id) as conversation_date, conversations.customer_name as customer_name").
		Joins("LEFT JOIN conversations ON conversations.id = job_results.conversation_id").
		Where("job_results.job_run_id IN ? AND job_results.tenant_id = ?", runIDs, tenantID).
		Order("job_results.created_at DESC").
		Find(&results).Error; err != nil {
		return nil, fmt.Errorf("truy vấn kết quả: %w", err)
	}

	refs := make([]sourceIntegrityRef, len(results))
	for i, r := range results {
		refs[i] = sourceIntegrityRef{ConversationID: r.ConversationID, JobRunID: r.JobRunID, AnalysisSnapshotID: r.AnalysisSnapshotID}
	}
	statuses, err := computeSourceIntegrity(tenantID, refs)
	if err != nil {
		return nil, err
	}
	for i := range results {
		results[i].SourceIntegrityStatus = statuses[i]
	}
	return results, nil
}

// ListAllJobResults returns all results across all runs for a job.
func ListAllJobResults(c *gin.Context) {
	results, err := loadJobResultsWithIntegrity(middleware.GetTenantID(c), c.Param("jobId"))
	if err != nil {
		log.Printf("[jobs] list all results: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}
	c.JSON(http.StatusOK, results)
}

// exportConvRow holds one grouped conversation row for export.
type exportConvRow struct {
	CustomerName          string
	ConversationDate      string
	EvalDate              string
	Review                string
	Verdict               string
	Score                 string
	Issues                string
	SourceIntegrity       string
	SourceIntegrityDetail string
}

// exportIntegrity collects one conversation group's per-result statuses. The
// export groups every run's results for a conversation, so a group can mix
// statuses; all distinct ones are shown, most concerning first, plus a
// per-result "id: label" detail for traceability.
type exportIntegrity struct {
	statuses []string
	details  []string
}

func (e *exportIntegrity) add(r JobResultWithConvDate) {
	e.statuses = append(e.statuses, r.SourceIntegrityStatus)
	e.details = append(e.details, r.ID+": "+sourceIntegrityLabel(r.SourceIntegrityStatus))
}

func (e *exportIntegrity) summary() string { return distinctSourceIntegrityLabels(e.statuses) }
func (e *exportIntegrity) detail() string  { return strings.Join(e.details, "; ") }

const (
	exportIntegrityHeader       = "Tính toàn vẹn nguồn"
	exportIntegrityDetailHeader = "Chi tiết toàn vẹn nguồn (mã kết quả)"
)

// buildExportRows groups raw JobResultWithConvDate records by conversation and returns sorted rows.
func buildExportRows(results []JobResultWithConvDate) []exportConvRow {
	type convGroup struct {
		customerName     string
		conversationDate string
		evalDate         string
		review           string
		verdict          string
		score            string
		violations       []string
		integrity        exportIntegrity
	}
	groups := map[string]*convGroup{}
	order := []string{}

	for _, r := range results {
		cid := r.ConversationID
		if _, ok := groups[cid]; !ok {
			convDate := ""
			if r.ConversationDate != nil {
				convDate = r.ConversationDate.Format("2006-01-02 15:04")
			}
			groups[cid] = &convGroup{
				customerName:     r.CustomerName,
				conversationDate: convDate,
			}
			order = append(order, cid)
		}
		g := groups[cid]
		g.integrity.add(r)
		if r.ResultType == "conversation_evaluation" {
			verdict := r.Severity
			if verdict == "PASS" {
				g.verdict = "Đạt"
			} else if verdict == "SKIP" {
				g.verdict = "Bỏ qua"
			} else {
				g.verdict = "Không đạt"
			}
			g.review = r.Evidence
			g.evalDate = r.CreatedAt.Format("2006-01-02 15:04")
			// Parse score from detail JSON
			var detail map[string]interface{}
			if err := json.Unmarshal([]byte(r.Detail), &detail); err == nil {
				if s, ok := detail["score"]; ok {
					g.score = fmt.Sprintf("%v", s)
				}
			}
		} else if r.ResultType != "conversation_evaluation" {
			issue := r.RuleName
			if r.Evidence != "" {
				issue += ": " + r.Evidence
			}
			g.violations = append(g.violations, issue)
		}
	}

	rows := make([]exportConvRow, 0, len(order))
	for _, cid := range order {
		g := groups[cid]
		rows = append(rows, exportConvRow{
			CustomerName:          g.customerName,
			ConversationDate:      g.conversationDate,
			EvalDate:              g.evalDate,
			Review:                g.review,
			Verdict:               g.verdict,
			Score:                 g.score,
			Issues:                strings.Join(g.violations, "; "),
			SourceIntegrity:       g.integrity.summary(),
			SourceIntegrityDetail: g.integrity.detail(),
		})
	}
	return rows
}

// ExportJobResults returns all results as CSV or XLSX for download. Every
// query (results, source integrity, job type, classification chat text) runs
// and is checked before any download header or file byte is written.
func ExportJobResults(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	jobID := c.Param("jobId")
	format := c.DefaultQuery("format", "csv")

	results, err := loadJobResultsWithIntegrity(tenantID, jobID)
	if err != nil {
		log.Printf("[jobs] export results: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}

	var jobType string
	if err := db.DB.Model(&models.Job{}).Where("id = ? AND tenant_id = ?", jobID, tenantID).Pluck("job_type", &jobType).Error; err != nil {
		log.Printf("[jobs] export job type: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}

	if jobType == "classification" {
		exportClassification(c, tenantID, results, format)
		return
	}

	rows := buildExportRows(results)
	headers := []string{"Tên", "Ngày phát sinh chat", "Ngày đánh giá", "Kết quả đánh giá chi tiết", "Đánh giá", "Điểm", "Vấn đề", exportIntegrityHeader, exportIntegrityDetailHeader}
	records := make([][]string, 0, len(rows))
	for _, r := range rows {
		records = append(records, []string{r.CustomerName, r.ConversationDate, r.EvalDate, r.Review, r.Verdict, r.Score, r.Issues, r.SourceIntegrity, r.SourceIntegrityDetail})
	}
	writeJobExport(c, "results", format, headers, records)
}

func writeJobExport(c *gin.Context, filename, format string, headers []string, records [][]string) {
	if format == "xlsx" {
		writeResultsXLSX(c, filename, headers, records)
		return
	}
	writeResultsCSV(c, filename, headers, records)
}

// loadChatTextByConversation reads each conversation's messages as they are
// now (not the analyzed snapshot), in chunked tenant-scoped batches.
func loadChatTextByConversation(tenantID string, convIDs []string) (map[string]string, error) {
	lines := map[string][]string{}
	for _, chunk := range chunkStrings(convIDs, sourceIntegrityBatchSize) {
		var messages []models.Message
		if err := db.DB.Where("tenant_id = ? AND conversation_id IN ?", tenantID, chunk).
			Order("conversation_id ASC, sent_at ASC, id ASC").Find(&messages).Error; err != nil {
			return nil, fmt.Errorf("truy vấn nội dung chat: %w", err)
		}
		for _, m := range messages {
			if m.Content == "" {
				continue
			}
			name := m.SenderName
			if name == "" {
				name = m.SenderType
			}
			lines[m.ConversationID] = append(lines[m.ConversationID], fmt.Sprintf("[%s] %s", name, m.Content))
		}
	}
	chat := make(map[string]string, len(lines))
	for cid, l := range lines {
		chat[cid] = strings.Join(l, "\n")
	}
	return chat, nil
}

// exportClassification exports classification results with Tags + Issues + Chat content columns.
func exportClassification(c *gin.Context, tenantID string, results []JobResultWithConvDate, format string) {
	type convGroup struct {
		customerName     string
		conversationDate string
		evalDate         string
		tags             []string
		issues           []string
		integrity        exportIntegrity
	}
	groups := map[string]*convGroup{}
	order := []string{}

	for _, r := range results {
		cid := r.ConversationID
		if _, ok := groups[cid]; !ok {
			convDate := ""
			if r.ConversationDate != nil {
				convDate = r.ConversationDate.Format("2006-01-02 15:04")
			}
			groups[cid] = &convGroup{
				customerName:     r.CustomerName,
				conversationDate: convDate,
			}
			order = append(order, cid)
		}
		g := groups[cid]
		g.integrity.add(r)
		if r.ResultType == "conversation_evaluation" {
			g.evalDate = r.CreatedAt.Format("2006-01-02 15:04")
		} else if r.ResultType == "classification_tag" {
			g.tags = append(g.tags, r.RuleName)
			if r.Evidence != "" {
				g.issues = append(g.issues, r.Evidence)
			}
		}
	}

	chatMap, err := loadChatTextByConversation(tenantID, order)
	if err != nil {
		log.Printf("[jobs] export classification chat: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query_failed"})
		return
	}

	headers := []string{"Tên", "Ngày phát sinh chat", "Ngày đánh giá", "Loại", "Vấn đề",
		exportChatHeader, exportIntegrityHeader, exportIntegrityDetailHeader}
	records := make([][]string, 0, len(order))
	for _, cid := range order {
		g := groups[cid]
		records = append(records, []string{
			g.customerName, g.conversationDate, g.evalDate,
			strings.Join(g.tags, "\n"), strings.Join(g.issues, "\n"), chatMap[cid],
			g.integrity.summary(), g.integrity.detail(),
		})
	}
	writeJobExport(c, "classification", format, headers, records)
}

// exportChatHeader makes clear the chat text is read at export time and may
// differ from what was analyzed.
const exportChatHeader = "Nội dung chat (đọc lúc xuất file, có thể khác bản đã phân tích)"

func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}
