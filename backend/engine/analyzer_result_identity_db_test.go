package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/ai"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/aisettings"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	f05Model    = "gemini-2.5-flash"
	f05Input    = 1000
	f05Output   = 2000
	f05Cost     = 0.0053 // 1000*0.30 + 2000*2.50 USD per million tokens
	f05BadValue = "r168-invented-invalid-identity"
)

func f05Open(t *testing.T) {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	parsed, err := driver.ParseDSN(dsn)
	if err != nil || parsed.Net != "tcp" || parsed.Addr != "127.0.0.1:3306" ||
		parsed.DBName != "f05identity" || parsed.User != "f05worker" || parsed.Passwd == "" ||
		!parsed.ParseTime || parsed.Loc != time.UTC {
		t.Fatal("F05 requires the owned MySQL fixture")
	}
	db.Close()
	connection, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal("could not connect to owned F05 fixture")
	}
	db.DB = connection
	t.Cleanup(db.Close)
	var schema, version string
	if err := connection.Raw("SELECT DATABASE(), VERSION()").Row().Scan(&schema, &version); err != nil ||
		schema != "f05identity" || version != "8.0.46" {
		t.Fatal("F05 fixture identity differs from the owned schema or native image")
	}
	previousLog := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(previousLog) })
	if err := db.AutoMigrate(); err != nil {
		t.Fatal("could not migrate owned F05 fixture schema")
	}
}

type f05Member struct {
	id, messageID, text, review, summary string
	score                                int
}

type f05Writes struct{ evaluations, snapshots int }

type f05Case struct {
	t         *testing.T
	name      string
	job       models.Job
	members   []f05Member
	clock     time.Time
	seed      time.Time
	writes    map[string]*f05Writes
	calls     int
	responses int
	notify    int
}

func newF05Case(t *testing.T, name, jobType string, batch bool, count, batchSize int) *f05Case {
	t.Helper()
	f := &f05Case{t: t, name: name, clock: time.Date(2026, 11, 26, 10, 0, 0, 437000000, time.UTC),
		writes: make(map[string]*f05Writes)}
	f.seed = f.clock.Truncate(time.Second).Add(-24 * time.Hour)
	tenant, channel := pkg.NewUUID(), pkg.NewUUID()
	f.insert("INSERT INTO tenants (id, name, slug, settings, created_at, updated_at) VALUES (?, 'F05', ?, '{}', NOW(), NOW())", tenant, tenant)
	f.insert("INSERT INTO channels (id, tenant_id, channel_type, name, external_id, credentials_encrypted, is_active, metadata, created_at, updated_at) VALUES (?, ?, 'pancake', 'F05', ?, X'00', true, '{}', NOW(), NOW())", channel, tenant, channel)
	channels, _ := json.Marshal([]string{channel})
	jobID := pkg.NewUUID()
	f.insert(`INSERT INTO jobs (id, tenant_id, name, job_type, input_channel_ids, rules_content, rules_config, schedule_type, schedule_cron, is_active, outputs, output_schedule, last_run_at, created_at, updated_at) VALUES (?, ?, 'F05', ?, ?, 'Fixture rule', '[{"name":"Fixture rule"}]', 'manual', '', true, '[]', 'none', ?, NOW(), NOW())`,
		jobID, tenant, jobType, string(channels), f.seed)
	for key, value := range map[string]string{"ai_batch_mode": fmt.Sprint(batch), "ai_batch_size": fmt.Sprint(batchSize)} {
		f.insert("INSERT INTO app_settings (id, tenant_id, setting_key, value_plain, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())", pkg.NewUUID(), tenant, key, value)
	}
	for i := range count {
		member := f05Member{id: pkg.NewUUID(), messageID: pkg.NewUUID(), text: fmt.Sprintf("F05 source member %d.", i),
			review: fmt.Sprintf("F05 evaluation review %d.", i), summary: fmt.Sprintf("F05 evaluation summary %d.", i), score: 92 - 8*i}
		at := f.clock.Add(time.Duration(i-count) * time.Hour).Truncate(time.Second)
		f.insert("INSERT INTO conversations (id, tenant_id, channel_id, external_conversation_id, customer_name, last_message_at, message_count, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, 'F05', ?, 1, '{}', NOW(), NOW())", member.id, tenant, channel, member.id, at)
		f.insert("INSERT INTO messages (id, tenant_id, conversation_id, external_message_id, sender_type, sender_name, content, content_type, attachments, sent_at, created_at) VALUES (?, ?, ?, ?, 'customer', 'F05', ?, 'text', '[]', ?, NOW())", member.messageID, tenant, member.id, member.messageID, member.text, at)
		f.members = append(f.members, member)
	}
	f.require(db.DB.Where("id = ? AND tenant_id = ?", jobID, tenant).First(&f.job).Error == nil, "SETUP")
	f.require(f.job.LastRunAt != nil && f.job.LastRunAt.Equal(f.seed), "SETUP")
	oldClock, oldNotify := analyzerNow, sendJobNotifications
	analyzerNow = func() time.Time { return f.clock }
	sendJobNotifications = func(context.Context, models.Job, models.JobRun) error { f.notify++; return nil }
	t.Cleanup(func() { analyzerNow, sendJobNotifications = oldClock, oldNotify })
	f.observeCreates()
	return f
}

