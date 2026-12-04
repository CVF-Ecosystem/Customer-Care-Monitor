package handlers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/engine"
)

const (
	demoManifestKey = "ccma_demo_import_v1"
	demoMarkerKey   = "is_demo_data"
	demoMaxBytes    = 512 * 1024
	demoMaxRows     = 8192
	demoChunkSize   = 256
)

var (
	errDemoProvenance = errors.New("demo_provenance_unavailable")
	errDemoConflict   = errors.New("demo_reset_conflict")
	errDemoHasData    = errors.New("tenant_has_data")
)

type demoRow struct {
	ID      string   `json:"id"`
	Parents []string `json:"parents,omitempty"`
	Digest  string   `json:"digest"`
}

type demoManifest struct {
	Version       int       `json:"version"`
	TenantID      string    `json:"tenant_id"`
	ImportID      string    `json:"import_id"`
	Witness       string    `json:"witness"`
	Channels      []demoRow `json:"channels"`
	Conversations []demoRow `json:"conversations"`
	Messages      []demoRow `json:"messages"`
	Jobs          []demoRow `json:"jobs"`
	JobRuns       []demoRow `json:"job_runs"`
	JobResults    []demoRow `json:"job_results"`
	AIUsageLogs   []demoRow `json:"ai_usage_logs"`
}

func readDemoSettings(raw, tenantID string) (map[string]json.RawMessage, bool, *demoManifest, error) {
	settings := make(map[string]json.RawMessage)
	raw = strings.TrimSpace(raw)
	if raw != "" && raw != "null" && (json.Unmarshal([]byte(raw), &settings) != nil || settings == nil) {
		return nil, false, nil, errDemoProvenance
	}
	marker, marked := settings[demoMarkerKey]
	stored, present := settings[demoManifestKey]
	if !marked && !present {
		return settings, false, nil, nil
	}
	isDemo := string(marker) == "true"
	if !isDemo || !present || len(stored) > demoMaxBytes {
		return settings, isDemo, nil, errDemoProvenance
	}
	var manifest demoManifest
	decoder := json.NewDecoder(bytes.NewReader(stored))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&manifest) != nil || !manifest.valid(tenantID) {
		return settings, isDemo, nil, errDemoProvenance
	}
	return settings, true, &manifest, nil
}

func demoHex(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func demoUUID(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id != uuid.Nil && id.String() == s
}

func (m *demoManifest) valid(tenantID string) bool {
	if m.Version != 1 || m.TenantID != tenantID || !demoUUID(m.ImportID) || !demoHex(m.Witness) {
		return false
	}
	groups := [][]demoRow{m.Channels, m.Conversations, m.Messages, m.Jobs, m.JobRuns, m.JobResults, m.AIUsageLogs}
	indexes := make([]map[string]struct{}, len(groups))
	total := 0
	for i, rows := range groups {
		total += len(rows)
		if len(rows) == 0 || total > demoMaxRows {
			return false
		}
		indexes[i] = make(map[string]struct{}, len(rows))
		for _, row := range rows {
			if _, duplicate := indexes[i][row.ID]; duplicate || !demoUUID(row.ID) || !demoHex(row.Digest) {
				return false
			}
			indexes[i][row.ID] = struct{}{}
		}
	}
	// Each parent position is bound to its target group. Jobs may have
	// multiple channel parents, while every other edge has fixed arity.
	parentGroups := [][]int{nil, {0}, {1}, nil, {3}, {4, 1}, {3, 4}}
	for i, rows := range groups {
		for _, row := range rows {
			targets := parentGroups[i]
			if i == 3 {
				if len(row.Parents) == 0 || len(row.Parents) > len(m.Channels) ||
					len(canonicalJobInputSet(row.Parents)) != len(row.Parents) {
					return false
				}
				targets = make([]int, len(row.Parents))
			}
			if len(row.Parents) != len(targets) {
				return false
			}
			for j, parent := range row.Parents {
				if _, ok := indexes[targets[j]][parent]; !ok {
					return false
				}
			}
		}
	}
	jobsByRun := make(map[string]string, len(m.JobRuns))
	for _, run := range m.JobRuns {
		jobsByRun[run.ID] = run.Parents[0]
	}
	for _, usage := range m.AIUsageLogs {
		if jobsByRun[usage.Parents[1]] != usage.Parents[0] {
			return false
		}
	}
	return true
}

func demoCurrent(tx *gorm.DB) *gorm.DB {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"})
}

func lockDemoTenant(tx *gorm.DB, tenantID string) (models.Tenant, error) {
	var tenant models.Tenant
	err := demoCurrent(tx).Select("id", "settings").Where("id = ?", tenantID).Take(&tenant).Error
	if err == nil && tenant.ID != tenantID {
		err = gorm.ErrRecordNotFound
	}
	return tenant, err
}

func writeDemoSettings(tx *gorm.DB, tenantID string, settings map[string]json.RawMessage) error {
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	result := tx.Model(&models.Tenant{}).Where("id = ?", tenantID).Update("settings", string(data))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("demo settings update affected unexpected rows")
	}
	return nil
}

