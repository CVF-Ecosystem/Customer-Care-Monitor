package notifications

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const r161PasswordA = "invented-r161-pass-a"
const r161PasswordB = "invented-r161-pass-b"
const r161Token = "invented-r161-telegram"

func r161ProjectEntries(t *testing.T, job models.Job) (PublicJob, []map[string]any) {
	t.Helper()
	view, err := ProjectJob(job)
	var entries []map[string]any
	if err != nil || json.Unmarshal([]byte(view.Outputs), &entries) != nil {
		t.Fatal("cannot project the synthetic configuration")
	}
	return view, entries
}

func TestR161OutputProjectionAndMerge(t *testing.T) {
	job := models.Job{ID: "job-a", TenantID: "tenant-a", Outputs: fmt.Sprintf(
		`[{"type":"telegram","chat_id":"chat","bot_token":%q,"unknown":{"private":"invented-hidden"}},{"type":"email","smtp_host":"mail.invalid","smtp_port":25,"smtp_user":"svc","smtp_pass":%q,"from":"sender@invalid","to":"recipient@invalid"}]`,
		r161Token, r161PasswordA,
	)}
	array := job.Outputs
	wrapped, _ := json.Marshal(array)
	job.Outputs = string(wrapped)
	view, entries := r161ProjectEntries(t, job)
	if view.OutputsVersion != "legacy" || len(entries) != 2 ||
		entries[0]["secret_configured"] != true || entries[1]["secret_configured"] != true {
		t.Fatal("legacy version or safe status missing")
	}
	for _, payload := range []any{view, job, models.JobRun{Job: job}} {
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatal("cannot encode job response")
		}
		for _, forbidden := range []string{r161Token, r161PasswordA, "bot_token", "smtp_pass", "invented-hidden"} {
			if strings.Contains(string(encoded), forbidden) {
				t.Fatal("output credential or unrecognized data leaked")
			}
		}
	}
	job.Outputs = array
	arrayView, _ := r161ProjectEntries(t, job)
	if arrayView.Outputs != view.Outputs {
		t.Fatal("the legacy string wrapper changed projection or identity")
	}

	telegramID, emailID := entries[0]["id"].(string), entries[1]["id"].(string)
	update := func(id, smtpUser, action, extra string) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`[{"id":%q,"type":"email","smtp_host":"mail.invalid","smtp_port":25,"smtp_user":%q,"from":"sender@invalid","to":"recipient@invalid","secret_action":%q%s},{"id":%q,"type":"telegram","chat_id":"chat","secret_action":"keep"}]`, id, smtpUser, action, extra, telegramID))
	}
	legacyDuplicateRecipient := job
	legacyDuplicateRecipient.Outputs = strings.Replace(array, `"to":"recipient@invalid"`, `"to":"recipient@invalid, recipient@invalid"`, 1)
	if _, err := MergeJobOutputs(legacyDuplicateRecipient, "legacy", update(emailID, "svc", "keep", "")); err != nil {
		t.Fatal("deduplicating the same SMTP recipient set requires no new credential")
	}
	reordered, err := MergeJobOutputs(job, "legacy", update(emailID, "svc", "keep", ""))
	if err != nil {
		t.Fatal(err)
	}
	configs, err := parseOutputConfigs(reordered)
	if err != nil || configs[0].SMTPPass != r161PasswordA || configs[1].BotToken != r161Token {
		t.Fatal("delivery parser did not get each stored credential after reordering")
	}
	job.Outputs, job.OutputsVersion = reordered, "committed-version"
	_, after := r161ProjectEntries(t, job)
	if after[0]["id"] != emailID || after[1]["id"] != telegramID {
		t.Fatal("stored IDs changed when the entries moved")
	}
	for _, tc := range []struct {
		name, version string
		body          json.RawMessage
		want          error
	}{
		{"stale", "legacy", update(emailID, "svc", "keep", ""), ErrJobOutputConflict},
		{"unknown", "committed-version", update("another-job-id", "svc", "keep", ""), ErrJobOutputConflict},
		{"duplicate", "committed-version", update(telegramID, "svc", "replace", `,"smtp_pass":"invented"`), ErrJobOutputConflict},
		{"changed identity", "committed-version", update(emailID, "another-user", "keep", ""), ErrInvalidJobOutputs},
		{"clear required password", "committed-version", update(emailID, "svc", "clear", ""), ErrInvalidJobOutputs},
		{"keep with explicit null secret", "committed-version", update(emailID, "svc", "keep", `,"smtp_pass":null`), ErrInvalidJobOutputs},
		{"replace with mask", "committed-version", update(emailID, "svc", "replace", `,"smtp_pass":"••••"`), ErrInvalidJobOutputs},
		{"malformed array", "committed-version", json.RawMessage(`null`), ErrInvalidJobOutputs},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := MergeJobOutputs(job, tc.version, tc.body); !errors.Is(err, tc.want) {
				t.Fatalf("merge error = %v, expected %v", err, tc.want)
			}
		})
	}
	replacement, err := MergeJobOutputs(job, "committed-version", update(emailID, "another-user", "replace", fmt.Sprintf(`,"smtp_pass":%q`, r161PasswordB)))
	configs, parseErr := parseOutputConfigs(replacement)
	if err != nil || parseErr != nil || configs[0].SMTPPass != r161PasswordB {
		t.Fatal("credential replacement did not persist")
	}
	cleared, err := MergeJobOutputs(job, "committed-version", update(emailID, "", "clear", ""))
	configs, parseErr = parseOutputConfigs(cleared)
	if err != nil || parseErr != nil || configs[0].SMTPPass != "" || configs[1].BotToken != r161Token {
		t.Fatal("clearing optional SMTP credential affected the wrong output")
	}
}