func (f *f05Case) require(ok bool, reason string) {
	f.t.Helper()
	if !ok {
		fmt.Printf("F05-DIAG %s %s\n", f.name, reason)
		f.t.Fatal("F05 fixture assertion failed")
	}
}

func (f *f05Case) insert(sql string, args ...any) {
	f.t.Helper()
	f.require(db.DB.Exec(sql, args...).Error == nil, "SETUP")
}

func (f *f05Case) observeCreates() {
	f.t.Helper()
	observe := func(tx *gorm.DB) {
		switch row := tx.Statement.Dest.(type) {
		case *models.JobResult:
			if row.TenantID == f.job.TenantID {
				f.writeCount(row.JobRunID).evaluations++
			}
		case *models.AnalysisSnapshot:
			if row.TenantID == f.job.TenantID {
				f.writeCount(row.JobRunID).snapshots++
			}
		}
	}
	callbacks := db.DB.Callback().Create()
	const hook = "f05_observe_scoped_publication"
	f.require(callbacks.Before("gorm:begin_transaction").Register(hook, observe) == nil, "SETUP")
	f.t.Cleanup(func() {
		f.require(callbacks.Remove(hook) == nil, "SETUP")
	})
}

func (f *f05Case) writeCount(runID string) *f05Writes {
	if f.writes[runID] == nil {
		f.writes[runID] = &f05Writes{}
	}
	return f.writes[runID]
}

type f05Response struct {
	members []f05Member
	value   string
	batch   bool
}

func (f *f05Case) provider(responses ...f05Response) *exProvider {
	request := func(batch bool, ids, transcripts []string) (ai.AIResponse, error) {
		f.require(f.calls < len(responses), "OUTBOUND_ORDER")
		want := responses[f.calls]
		f.calls++
		f.require(batch == want.batch && len(transcripts) == len(want.members), "OUTBOUND_ORDER")
		for i, member := range want.members {
			f.require(strings.Contains(transcripts[i], member.text) && (!batch || ids[i] == member.id), "OUTBOUND_ORDER")
		}
		f.responses++
		return ai.AIResponse{Content: want.value, Provider: "gemini", Model: f05Model, InputTokens: f05Input, OutputTokens: f05Output}, nil
	}
	return &exProvider{
		single: func(_ context.Context, _ string, transcript string) (ai.AIResponse, error) {
			return request(false, nil, []string{transcript})
		},
		batch: func(_ context.Context, _ string, items []ai.BatchItem) (ai.AIResponse, error) {
			ids, transcripts := make([]string, len(items)), make([]string, len(items))
			for i, item := range items {
				ids[i], transcripts[i] = item.ConversationID, item.Transcript
			}
			return request(true, ids, transcripts)
		},
	}
}