func demoRowIDs(rows []demoRow) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	slices.Sort(ids)
	return ids
}

// findDemoRows queries primary IDs before testing tenant equality. A child
// with a foreign tenant ID must never become an implicit cascade target.
func findDemoRows[T any](tx *gorm.DB, ids []string) ([]T, error) {
	slices.Sort(ids)
	rows := make([]T, 0, len(ids))
	for chunk := range slices.Chunk(ids, demoChunkSize) {
		var batch []T
		if err := demoCurrent(tx).Where("id IN ?", chunk).Order("id ASC").Find(&batch).Error; err != nil {
			return nil, err
		}
		rows = append(rows, batch...)
	}
	if len(rows) != len(ids) {
		return nil, errDemoConflict
	}
	return rows, nil
}

func makeDemoRows[T any](tx *gorm.DB, tenantID string, ids []string, project func(T) (demoRow, string, any, error)) ([]demoRow, error) {
	rows, err := findDemoRows[T](tx, ids)
	if err != nil {
		return nil, err
	}
	entries := make([]demoRow, 0, len(rows))
	for _, row := range rows {
		entry, tenant, value, err := project(row)
		if err != nil || tenant != tenantID {
			return nil, errDemoConflict
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, errDemoConflict
		}
		// Marshal sorts every object; UseNumber keeps integers and decimals
		// from being coerced through binary floating point.
		var canonical any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if err := decoder.Decode(&canonical); err != nil {
			return nil, errDemoConflict
		}
		canonicalBytes, err := json.Marshal(canonical)
		if err != nil {
			return nil, errDemoConflict
		}
		digest := sha256.Sum256(canonicalBytes)
		entry.Digest = hex.EncodeToString(digest[:])
		entries = append(entries, entry)
	}
	return entries, nil
}

func demoJSON(raw string) json.RawMessage {
	if raw == "" {
		return nil // SQL NULL read as an empty string by the model.
	}
	return json.RawMessage(raw)
}

func demoTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func demoChannel(row models.Channel) (demoRow, string, any, error) {
	if !row.IsDemoFixture || row.SyncRunID != nil || row.SyncLeaseUntil != nil || row.LastSyncStatus == "syncing" {
		return demoRow{}, "", nil, errDemoConflict
	}
	value := struct {
		ChannelType, Name, ExternalID, LastSyncStatus, LastSyncError string
		CredentialsEncrypted                                         []byte
		IsActive                                                     bool
		LastSyncAt                                                   *time.Time
		Metadata                                                     json.RawMessage
	}{row.ChannelType, row.Name, row.ExternalID, row.LastSyncStatus, row.LastSyncError,
		row.CredentialsEncrypted, row.IsActive, demoTime(row.LastSyncAt), demoJSON(row.Metadata)}
	return demoRow{ID: row.ID}, row.TenantID, value, nil
}