func TestR161LegacyEmptyOutputs(t *testing.T) {
	job := models.Job{ID: "legacy-job", TenantID: "legacy-tenant"}
	for _, raw := range []string{`null`, `"null"`, `[]`, `" [] "`} {
		job.Outputs = raw
		view, err := ProjectJob(job)
		if err != nil || view.Outputs != "[]" || view.OutputsVersion != "legacy" {
			t.Fatal("supported legacy empty configuration did not project as an empty list")
		}
		if merged, err := MergeJobOutputs(job, "legacy", json.RawMessage(`[]`)); err != nil || merged != "[]" {
			t.Fatal("could not update a supported legacy empty configuration")
		}
	}
	for _, raw := range []string{`"`, `{"outputs":[]}`, `"not-an-array"`, `[null]`, `[] []`} {
		job.Outputs = raw
		if _, err := ProjectJob(job); !errors.Is(err, ErrJobOutputsUnavailable) {
			t.Fatal("malformed stored configuration did not fail closed")
		}
	}
	job.Outputs = "[]"
	for _, raw := range []json.RawMessage{json.RawMessage(`null`), json.RawMessage(`"null"`), json.RawMessage(`"[]"`)} {
		if _, err := MergeJobOutputs(job, "legacy", raw); !errors.Is(err, ErrInvalidJobOutputs) {
			t.Fatal("non-array update was accepted")
		}
	}
}

func TestR161ExactSecretsAndTypeSwitch(t *testing.T) {
	const exact = "\u2003invented-exact-value\u00a0\t"
	const telegramKeys = "chat_id bot_token"
	const emailKeys = "smtp_host smtp_port smtp_user smtp_pass from to"
	types := []struct {
		name, field, settings, expected, absent string
		secret                                  func(OutputConfig) string
	}{
		{"telegram", "bot_token", `"chat_id":"chat"`, telegramKeys, emailKeys, func(cfg OutputConfig) string { return cfg.BotToken }},
		{"email", "smtp_pass", `"smtp_host":"smtp.invalid","smtp_port":25,"smtp_user":"svc","from":"sender@invalid","to":"recipient@invalid"`, emailKeys, telegramKeys, func(cfg OutputConfig) string { return cfg.SMTPPass }},
	}
	for i, typ := range types {
		t.Run(typ.name, func(t *testing.T) {
			first := types[1-i]
			body := func(targetType, fields, secretField, value, id string) json.RawMessage {
				encoded, _ := json.Marshal(value)
				return json.RawMessage(fmt.Sprintf(`[{"id":%q,"type":%q,%s,"secret_action":"replace",%q:%s}]`, id, targetType, fields, secretField, encoded))
			}
			job := models.Job{ID: "switch-job", TenantID: "switch-tenant", OutputsVersion: "previous"}
			var err error
			job.Outputs, err = NewJobOutputs(body(first.name, first.settings, first.field, r161PasswordA, ""))
			if err != nil {
				t.Fatal(err)
			}
			_, entries := r161ProjectEntries(t, job)
			id := entries[0]["id"].(string)
			for _, blank := range []string{"\u2003\u00a0", "\u2003*\u00a0•\u202f●"} {
				if _, err := MergeJobOutputs(job, "previous", body(typ.name, typ.settings, typ.field, blank, id)); !errors.Is(err, ErrInvalidJobOutputs) {
					t.Fatal("Unicode whitespace or a mixed mask was accepted as a replacement")
				}
			}
			result, err := MergeJobOutputs(job, "previous", body(typ.name, typ.settings, typ.field, exact, id))
			if err != nil {
				t.Fatal(err)
			}
			var stored []map[string]json.RawMessage
			if json.Unmarshal([]byte(result), &stored) != nil || len(stored) != 1 {
				t.Fatal("unexpected internal output structure")
			}
			for _, key := range strings.Fields(typ.expected) {
				if _, ok := stored[0][key]; !ok {
					t.Fatalf("current transport key %s missing", key)
				}
			}
			for _, key := range strings.Fields(typ.absent) {
				if _, ok := stored[0][key]; ok {
					t.Fatalf("old transport key %s persisted after switch", key)
				}
			}
			configs, err := parseOutputConfigs(result)
			if err != nil || len(configs) != 1 || typ.secret(configs[0]) != exact {
				t.Fatal("existing delivery decoder did not receive exact replacement bytes")
			}
			job.Outputs = result
			_, projected := r161ProjectEntries(t, job)
			if projected[0]["id"] != id || projected[0]["type"] != typ.name {
				t.Fatal("type switch changed the destination identity")
			}
		})
	}
}