func f05Body(member f05Member, idFields, jobType string) string {
	if idFields != "" {
		idFields += ","
	}
	if jobType == "classification" {
		return fmt.Sprintf(`{%s"summary":%q,"tags":[]}`, idFields, member.summary)
	}
	return fmt.Sprintf(`{%s"verdict":"PASS","score":%d,"review":%q,"summary":%q,"violations":[]}`,
		idFields, member.score, member.review, member.summary)
}

func f05ID(member f05Member) string { return fmt.Sprintf(`"conversation_id":%q`, member.id) }

func (f *f05Case) body(member f05Member) string { return f05Body(member, f05ID(member), f.job.JobType) }

func (f *f05Case) batch(members []f05Member) string {
	bodies := make([]string, len(members))
	for i, member := range members {
		bodies[i] = f.body(member)
	}
	return "[" + strings.Join(bodies, ",") + "]"
}

func (f *f05Case) run(provider ai.AIProvider, cfg *config.Config) *models.JobRun {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var job models.Job
	f.require(db.DB.Where("id = ? AND tenant_id = ?", f.job.ID, f.job.TenantID).First(&job).Error == nil &&
		job.OutputSchedule == "none", "SETUP")
	var run *models.JobRun
	var err error
	if provider == nil {
		run, err = NewAnalyzer(cfg).RunJob(ctx, job)
	} else {
		run, err = NewAnalyzer(&config.Config{}).RunJobWithProvider(ctx, job, 0, provider)
	}
	f.require(err == nil && run != nil && run.TenantID == f.job.TenantID && run.JobID == f.job.ID, "PERSISTENCE")
	return run
}

func (f *f05Case) checkpoint(want time.Time) {
	f.t.Helper()
	var stored models.Job
	f.require(db.DB.Select("last_run_at").Where("id = ? AND tenant_id = ?", f.job.ID, f.job.TenantID).First(&stored).Error == nil &&
		stored.LastRunAt != nil && stored.LastRunAt.Equal(want), "CHECKPOINT")
}

type f05RunProof struct {
	runStatus              string
	mode, provider         string
	saved                  []f05Member
	inputBatches           [][]f05Member
	batchRejected, failed  int
	singleIdentityOptional bool
}

type f05Observed struct {
	responses, usage, evaluations, snapshots, rejectedWrites int
}