func demoConversation(row models.Conversation) (demoRow, string, any, error) {
	value := struct {
		ExternalConversationID, ExternalUserID, CustomerName string
		LastMessageAt                                        *time.Time
		MessageCount                                         int
		Metadata                                             json.RawMessage
	}{row.ExternalConversationID, row.ExternalUserID, row.CustomerName, demoTime(row.LastMessageAt),
		row.MessageCount, demoJSON(row.Metadata)}
	return demoRow{ID: row.ID, Parents: []string{row.ChannelID}}, row.TenantID, value, nil
}

func demoMessage(row models.Message) (demoRow, string, any, error) {
	var attachments []json.RawMessage
	if json.Unmarshal([]byte(row.Attachments), &attachments) != nil || attachments == nil || len(attachments) != 0 {
		return demoRow{}, "", nil, errDemoConflict
	}
	value := struct {
		ExternalMessageID, SenderType, SenderName, SenderExternalID, Content, ContentType string
		Attachments, RawData                                                              json.RawMessage
		SentAt                                                                            time.Time
	}{row.ExternalMessageID, row.SenderType, row.SenderName, row.SenderExternalID, row.Content, row.ContentType,
		demoJSON(row.Attachments), demoJSON(row.RawData), row.SentAt.UTC()}
	return demoRow{ID: row.ID, Parents: []string{row.ConversationID}}, row.TenantID, value, nil
}

func demoJob(row models.Job) (demoRow, string, any, error) {
	inputs, err := parseJobInputIDs([]byte(row.InputChannelIDs), false)
	value := struct {
		Name, Description, JobType, RulesContent, SkipConditions, AIProvider, AIModel string
		OutputsVersion, OutputSchedule, OutputCron, ScheduleType, ScheduleCron        string
		LastRunStatus                                                                 string
		InputChannelIDs, RulesConfig, Outputs                                         json.RawMessage
		OutputAt, LastRunAt                                                           *time.Time
		IsActive                                                                      bool
	}{row.Name, row.Description, row.JobType, row.RulesContent, row.SkipConditions, row.AIProvider, row.AIModel,
		row.OutputsVersion, row.OutputSchedule, row.OutputCron, row.ScheduleType, row.ScheduleCron, row.LastRunStatus,
		demoJSON(row.InputChannelIDs), demoJSON(row.RulesConfig), demoJSON(row.Outputs), demoTime(row.OutputAt),
		demoTime(row.LastRunAt), row.IsActive}
	return demoRow{ID: row.ID, Parents: inputs}, row.TenantID, value, err
}

func demoRun(row models.JobRun) (demoRow, string, any, error) {
	if row.Status == "running" {
		return demoRow{}, "", nil, errDemoConflict
	}
	value := struct {
		StartedAt     time.Time
		FinishedAt    *time.Time
		Status, Error string
		Summary       json.RawMessage
	}{row.StartedAt.UTC(), demoTime(row.FinishedAt), row.Status, row.ErrorMessage, demoJSON(row.Summary)}
	return demoRow{ID: row.ID, Parents: []string{row.JobID}}, row.TenantID, value, nil
}

func demoResult(row models.JobResult) (demoRow, string, any, error) {
	if row.AnalysisSnapshotID != nil || row.NotifiedAt != nil {
		return demoRow{}, "", nil, errDemoConflict
	}
	value := struct {
		ResultType, Severity, RuleName, Evidence, AIRawResponse string
		Confidence                                              *float64
		ConfidenceBasis                                         *string
		Detail                                                  json.RawMessage
	}{row.ResultType, row.Severity, row.RuleName, row.Evidence, row.AIRawResponse, row.Confidence,
		row.ConfidenceBasis, demoJSON(row.Detail)}
	return demoRow{ID: row.ID, Parents: []string{row.JobRunID, row.ConversationID}}, row.TenantID, value, nil
}

