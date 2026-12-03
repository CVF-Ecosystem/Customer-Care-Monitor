package mcp

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestR161MCPJobOutputs(t *testing.T) {
	f := newMCPFixture(t)
	quiet := db.DB.Session(&gorm.Session{Logger: logger.Discard})
	const token = "invented-mcp-output-token"       // cvf-allow-secret-fixture
	const password = "invented-mcp-output-password" // cvf-allow-secret-fixture
	const private = "invented-mcp-hidden-property"
	legacy, _ := json.Marshal(`[{"type":"telegram","chat_id":"chat","bot_token":"` + token + `","private":{"value":"` + private + `"}},{"type":"email","smtp_host":"smtp.invalid","smtp_port":25,"smtp_user":"svc","smtp_pass":"` + password + `","from":"sender@example.invalid","to":"recipient@example.invalid"}]`)
	if quiet.Model(&models.Job{}).Where("id = ? AND tenant_id = ?", "job-"+f.tenantA, f.tenantA).Update("outputs", string(legacy)).Error != nil {
		t.Fatal("could not write synthetic MCP outputs")
	}
	call := func(tenant string) (string, bool) {
		t.Helper()
		rec, reply := f.rpc(t, f.token, callBody("cqa_list_jobs", map[string]interface{}{"tenant_id": tenant}))
		if rec.Code != http.StatusOK {
			t.Fatalf("MCP HTTP status = %d", rec.Code)
		}
		for _, marker := range []string{token, password, private, "bot_token", "smtp_pass"} {
			if strings.Contains(rec.Body.String(), marker) {
				t.Fatal("MCP response disclosed excluded output data")
			}
		}
		return resultText(t, reply)
	}

	for _, role := range []string{"member", "owner"} {
		f.setMember(t, role, permsOnly([]string{"jobs:r"}))
		text, isError := call(f.tenantA)
		if isError {
			t.Fatal("authorized MCP list failed")
		}
		var jobs []struct {
			ID      string `json:"id"`
			Outputs string `json:"outputs"`
			Version string `json:"outputs_version"`
		}
		var entries []map[string]any
		if json.Unmarshal([]byte(text), &jobs) != nil || len(jobs) != 1 || jobs[0].Version != "legacy" ||
			json.Unmarshal([]byte(jobs[0].Outputs), &entries) != nil || len(entries) != 2 ||
			entries[0]["secret_configured"] != true || entries[1]["secret_configured"] != true {
			t.Fatal("MCP nested payload lost public credential status")
		}
	}
	if _, isError := call(f.tenantB); !isError {
		t.Fatal("cross-tenant MCP list returned data")
	}
	corrupt, _ := json.Marshal(private)
	if quiet.Model(&models.Job{}).Where("id = ?", "job-"+f.tenantA).Update("outputs", string(corrupt)).Error != nil {
		t.Fatal("could not write invalid legacy value")
	}
	if text, isError := call(f.tenantA); !isError || text != "job_outputs_unavailable" {
		t.Fatal("invalid output shape did not produce a bounded MCP error")
	}
}