func (f *f05Case) prove(run *models.JobRun, want f05RunProof) f05Observed {
	f.t.Helper()
	var stored models.JobRun
	f.require(db.DB.Where("id = ? AND tenant_id = ? AND job_id = ?", run.ID, f.job.TenantID, f.job.ID).First(&stored).Error == nil &&
		stored.Status == want.runStatus && run.Status == stored.Status && stored.FinishedAt != nil, "PERSISTENCE")
	var summary struct {
		Analyzed  int              `json:"conversations_analyzed"`
		Errors    int              `json:"conversations_errors"`
		Execution executionReceipt `json:"source_execution"`
	}
	f.require(json.Unmarshal([]byte(stored.Summary), &summary) == nil, "PERSISTENCE")
	r := summary.Execution
	responses := len(want.inputBatches)
	f.require(r.Version == executionVersion && r.Scope == "analyzer_provider_interface_only" && r.ExecutionComplete &&
		!r.MetadataIncomplete && r.TenantID == f.job.TenantID && r.JobID == f.job.ID && r.RunID == run.ID &&
		r.CallsBegun == responses && r.ResponseReturned == responses && r.ErrorReturned == 0 &&
		len(r.Calls) == responses && r.ItemsSaved == len(want.saved) && r.ItemsPending == 0 &&
		summary.Analyzed == len(want.saved) && summary.Errors == want.failed, "PERSISTENCE")
	for i, members := range want.inputBatches {
		call := r.Calls[i]
		f.require(call.Method == want.mode && !call.MetadataIncomplete && len(call.MemberIDs) == len(members), "OUTBOUND_ORDER")
		for j, member := range members {
			f.require(call.MemberIDs[j] == member.id, "OUTBOUND_ORDER")
		}
	}
	if want.mode == "BATCH" {
		f.require(r.Parsing["REJECTED"] == want.batchRejected && r.Parsing["ACCEPTED"] == responses-want.batchRejected &&
			r.ItemsNotPublished == want.failed && r.ItemsSaveFailed == 0, "UNEXPECTED_PUBLICATION")
	} else {
		f.require(r.Parsing["NOT_SEPARATELY_OBSERVABLE"] == responses && r.ItemsNotPublished == 0 &&
			r.ItemsSaveFailed == want.failed, "UNEXPECTED_PUBLICATION")
	}
	var usage []models.AIUsageLog
	f.require(db.DB.Where("job_run_id = ?", run.ID).Find(&usage).Error == nil && len(usage) == responses &&
		r.UsageWrites["WRITE_SUCCEEDED"] == responses && r.UsageObservation.Responses == int64(responses), "USAGE_LEDGER")
	for _, row := range usage {
		f.require(row.TenantID == f.job.TenantID && row.JobID == f.job.ID && row.JobRunID == run.ID &&
			row.Provider == want.provider && row.Model == f05Model && row.InputTokens == f05Input &&
			row.OutputTokens == f05Output && math.Abs(row.CostUSD-f05Cost) < 1e-8, "USAGE_LEDGER")
	}
	if responses > 0 {
		u := r.UsageObservation
		f.require(u.TokensComplete && u.CostComplete && u.Priced == int64(responses) &&
			u.InputTokens != nil && *u.InputTokens == f05Input*int64(responses) && u.OutputTokens != nil && *u.OutputTokens == f05Output*int64(responses) &&
			u.LocalEstimate != nil && math.Abs(*u.LocalEstimate-f05Cost*float64(responses)) < 1e-8, "USAGE_LEDGER")
	}
	var rows []models.JobResult
	var snapshots []models.AnalysisSnapshot
	f.require(db.DB.Where("job_run_id = ?", run.ID).Find(&rows).Error == nil &&
		db.DB.Where("job_run_id = ?", run.ID).Find(&snapshots).Error == nil, "PERSISTENCE")
	writes := f.writeCount(run.ID)
	f.require(len(rows) == len(want.saved) && len(snapshots) == len(want.saved) &&
		writes.evaluations == len(want.saved) && writes.snapshots == len(want.saved), "UNEXPECTED_PUBLICATION")
	f.checkMembers(run.ID, rows, snapshots, want.saved, want.singleIdentityOptional)
	f.require(f.notify == 0, "NOTIFICATION")
	return f05Observed{responses: r.ResponseReturned, usage: len(usage), evaluations: len(rows), snapshots: len(snapshots),
		rejectedWrites: writes.evaluations + writes.snapshots - 2*len(want.saved)}
}