func demoUsage(row models.AIUsageLog) (demoRow, string, any, error) {
	value := struct {
		Provider, Model           string
		InputTokens, OutputTokens int
		CostUSD                   float64
	}{row.Provider, row.Model, row.InputTokens, row.OutputTokens, row.CostUSD}
	return demoRow{ID: row.ID, Parents: []string{row.JobID, row.JobRunID}}, row.TenantID, value, nil
}

type demoIDs struct {
	channels, conversations, messages, jobs, runs, results, usage []string
}

func (m *demoManifest) ids() demoIDs {
	return demoIDs{
		demoRowIDs(m.Channels), demoRowIDs(m.Conversations), demoRowIDs(m.Messages), demoRowIDs(m.Jobs),
		demoRowIDs(m.JobRuns), demoRowIDs(m.JobResults), demoRowIDs(m.AIUsageLogs),
	}
}

func readDemoRows(tx *gorm.DB, manifest *demoManifest, ids demoIDs) error {
	tenantID := manifest.TenantID
	var err error
	if manifest.Jobs, err = makeDemoRows(tx, tenantID, ids.jobs, demoJob); err != nil {
		return err
	}
	if manifest.Channels, err = makeDemoRows(tx, tenantID, ids.channels, demoChannel); err != nil {
		return err
	}
	if manifest.Conversations, err = makeDemoRows(tx, tenantID, ids.conversations, demoConversation); err != nil {
		return err
	}
	if manifest.JobRuns, err = makeDemoRows(tx, tenantID, ids.runs, demoRun); err != nil {
		return err
	}
	if manifest.Messages, err = makeDemoRows(tx, tenantID, ids.messages, demoMessage); err != nil {
		return err
	}
	if manifest.JobResults, err = makeDemoRows(tx, tenantID, ids.results, demoResult); err != nil {
		return err
	}
	manifest.AIUsageLogs, err = makeDemoRows(tx, tenantID, ids.usage, demoUsage)
	return err
}

func sameDemoRows(left, right []demoRow) bool {
	if len(left) != len(right) {
		return false
	}
	byID := make(map[string]demoRow, len(left))
	for _, row := range left {
		byID[row.ID] = row
	}
	for _, row := range right {
		initial, present := byID[row.ID]
		if !present || initial.Digest != row.Digest || !slices.Equal(initial.Parents, row.Parents) {
			return false
		}
	}
	return true
}

func checkDemoRows(tx *gorm.DB, manifest *demoManifest, ids demoIDs) error {
	var jobs []models.Job
	if err := demoCurrent(tx).Select("id", "tenant_id").Where("tenant_id = ?", manifest.TenantID).
		Order("id ASC").Limit(demoMaxRows + 1).Find(&jobs).Error; err != nil {
		return err
	}
	if len(jobs) > demoMaxRows {
		return errDemoConflict
	}
	for _, job := range jobs {
		if job.TenantID != manifest.TenantID || engine.JobRunActive(job.TenantID, job.ID) {
			return errDemoConflict
		}
	}
	current := demoManifest{TenantID: manifest.TenantID}
	if err := readDemoRows(tx, &current, ids); err != nil {
		return err
	}
	if !sameDemoRows(manifest.Channels, current.Channels) ||
		!sameDemoRows(manifest.Conversations, current.Conversations) ||
		!sameDemoRows(manifest.Messages, current.Messages) ||
		!sameDemoRows(manifest.Jobs, current.Jobs) ||
		!sameDemoRows(manifest.JobRuns, current.JobRuns) ||
		!sameDemoRows(manifest.JobResults, current.JobResults) ||
		!sameDemoRows(manifest.AIUsageLogs, current.AIUsageLogs) {
		return errDemoConflict
	}
	return checkDemoInbound(tx, manifest.TenantID, ids)
}