func TestR161OutputDeliverySMTP(t *testing.T) {
	gates := []*r091SMTPGate{r091NewSMTPGate(), r091NewSMTPGate(), r091NewSMTPGate(), r091NewSMTPGate()}
	plans := make([]r091DeliverySMTPPlan, 0, len(gates))
	for _, gate := range gates {
		plans = append(plans, r091DeliverySMTPPlan{stallCommand: "AUTH", holdCommand: gate, defaultDataReply: "250 accepted"})
		t.Cleanup(gate.release)
	}
	sink := r091StartDeliverySMTP(t, plans...)
	cfg := func(secret string) OutputConfig {
		return OutputConfig{Type: "email", SMTPHost: "127.0.0.1", SMTPPort: sink.port(), SMTPUser: "svc",
			SMTPPass: secret, From: "sender@example.invalid", To: "recipient@example.invalid"}
	}
	raw, _ := json.Marshal([]OutputConfig{cfg(r161PasswordA), cfg(r161PasswordB)})
	f := r091NewOutboundFixture(t, "[]")
	quiet := db.DB.Session(&gorm.Session{Logger: logger.Discard})
	f.job.Outputs = string(raw)
	if quiet.Model(&models.Job{}).Where("id = ?", f.job.ID).Update("outputs", f.job.Outputs).Error != nil {
		t.Fatal("could not persist legacy SMTP configuration")
	}
	_, entries := r161ProjectEntries(t, f.job)
	// Use the actual wire fields and omit credential properties from keep.
	edit := func(id string) map[string]any {
		return map[string]any{"id": id, "type": "email", "smtp_host": "127.0.0.1", "smtp_port": sink.port(),
			"smtp_user": "svc", "from": "sender@example.invalid", "to": "recipient@example.invalid", "secret_action": "keep"}
	}
	body, _ := json.Marshal([]map[string]any{edit(entries[1]["id"].(string)), edit(entries[0]["id"].(string))})
	reordered, err := MergeJobOutputs(f.job, "legacy", body)
	if err != nil {
		t.Fatal(err)
	}
	delivery := func(run models.JobRun, offset int, passwords []string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- NewDispatcher().SendJobResults(ctx, f.job, run) }()
		matches := make([]bool, 0, len(passwords))
		for i, password := range passwords {
			expected := "AUTH PLAIN " + strings.ToUpper(base64.StdEncoding.EncodeToString([]byte("\x00svc\x00"+password)))
			select {
			case command := <-sink.commandSeen:
				matches = append(matches, command == expected)
				gates[offset+i].release()
			case err := <-done:
				t.Fatalf("delivery finished before SMTP AUTH: %v", err)
			case <-ctx.Done():
				t.Fatal("SMTP AUTH was not observed")
			}
		}
		if err := <-done; err != nil || !slices.Equal(matches, []bool{true, true}) {
			t.Fatal("delivery failed or sent credentials in the wrong order")
		}
	}
	delivery(f.run, 0, []string{r161PasswordA, r161PasswordB})
	secondRun := f.run
	secondRun.ID = pkg.NewUUID()
	secondResult := f.result
	secondResult.ID, secondResult.JobRunID = pkg.NewUUID(), secondRun.ID
	if err := quiet.Model(&models.Job{}).Where("id = ?", f.job.ID).Updates(map[string]any{"outputs": reordered, "outputs_version": pkg.NewUUID()}).Error; err != nil {
		t.Fatal("could not persist reordered SMTP fixture")
	}
	if quiet.Create(&secondRun).Error != nil || quiet.Create(&secondResult).Error != nil {
		t.Fatal("could not create fresh delivery run")
	}
	delivery(secondRun, 2, []string{r161PasswordB, r161PasswordA})
	var manifests []models.NotificationDeliveryManifest
	if db.DB.Where("job_id = ?", f.job.ID).Find(&manifests).Error != nil || len(manifests) != 2 ||
		manifests[0].ConfigurationHash != manifests[1].ConfigurationHash || manifests[0].RequiredOutputKeys != manifests[1].RequiredOutputKeys {
		t.Fatal("fresh manifests changed delivery identity after reordering")
	}
	var sent int64
	if db.DB.Model(&models.NotificationDeliveryReceipt{}).Where("job_id = ? AND status = ?", f.job.ID, "sent").Count(&sent).Error != nil || sent != 4 {
		t.Fatal("expected two sent receipts per fresh run")
	}
}