func f05SHA(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (f *f05Case) checkMembers(runID string, rows []models.JobResult, snapshots []models.AnalysisSnapshot, members []f05Member, optional bool) {
	f.t.Helper()
	seenDigest := make(map[string]bool)
	for _, member := range members {
		index := slices.IndexFunc(rows, func(row models.JobResult) bool { return row.ConversationID == member.id })
		pos := slices.IndexFunc(snapshots, func(snap models.AnalysisSnapshot) bool { return snap.ConversationID == member.id })
		f.require(index >= 0 && pos >= 0, "CONTENT_BINDING")
		row, snapshot := rows[index], snapshots[pos]
		var manifest snapshotManifest
		f.require(row.TenantID == f.job.TenantID && row.JobRunID == runID && row.ResultType == "conversation_evaluation" &&
			row.AnalysisSnapshotID != nil && *row.AnalysisSnapshotID == snapshot.ID && row.NotifiedAt == nil &&
			snapshot.TenantID == f.job.TenantID && snapshot.JobRunID == runID && snapshot.MessageCount == 1 &&
			snapshot.Digest == f05SHA(snapshot.Manifest) && !seenDigest[snapshot.Digest] &&
			json.Unmarshal([]byte(snapshot.Manifest), &manifest) == nil && manifest.ConversationID == member.id &&
			manifest.TenantID == f.job.TenantID && len(manifest.Messages) == 1 && manifest.Messages[0].MessageID == member.messageID &&
			manifest.Messages[0].ContentSHA256 == f05SHA(member.text), "CONTENT_BINDING")
		seenDigest[snapshot.Digest] = true
		var detail struct {
			Score   int    `json:"score"`
			Review  string `json:"review"`
			Summary string `json:"summary"`
		}
		var raw struct {
			ID         *string `json:"conversation_id"`
			Score      int     `json:"score"`
			Review     string  `json:"review"`
			Summary    string  `json:"summary"`
			Tags       *[]any  `json:"tags"`
			Violations *[]any  `json:"violations"`
		}
		f.require(json.Unmarshal([]byte(row.Detail), &detail) == nil && json.Unmarshal([]byte(row.AIRawResponse), &raw) == nil &&
			detail.Summary == member.summary && raw.Summary == member.summary &&
			((optional && raw.ID == nil) || (raw.ID != nil && *raw.ID == member.id)), "CONTENT_BINDING")
		if f.job.JobType == "classification" {
			f.require(row.Severity == "SKIP" && raw.Tags != nil && len(*raw.Tags) == 0, "CONTENT_BINDING")
		} else {
			f.require(row.Severity == "PASS" && row.Evidence == member.review && detail.Score == member.score && detail.Review == member.review &&
				raw.Score == member.score && raw.Review == member.review && raw.Violations != nil && len(*raw.Violations) == 0, "CONTENT_BINDING")
		}
	}
}

func (f *f05Case) report(observed f05Observed, requests int) {
	f.t.Helper()
	f.require(f.calls == observed.responses && f.responses == observed.responses && f.notify == 0, "EFFECT_COUNT")
	fmt.Printf("F05-CASE %s %d %d %d %d %d %d %d\n", f.name, observed.responses, observed.usage,
		observed.evaluations, observed.snapshots, observed.rejectedWrites, requests, f.notify)
}

func f05Witness(t *testing.T, names ...string) {
	t.Helper()
	if !t.Failed() {
		for _, name := range names {
			fmt.Println("F05-WITNESS", name)
		}
	}
}

func TestCR7F05StoredBatchResultIdentity(t *testing.T) {
	f05Open(t)
	for _, tc := range []struct{ name, jobType string }{
		{"distinct_pass_details", "qc_analysis"}, {"classification_empty_tags", "classification"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newF05Case(t, tc.name, tc.jobType, true, 2, 2)
			provider := f.provider(f05Response{members: f.members, value: f.batch(f.members), batch: true})
			run := f.run(provider, nil)
			observed := f.prove(run, f05RunProof{runStatus: "success", mode: "BATCH", provider: "gemini",
				saved: f.members, inputBatches: [][]f05Member{f.members}})
			f.checkpoint(f.clock.Truncate(time.Second))
			f.report(observed, 0)
		})
	}
	f05Witness(t, "outbound_order_and_distinct_linked_fields", "empty_tags_skip_and_zero_tag_rows")
}

func f05RejectedBatch(f *f05Case) string {
	a, b := f.members[0], f.members[1]
	first, second := f.body(a), f.body(b)
	withSecond := func(fields string) string {
		return "[" + first + "," + f05Body(b, fields, f.job.JobType) + "]"
	}
	switch f.name {
	case "missing_id":
		return withSecond("")
	case "null_id":
		return withSecond(`"conversation_id":null`)
	case "empty_id":
		return withSecond(`"conversation_id":""`)
	case "numeric_id":
		return withSecond(`"conversation_id":1`)
	case "duplicate_literal_key":
		return withSecond(f05ID(b) + "," + f05ID(b))
	case "duplicate_escaped_key":
		return withSecond(f05ID(b) + fmt.Sprintf(`,"conversation_\u0069d":%q`, b.id))
	case "case_alias_key":
		return withSecond(fmt.Sprintf(`"Conversation_ID":%q`, b.id))
	case "duplicate_member_id":
		return withSecond(f05ID(a))
	case "unexpected_id":
		return withSecond(fmt.Sprintf(`"conversation_id":%q`, f05BadValue))
	case "extra_item":
		return "[" + first + "," + second + "," + second + "]"
	case "missing_item":
		return "[" + first + "]"
	case "reordered_items":
		return "[" + second + "," + first + "]"
	case "non_object_item":
		return "[" + first + ",[]]"
	case "invalid_json":
		return "[" + first + ","
	default:
		f.require(false, "SETUP")
		return ""
	}
}