type demoEdge struct {
	model   any
	where   string
	values  []string
	allowed []string
}

// An existence query is sufficient once the owned rows and all their
// parent bindings were verified. Use current reads and check every matching
// parent regardless of the child's tenant.
func checkDemoEdge(tx *gorm.DB, edge demoEdge) error {
	for chunk := range slices.Chunk(edge.values, demoChunkSize) {
		query := demoCurrent(tx.Model(edge.model)).Select("id").Where(edge.where, chunk)
		if len(edge.allowed) != 0 {
			query = query.Where("id NOT IN ?", edge.allowed)
		}
		var found []struct{ ID string }
		if err := query.Limit(1).Find(&found).Error; err != nil {
			return err
		}
		if len(found) != 0 {
			return errDemoConflict
		}
	}
	return nil
}

func checkDemoInbound(tx *gorm.DB, tenantID string, ids demoIDs) error {
	for _, jobID := range ids.jobs {
		if err := engine.GuardWaitDataLineage(tx, tenantID, jobID, ""); err != nil {
			return err
		}
	}
	for _, channelID := range ids.channels {
		if err := engine.GuardWaitDataLineage(tx, tenantID, "", channelID); err != nil {
			return err
		}
	}
	edges := []demoEdge{
		{&models.Conversation{}, "channel_id IN ?", ids.channels, ids.conversations},
		{&models.Message{}, "conversation_id IN ?", ids.conversations, ids.messages},
		{&models.JobRun{}, "job_id IN ?", ids.jobs, ids.runs},
		{&models.JobResult{}, "job_run_id IN ?", ids.runs, ids.results},
		{&models.JobResult{}, "conversation_id IN ?", ids.conversations, ids.results},
		{&models.AIUsageLog{}, "job_id IN ?", ids.jobs, ids.usage},
		{&models.AIUsageLog{}, "job_run_id IN ?", ids.runs, ids.usage},
		{&models.AnalysisSnapshot{}, "job_run_id IN ?", ids.runs, nil},
		{&models.AnalysisSnapshot{}, "conversation_id IN ?", ids.conversations, nil},
		{&models.NotificationLog{}, "job_id IN ?", ids.jobs, nil},
		{&models.NotificationLog{}, "job_run_id IN ?", ids.runs, nil},
		{&models.NotificationDeliveryManifest{}, "job_id IN ?", ids.jobs, nil},
		{&models.NotificationDeliveryManifest{}, "job_run_id IN ?", ids.runs, nil},
		{&models.NotificationDeliveryReceipt{}, "job_id IN ?", ids.jobs, nil},
		{&models.NotificationDeliveryReceipt{}, "job_run_id IN ?", ids.runs, nil},
		{&models.InterventionCase{}, "job_id IN ?", ids.jobs, nil},
		{&models.InterventionCase{}, "run_id IN ?", ids.runs, nil},
		{&models.InterventionCase{}, "conversation_id IN ?", ids.conversations, nil},
		{&models.InterventionBudget{}, "job_id IN ?", ids.jobs, nil},
		{&models.InterventionAttempt{}, "job_id IN ?", ids.jobs, nil},
		{&models.InterventionAttempt{}, "run_id IN ?", ids.runs, nil},
		{&models.InterventionProposal{}, "run_id IN ?", ids.runs, nil},
		{&models.InterventionReceipt{}, "run_id IN ?", ids.runs, nil},
		{&models.InterventionExecutionGrant{}, "job_id IN ?", ids.jobs, nil},
		{&models.InterventionDataRevision{}, "job_id IN ?", ids.jobs, nil},
		{&models.InterventionDataRevision{}, "conversation_id IN ?", ids.conversations, nil},
		{&models.InterventionRerunRequest{}, "job_id IN ?", ids.jobs, nil},
		{&models.InterventionRerunRequest{}, "conversation_id IN ?", ids.conversations, nil},
		{&models.InterventionExecution{}, "job_id IN ?", ids.jobs, nil},
		{&models.InterventionExecution{}, "run_id IN ?", ids.runs, nil},
		{&models.InterventionExecution{}, "original_run_id IN ?", ids.runs, nil},
		{&models.InterventionExecution{}, "conversation_id IN ?", ids.conversations, nil},
	}
	for _, edge := range edges {
		if err := checkDemoEdge(tx, edge); err != nil {
			return err
		}
	}
	// Snapshot-bound intervention data is covered by the snapshot check
	// above. There are no snapshot IDs owned by a Coffee import.
	if err := checkDemoJSONEdge(tx, "jobs", "input_channel_ids", "channels", ids.channels, ids.jobs); err != nil {
		return err
	}
	return checkDemoJSONEdge(tx, "notification_delivery_manifests", "captured_result_ids", "job_results", ids.results, nil)
}

