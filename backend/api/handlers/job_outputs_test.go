package handlers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api/middleware"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const r161HTTPToken = "invented-http-job-token"
const r161HTTPPassword = "invented-http-job-password"

type r161JobResponse struct {
	ID      string `json:"id"`
	Outputs string `json:"outputs"`
	Version string `json:"outputs_version"`
}

func TestR161JobOutputHTTP(t *testing.T) {
	f := setupJobDispatchFixture(t)
	quiet := db.DB.Session(&gorm.Session{Logger: logger.Discard})
	channel := models.Channel{ID: pkg.NewUUID(), TenantID: f.tenantID, Name: "Synthetic input",
		ChannelType: "facebook", ExternalID: "r161-synthetic-input", CredentialsEncrypted: []byte{0}, Metadata: "{}"}
	if err := quiet.Create(&channel).Error; err != nil {
		t.Fatal("could not seed job input channel")
	}
	t.Cleanup(func() { quiet.Delete(&channel) })
	middleware.SetJWTSecret("invented-r161-jwt-fixture")
	t.Cleanup(func() { middleware.SetJWTSecret("") })
	tokens := make(map[bool]string)
	for write, permission := range map[bool]string{false: "r", true: "rw"} {
		user := models.User{ID: pkg.NewUUID(), Name: "R161 HTTP actor", PasswordHash: "invented"}
		user.Email = user.ID + "@example.invalid"
		if quiet.Create(&user).Error != nil {
			t.Fatal("could not create HTTP actor")
		}
		t.Cleanup(func() {
			quiet.Where("user_id = ?", user.ID).Delete(&models.UserTenant{})
			quiet.Delete(&user)
		})
		for _, tenantID := range []string{f.tenantID, f.otherTenantID} {
			member := models.UserTenant{UserID: user.ID, TenantID: tenantID, Role: "member", Permissions: `{"jobs":"` + permission + `"}`}
			if quiet.Create(&member).Error != nil {
				t.Fatal("could not create HTTP actor permissions")
			}
		}
		var err error
		tokens[write], err = middleware.GenerateAccessToken(user.ID, user.Email, false)
		if err != nil {
			t.Fatal("could not issue synthetic HTTP actor token")
		}
	}
	router := gin.New()
	tenant := router.Group("/tenants/:tenantId", middleware.JWTAuth(), middleware.TenantContext())
	tenant.GET("/jobs", middleware.RequirePermission("jobs", "r"), ListJobs)
	tenant.GET("/jobs/:jobId", middleware.RequirePermission("jobs", "r"), GetJob)
	tenant.POST("/jobs", middleware.RequirePermission("jobs", "w"), CreateJob)
	tenant.PUT("/jobs/:jobId", middleware.RequirePermission("jobs", "w"), UpdateJob)
	tenant.GET("/jobs/:jobId/runs", middleware.RequirePermission("jobs", "r"), ListJobRuns)
	tenant.POST("/test-output", middleware.RequirePermission("jobs", "w"), TestOutput)

	jobsURL := "/tenants/" + f.tenantID + "/jobs"
	jobURL := jobsURL + "/" + f.jobID
	old := `[{"type":"telegram","chat_id":"123","bot_token":"` + r161HTTPToken + `","other":{"extra":"invented-http-hidden"}},{"type":"email","smtp_host":"smtp.invalid","smtp_port":25,"smtp_user":"svc","smtp_pass":"` + r161HTTPPassword + `","from":"sender@example.invalid","to":"recipient@example.invalid"}]`
	wrapped, _ := json.Marshal(old)
	if quiet.Model(&models.Job{}).Where("id = ?", f.jobID).Update("outputs", string(wrapped)).Error != nil {
		t.Fatal("could not seed legacy output options")
	}
	t.Cleanup(func() { quiet.Where("tenant_id = ? AND id <> ?", f.tenantID, f.jobID).Delete(&models.Job{}) })

	call := func(method, path string, body any, writer bool) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tokens[writer])
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	check := func(rec *httptest.ResponseRecorder, code int) {
		t.Helper()
		if rec.Code != code {
			t.Fatalf("HTTP status = %d, expected %d", rec.Code, code)
		}
		for _, marker := range []string{r161HTTPToken, r161HTTPPassword, "invented-http-hidden", "bot_token", "smtp_pass"} {
			if strings.Contains(rec.Body.String(), marker) {
				t.Fatal("HTTP response contains data excluded by the output contract")
			}
		}
	}
	load := func() (r161JobResponse, []map[string]any) {
		t.Helper()
		rec := call(http.MethodGet, jobURL, nil, false)
		check(rec, http.StatusOK)
		var job r161JobResponse
		var entries []map[string]any
		if json.Unmarshal(rec.Body.Bytes(), &job) != nil || json.Unmarshal([]byte(job.Outputs), &entries) != nil {
			t.Fatal("could not parse public job response")
		}
		return job, entries
	}
	loadInternal := func() models.Job {
		t.Helper()
		var job models.Job
		if quiet.Where("id = ?", f.jobID).Take(&job).Error != nil {
			t.Fatal("could not read internal configuration")
		}
		return job
	}
	for _, writer := range []bool{false, true} {
		check(call(http.MethodGet, jobsURL, nil, writer), http.StatusOK)
		check(call(http.MethodGet, jobURL, nil, writer), http.StatusOK)
		check(call(http.MethodGet, jobURL+"/runs", nil, writer), http.StatusOK)
	}
	before, entries := load()
	if before.Version != "legacy" || len(entries) != 2 || entries[0]["secret_configured"] != true || entries[1]["secret_configured"] != true {
		t.Fatal("legacy projection missing markers or version")
	}
	if before.ID != f.jobID {
		t.Fatal("wrong job projected")
	}
	check(call(http.MethodPut, jobURL, map[string]any{"name": "Denied rename"}, false), http.StatusForbidden)
	previous := loadInternal()
	check(call(http.MethodPut, jobURL, map[string]any{"name": "Retained outputs"}, true), http.StatusOK)
	if got := loadInternal(); got.Name != "Retained outputs" || got.Outputs != previous.Outputs || got.OutputsVersion != previous.OutputsVersion {
		t.Fatal("unrelated edit changed output bytes or version")
	}
	check(call(http.MethodPut, "/tenants/"+f.otherTenantID+"/jobs/"+f.jobID, map[string]any{"outputs": entries, "outputs_version": before.Version}, true), http.StatusNotFound)
	check(call(http.MethodPut, jobURL, map[string]any{"outputs": entries}, true), http.StatusConflict)
	for _, entry := range entries {
		delete(entry, "secret_configured")
		entry["secret_action"] = "keep"
	}
	reordered := []map[string]any{entries[1], entries[0]}
	check(call(http.MethodPut, jobURL, map[string]any{"outputs": reordered, "outputs_version": before.Version}, true), http.StatusOK)
	after, actual := load()
	if after.Version == before.Version || actual[0]["id"] != entries[1]["id"] || actual[1]["id"] != entries[0]["id"] {
		t.Fatal("misbound reorder or version did not advance")
	}

	edited := loadInternal()
	if !strings.Contains(edited.Outputs, r161HTTPToken) || !strings.Contains(edited.Outputs, r161HTTPPassword) {
		t.Fatal("reorder lost a stored credential")
	}
	entries[0]["chat_id"] = "changed"
	check(call(http.MethodPut, jobURL, map[string]any{"outputs": reordered, "outputs_version": after.Version, "name": "Must roll back"}, true), http.StatusBadRequest)
	entries[0]["chat_id"] = "123"
	if got := loadInternal(); got.Name != edited.Name || got.Outputs != edited.Outputs || got.OutputsVersion != edited.OutputsVersion {
		t.Fatal("invalid mixed edit mutated the persisted row")
	}

	request := map[string]any{"outputs": reordered, "outputs_version": after.Version}
	result := make(chan *httptest.ResponseRecorder, 2)
	for i := 0; i < 2; i++ {
		go func() { result <- call(http.MethodPut, jobURL, request, true) }()
	}
	counts := map[int]int{}
	for i := 0; i < 2; i++ {
		rec := <-result
		counts[rec.Code]++
		check(rec, rec.Code)
	}
	if counts[http.StatusOK] != 1 || counts[http.StatusConflict] != 1 {
		t.Fatalf("concurrent edit status counts = %v", counts)
	}
	check(call(http.MethodPost, "/tenants/"+f.tenantID+"/test-output", map[string]any{"type": "telegram", "bot_token": []string{r161HTTPToken}}, true), http.StatusBadRequest)

	// Record interpolated SQL logs during the production create/update paths.
	var logs bytes.Buffer
	originalDB := db.DB
	db.DB = originalDB.Session(&gorm.Session{Logger: logger.New(log.New(&logs, "", 0), logger.Config{LogLevel: logger.Info, SlowThreshold: time.Second})})
	defer func() { db.DB = originalDB }()
	create := map[string]any{"name": "Protected output", "job_type": "qc_analysis", "input_channel_ids": []string{channel.ID}, "output_schedule": "none", "schedule_type": "manual",
		"outputs": json.RawMessage(old)}
	created := call(http.MethodPost, jobsURL, create, true)
	check(created, http.StatusCreated)
	var createdJob r161JobResponse
	if json.Unmarshal(created.Body.Bytes(), &createdJob) != nil || createdJob.Version == "" || createdJob.Version == "legacy" {
		t.Fatal("create response did not assign an output version")
	}
	var createdOutputs []map[string]any
	if json.Unmarshal([]byte(createdJob.Outputs), &createdOutputs) != nil || len(createdOutputs) != 2 {
		t.Fatal("create response lacks public outputs")
	}
	change := map[string]any{"id": createdOutputs[0]["id"], "type": "telegram", "chat_id": "123", "secret_action": "replace", "bot_token": r161HTTPToken}
	check(call(http.MethodPut, jobsURL+"/"+createdJob.ID, map[string]any{"name": strings.Repeat("x", 256), "outputs_version": createdJob.Version, "outputs": []map[string]any{change}}, true), http.StatusInternalServerError)
	var storedBeforeReplacement models.Job
	if quiet.Where("id = ?", createdJob.ID).Take(&storedBeforeReplacement).Error != nil || storedBeforeReplacement.OutputsVersion != createdJob.Version {
		t.Fatal("failed SQL statement changed the output version")
	}
	both := map[string]any{"outputs_version": createdJob.Version, "outputs": []map[string]any{change}, "input_channel_ids": []string{"absent-synthetic-input"}}
	check(call(http.MethodPut, jobsURL+"/"+createdJob.ID, both, true), http.StatusConflict)
	var unchanged models.Job
	if quiet.Where("id = ?", createdJob.ID).Take(&unchanged).Error != nil || unchanged.OutputsVersion != createdJob.Version || unchanged.InputChannelIDs != storedBeforeReplacement.InputChannelIDs {
		t.Fatal("unavailable input changed the output version or input")
	}
	both["input_channel_ids"] = []string{channel.ID}
	check(call(http.MethodPut, jobsURL+"/"+createdJob.ID, both, true), http.StatusOK)
	if strings.Contains(logs.String(), r161HTTPToken) || strings.Contains(logs.String(), r161HTTPPassword) {
		t.Fatal("database logger received a plaintext output credential")
	}
	createdOutputs[0]["secret_action"] = "keep"
	// A real ID from another job fails under the current job's valid version.
	current, _ := load()
	check(call(http.MethodPut, jobURL, map[string]any{"outputs_version": current.Version, "outputs": createdOutputs[:1]}, true), http.StatusConflict)
	corrupt, _ := json.Marshal("invented-http-hidden")
	if quiet.Model(&models.Job{}).Where("id = ?", f.jobID).Update("outputs", string(corrupt)).Error != nil {
		t.Fatal("could not seed malformed output shape")
	}
	check(call(http.MethodGet, jobURL, nil, false), http.StatusInternalServerError)
	check(call(http.MethodGet, jobsURL, nil, false), http.StatusInternalServerError)
	check(call(http.MethodPut, jobURL, map[string]any{"name": "Rename remains available"}, true), http.StatusOK)
}