func TestCR7F05BatchRejectsUnboundWholeResponse(t *testing.T) {
	f05Open(t)
	for _, name := range []string{
		"missing_id", "null_id", "empty_id", "numeric_id", "duplicate_literal_key", "duplicate_escaped_key", "case_alias_key",
		"duplicate_member_id", "unexpected_id", "extra_item", "missing_item", "reordered_items", "non_object_item", "invalid_json",
	} {
		t.Run(name, func(t *testing.T) {
			f := newF05Case(t, name, "qc_analysis", true, 2, 2)
			provider := f.provider(f05Response{members: f.members, value: f05RejectedBatch(f), batch: true})
			run := f.run(provider, nil)
			observed := f.prove(run, f05RunProof{runStatus: "error", mode: "BATCH", provider: "gemini",
				inputBatches: [][]f05Member{f.members}, batchRejected: 1, failed: 2})
			f.checkpoint(f.seed)
			f.report(observed, 0)
		})
	}
	f05Witness(t, "late_identity_rejects_before_any_publication", "durable_usage_actual_tokens_cost_and_attribution")
}

func TestCR7F05RejectedMembersStayEligible(t *testing.T) {
	f05Open(t)
	f := newF05Case(t, "retry_eligible", "qc_analysis", true, 4, 2)
	var waits []time.Duration
	oldSleep := batchBackoffSleep
	batchBackoffSleep = func(ctx context.Context, delay time.Duration) {
		f.require(ctx.Err() == nil, "BACKOFF")
		waits = append(waits, delay)
	}
	t.Cleanup(func() { batchBackoffSleep = oldSleep })
	first, retry := f.members[:2], f.members[2:]
	lateMissing := "[" + f.body(retry[0]) + "," + f05Body(retry[1], "", f.job.JobType) + "]"
	provider := f.provider(
		f05Response{members: first, value: f.batch(first), batch: true},
		f05Response{members: retry, value: lateMissing, batch: true},
		f05Response{members: retry, value: f.batch(retry), batch: true},
	)
	partial := f.run(provider, nil)
	firstProof := f05RunProof{runStatus: "partial", mode: "BATCH", provider: "gemini", saved: first,
		inputBatches: [][]f05Member{first, retry}, batchRejected: 1, failed: 2}
	partialCounts := f.prove(partial, firstProof)
	f.require(f.calls == 2, "RETRY")
	f.checkpoint(f.seed)
	before := f.publishedIdentity(partial.ID)

	f.clock = f.clock.Add(time.Hour)
	recovered := f.run(provider, nil)
	retryCounts := f.prove(recovered, f05RunProof{runStatus: "success", mode: "BATCH", provider: "gemini", saved: retry,
		inputBatches: [][]f05Member{retry}})
	f.checkpoint(f.clock.Truncate(time.Second))
	f.require(f.calls == 3, "RETRY")

	f.clock = f.clock.Add(time.Hour)
	noWork := f.run(provider, nil)
	empty := f.prove(noWork, f05RunProof{runStatus: "success", mode: "BATCH", provider: "gemini"})
	f.require(f.calls == 3 && recovered.ID != partial.ID && noWork.ID != recovered.ID &&
		slices.Equal(before, f.publishedIdentity(partial.ID)), "RETRY")
	f.prove(partial, firstProof)
	f.require(slices.Equal(waits, []time.Duration{2 * time.Second}), "BACKOFF")
	f.report(f05Observed{responses: partialCounts.responses + retryCounts.responses + empty.responses,
		usage: partialCounts.usage + retryCounts.usage + empty.usage, evaluations: partialCounts.evaluations + retryCounts.evaluations + empty.evaluations,
		snapshots:      partialCounts.snapshots + retryCounts.snapshots + empty.snapshots,
		rejectedWrites: partialCounts.rejectedWrites + retryCounts.rejectedWrites + empty.rejectedWrites}, 0)
	f05Witness(t, "partial_then_exact_retry_and_no_work", "checkpoint_and_backoff_preserved")
}