var demoSQLIdentifier = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func checkDemoJSONEdge(tx *gorm.DB, source, column, target string, ids, allowed []string) error {
	var encoding struct {
		Charset   string
		Collation string
	}
	err := tx.Raw(`SELECT CHARACTER_SET_NAME AS charset, COLLATION_NAME AS collation FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = 'id'`, target).Scan(&encoding).Error
	if err != nil {
		return err
	}
	if !demoSQLIdentifier.MatchString(encoding.Charset) || !demoSQLIdentifier.MatchString(encoding.Collation) {
		return errors.New("demo target ID collation unavailable")
	}
	// Legacy JSON arrays permit unconstrained text. Match their values as
	// the SQL consumers do, including IDs equivalent under the actual
	// native target collation, without widening the manifest delete IDs.
	join := fmt.Sprintf(`JOIN JSON_TABLE(
		CASE WHEN JSON_TYPE(src.%s) = 'STRING'
			AND JSON_VALID(JSON_UNQUOTE(src.%s)) THEN CAST(JSON_UNQUOTE(src.%s) AS JSON)
			ELSE src.%s END,
		'$[*]' COLUMNS (reference_id VARCHAR(512) PATH '$' NULL ON ERROR)) refs
		JOIN %s parent ON parent.id = (CONVERT(refs.reference_id USING %s) COLLATE %s)`,
		column, column, column, column, target, encoding.Charset, encoding.Collation)
	for chunk := range slices.Chunk(ids, demoChunkSize) {
		// Target parent rows were already locked by the reset. Lock the source
		// rows explicitly so the JSON table function is not a lock target.
		query := tx.Table(source+" AS src").Clauses(clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: "src"}}).
			Select("src.id").Joins(join).Where("parent.id IN ?", chunk)
		if len(allowed) != 0 {
			query = query.Where("src.id NOT IN ?", allowed)
		}
		var found []struct{ ID string }
		if err := query.Limit(1).Find(&found).Error; err != nil {
			return err
		}
		if len(found) != 0 {
			return errDemoConflict
		}
	}
	return nil
}

func deleteDemoRows(tx *gorm.DB, tenantID string, ids demoIDs) error {
	groups := []struct {
		model any
		ids   []string
	}{
		{&models.JobResult{}, ids.results}, {&models.AIUsageLog{}, ids.usage},
		{&models.Message{}, ids.messages}, {&models.JobRun{}, ids.runs},
		{&models.Conversation{}, ids.conversations}, {&models.Job{}, ids.jobs}, {&models.Channel{}, ids.channels},
	}
	for _, group := range groups {
		for chunk := range slices.Chunk(group.ids, demoChunkSize) {
			res := tx.Where("tenant_id = ? AND id IN ?", tenantID, chunk).Delete(group.model)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != int64(len(chunk)) {
				return errDemoConflict
			}
		}
	}
	return nil
}