type f05PublishedIdentity struct {
	ID     string
	Digest string
}

func (f *f05Case) publishedIdentity(runID string) []f05PublishedIdentity {
	f.t.Helper()
	var rows []f05PublishedIdentity
	f.require(db.DB.Table("job_results AS result").Select("result.id, snapshot.digest").
		Joins("JOIN analysis_snapshots AS snapshot ON snapshot.id = result.analysis_snapshot_id").
		Where("result.tenant_id = ? AND result.job_run_id = ?", f.job.TenantID, runID).
		Order("result.id").Find(&rows).Error == nil && len(rows) == 2, "RETRY")
	return rows
}

func TestCR7F05SingleAndSingletonIdentity(t *testing.T) {
	f05Open(t)
	for _, tc := range []struct {
		name, identity      string
		batch, array, valid bool
	}{
		{"single_missing", "missing", false, false, true},
		{"single_matching", "matching", false, false, true},
		{"single_mismatch", "wrong", false, false, false},
		{"single_null", "null", false, false, false},
		{"single_duplicate", "duplicate", false, false, false},
		{"batch_object_missing", "missing", true, false, true},
		{"batch_array_missing", "missing", true, true, true},
		{"batch_array_matching", "matching", true, true, true},
		{"batch_null", "null", true, true, false},
		{"batch_duplicate", "duplicate", true, true, false},
		{"batch_extra", "matching", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newF05Case(t, tc.name, "qc_analysis", tc.batch, 1, 2)
			member := f.members[0]
			ids := map[string]string{"missing": "", "matching": f05ID(member), "wrong": fmt.Sprintf(`"conversation_id":%q`, f05BadValue),
				"null": `"conversation_id":null`, "duplicate": f05ID(member) + "," + f05ID(member)}
			body := f05Body(member, ids[tc.identity], f.job.JobType)
			if tc.name == "batch_extra" {
				body += "," + body
			}
			if tc.array {
				body = "[" + body + "]"
			}
			provider := f.provider(f05Response{members: f.members, value: body, batch: tc.batch})
			want := f05RunProof{runStatus: "success", mode: "SINGLE", provider: "gemini", saved: f.members,
				inputBatches: [][]f05Member{f.members}, singleIdentityOptional: tc.identity == "missing"}
			if tc.batch {
				want.mode = "BATCH"
			}
			checkpoint := f.clock.Truncate(time.Second)
			if !tc.valid {
				want.runStatus, want.failed, want.saved = "error", 1, nil
				if tc.batch {
					want.batchRejected = 1
				}
				checkpoint = f.seed
			}
			run := f.run(provider, nil)
			observed := f.prove(run, want)
			f.checkpoint(checkpoint)
			f.report(observed, 0)
		})
	}
	f05Witness(t, "single_and_singleton_accounting_preserved")
}

type f05BoundRequest struct {
	members    []f05Member
	credential string
	content    string
}

type f05Sink struct {
	mu       sync.Mutex
	host     string
	current  *f05BoundRequest
	requests int
	returned int
	invalid  int
}

func (s *f05Sink) serve(w http.ResponseWriter, req *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests++
	var body struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	want := s.current
	decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, 64<<10))
	var trailing json.RawMessage
	if want == nil || req.Method != http.MethodPost || req.URL.RequestURI() != "/f05-model/v1/chat/completions" ||
		req.TLS != nil || req.Host != s.host || req.Header.Get("Authorization") != "Bearer "+want.credential ||
		decoder.Decode(&body) != nil || decoder.Decode(&trailing) != io.EOF || body.Model != f05Model ||
		len(body.Messages) != 2 || body.Messages[0].Role != "system" || body.Messages[1].Role != "user" ||
		!f05OrderedTranscript(body.Messages[1].Content, want.members) {
		s.invalid++
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if json.NewEncoder(w).Encode(map[string]any{
		"model":   "r168-invented-echo-model",
		"usage":   map[string]int{"prompt_tokens": f05Input, "completion_tokens": f05Output},
		"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": want.content}, "finish_reason": "stop"}},
	}) != nil {
		s.invalid++
		return
	}
	s.returned++
}

func f05OrderedTranscript(transcript string, members []f05Member) bool {
	segments := strings.Split(transcript, "=== CUỘC HỘI THOẠI ")
	if len(segments) != len(members)+1 || segments[0] != "" {
		return false
	}
	for i, member := range members {
		part := segments[i+1]
		if !strings.HasPrefix(part, fmt.Sprintf("%d (ID: %s) ===\n", i+1, member.id)) || !strings.Contains(part, member.text) {
			return false
		}
	}
	return true
}

func TestCR7F05BoundProviderBatchApplication(t *testing.T) {
	f05Open(t)
	sink := &f05Sink{}
	server := httptest.NewServer(http.HandlerFunc(sink.serve))
	t.Cleanup(server.Close)
	host, ok := server.Listener.Addr().(*net.TCPAddr)
	if !ok || !host.IP.IsLoopback() {
		t.Fatal("F05 SDK test must use loopback")
	}
	sink.mu.Lock()
	sink.host = host.String()
	sink.mu.Unlock()
	for _, tc := range []struct {
		name  string
		valid bool
	}{
		{"valid_ordered", true}, {"invalid_late_identity", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newF05Case(t, tc.name, "qc_analysis", false, 2, 1)
			key := "fixture-f05-" + pkg.NewUUID()
			encryption := strings.ReplaceAll(pkg.NewUUID(), "-", "")
			base := server.URL + "/f05-model/v1"
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			saved, err := aisettings.Save(ctx, db.DB, f.job.TenantID, encryption, aisettings.Input{
				Provider: "openai", APIKey: key, BaseURL: &base, Model: f05Model, BatchMode: "true", BatchSize: "2",
			})
			f.require(err == nil && saved.EffectiveBaseURL == base && saved.Model == f05Model &&
				saved.KeyState == aisettings.KeyReady && saved.Revision != "", "SETUP")
			committed, err := aisettings.Read(ctx, db.DB, f.job.TenantID, encryption)
			f.require(err == nil && committed.Tenant == f.job.TenantID && committed.Provider == "openai" &&
				committed.EffectiveBaseURL == base && committed.Model == f05Model && committed.Revision == saved.Revision &&
				committed.KeyState == aisettings.KeyReady && committed.BatchMode && committed.BatchSize == 2, "SETUP")
			content := f.batch(f.members)
			want := f05RunProof{runStatus: "success", mode: "BATCH", provider: "openai", saved: f.members,
				inputBatches: [][]f05Member{f.members}}
			checkpoint := f.clock.Truncate(time.Second)
			if !tc.valid {
				content = "[" + f.body(f.members[0]) + "," + f05Body(f.members[1], fmt.Sprintf(`"conversation_id":%q`, f05BadValue), f.job.JobType) + "]"
				want.runStatus, want.failed, want.batchRejected, want.saved = "error", 2, 1, nil
				checkpoint = f.seed
			}
			sink.mu.Lock()
			beforeRequests, beforeResponses := sink.requests, sink.returned
			sink.current = &f05BoundRequest{members: f.members, credential: key, content: content}
			sink.mu.Unlock()
			run := f.run(nil, &config.Config{EncryptionKey: encryption, AIMaxTokens: 64})
			sink.mu.Lock()
			sink.current = nil
			f.calls, f.responses = sink.requests-beforeRequests, sink.returned-beforeResponses
			invalid := sink.invalid
			sink.mu.Unlock()
			f.require(f.calls == 1 && f.responses == 1 && invalid == 0, "LOOPBACK_SCOPE")
			observed := f.prove(run, want)
			f.checkpoint(checkpoint)
			f.report(observed, f.calls)
		})
	}
	sink.mu.Lock()
	requests, returned, invalid := sink.requests, sink.returned, sink.invalid
	sink.mu.Unlock()
	if requests != 2 || returned != 2 || invalid != 0 {
		t.Fatal("F05 bound SDK request budget differs from the fixture matrix")
	}
	fmt.Printf("F05-SINK 1 1 %d\n", requests)
	f05Witness(t, "bound_sdk_destination_credential_and_order")
}
