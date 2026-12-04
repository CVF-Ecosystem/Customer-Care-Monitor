package notifications

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
)

var (
	ErrInvalidJobOutputs     = errors.New("invalid_job_outputs")
	ErrJobOutputConflict     = errors.New("job_outputs_conflict")
	ErrJobOutputsUnavailable = errors.New("job_outputs_unavailable")
)

type storedJobOutput struct {
	ID string `json:"id"`
	OutputConfig
}

// Keep reading legacy entries with OutputConfig, but persist only the fields
// of the selected transport. This also removes old keys when a type changes.
func (entry storedJobOutput) MarshalJSON() ([]byte, error) {
	type sharedFields struct {
		ID             string `json:"id"`
		Type           string `json:"type"`
		Template       string `json:"template"`
		CustomTemplate string `json:"custom_template"`
	}
	common := sharedFields{ID: entry.ID, Type: entry.Type, Template: entry.Template, CustomTemplate: entry.CustomTemplate}
	if entry.Type == "telegram" {
		return json.Marshal(struct {
			sharedFields
			ChatID   string `json:"chat_id"`
			BotToken string `json:"bot_token"`
		}{common, entry.ChatID, entry.BotToken})
	}
	return json.Marshal(struct {
		sharedFields
		SMTPHost string `json:"smtp_host"`
		SMTPPort int    `json:"smtp_port"`
		SMTPUser string `json:"smtp_user"`
		SMTPPass string `json:"smtp_pass"`
		From     string `json:"from"`
		To       string `json:"to"`
	}{common, entry.SMTPHost, entry.SMTPPort, entry.SMTPUser, entry.SMTPPass, entry.From, entry.To})
}

type jobOutputInput struct {
	ID string `json:"id"`
	OutputConfig
	SecretAction string          `json:"secret_action"`
	BotToken     json.RawMessage `json:"bot_token"`
	SMTPPass     json.RawMessage `json:"smtp_pass"`
}

// PublicJob is the shared HTTP/MCP response. Raw delivery configuration is
// excluded even if the embedded model is serialized elsewhere.
type PublicJob struct {
	models.Job
	Outputs        string `json:"outputs"`
	OutputsVersion string `json:"outputs_version"`
}

func jobOutputsVersion(job models.Job) string {
	if job.OutputsVersion == "" {
		return "legacy"
	}
	return job.OutputsVersion
}

func ProjectJob(job models.Job) (PublicJob, error) {
	entries, err := readStoredJobOutputs(job)
	if err != nil {
		return PublicJob{}, err
	}
	public := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		output := map[string]any{
			"id": entry.ID, "type": entry.Type, "template": entry.Template,
			"custom_template": entry.CustomTemplate,
		}
		switch entry.Type {
		case "telegram":
			output["chat_id"] = entry.ChatID
			output["secret_configured"] = strings.TrimSpace(entry.BotToken) != ""
		case "email":
			output["smtp_host"] = entry.SMTPHost
			output["smtp_port"] = entry.SMTPPort
			output["smtp_user"] = entry.SMTPUser
			output["from"] = entry.From
			output["to"] = entry.To
			output["secret_configured"] = strings.TrimSpace(entry.SMTPPass) != ""
		}
		public = append(public, output)
	}
	encoded, err := json.Marshal(public)
	if err != nil {
		return PublicJob{}, ErrJobOutputsUnavailable
	}
	job.Outputs = ""
	job.OutputAt = job.EffectiveOutputAt()
	return PublicJob{Job: job, Outputs: string(encoded), OutputsVersion: jobOutputsVersion(job)}, nil
}

func ProjectJobs(jobs []models.Job) ([]PublicJob, error) {
	public := make([]PublicJob, 0, len(jobs))
	for _, job := range jobs {
		projected, err := ProjectJob(job)
		if err != nil {
			return nil, err
		}
		public = append(public, projected)
	}
	return public, nil
}

func readStoredJobOutputs(job models.Job) ([]storedJobOutput, error) {
	raw := unwrapJobOutputs([]byte(job.Outputs), true)
	// The existing dispatcher decodes direct and string-wrapped null as empty.
	if bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	if len(raw) == 0 || raw[0] != '[' {
		return nil, ErrJobOutputsUnavailable
	}
	var entries []storedJobOutput
	if json.Unmarshal(raw, &entries) != nil {
		return nil, ErrJobOutputsUnavailable
	}
	seen := make(map[string]bool, len(entries))
	for i := range entries {
		entry := &entries[i]
		if entry.Type != "telegram" && entry.Type != "email" {
			return nil, ErrJobOutputsUnavailable
		}
		if entry.ID == "" {
			entry.ID = "legacy-" + digest([]byte(fmt.Sprintf("%s\x00%s\x00%d", job.TenantID, job.ID, i)))
		}
		if seen[entry.ID] {
			return nil, ErrJobOutputsUnavailable
		}
		seen[entry.ID] = true
	}
	return entries, nil
}

// NewJobOutputs retains compatibility with the legacy create payload and
// validates each new destination before persisting it.
func NewJobOutputs(raw json.RawMessage) (string, error) {
	return writeJobOutputs(raw, nil, true)
}

// MergeJobOutputs must be called inside the transaction holding this job row.
func MergeJobOutputs(job models.Job, version string, raw json.RawMessage) (string, error) {
	if version != jobOutputsVersion(job) {
		return "", ErrJobOutputConflict
	}
	entries, err := readStoredJobOutputs(job)
	if err != nil {
		return "", err
	}
	current := make(map[string]OutputConfig, len(entries))
	for _, entry := range entries {
		current[entry.ID] = entry.OutputConfig
	}
	return writeJobOutputs(raw, current, false)
}

func unwrapJobOutputs(raw []byte, allowWrapped bool) []byte {
	raw = bytes.TrimSpace(raw)
	if allowWrapped && len(raw) != 0 && raw[0] == '"' {
		var wrapped string
		if json.Unmarshal(raw, &wrapped) != nil {
			return nil
		}
		raw = bytes.TrimSpace([]byte(wrapped))
	}
	return raw
}

func writeJobOutputs(raw json.RawMessage, current map[string]OutputConfig, creating bool) (string, error) {
	array := unwrapJobOutputs(raw, creating)
	var inputs []jobOutputInput
	if len(array) == 0 || array[0] != '[' || json.Unmarshal(array, &inputs) != nil {
		return "", ErrInvalidJobOutputs
	}
	configs := make([]storedJobOutput, 0, len(inputs))
	for _, input := range inputs {
		id := input.ID
		previous, exists := current[id]
		if id != "" && (creating || !exists) {
			return "", ErrJobOutputConflict
		}
		if id == "" {
			id = pkg.NewUUID()
		}
		delete(current, id) // a second reference to the same output is a conflict
		cfg, err := resolveJobOutputEdit(input, previous, exists, creating)
		if err != nil {
			return "", err
		}
		configs = append(configs, storedJobOutput{ID: id, OutputConfig: cfg})
	}
	encoded, err := json.Marshal(configs)
	if err != nil {
		return "", ErrInvalidJobOutputs
	}
	return string(encoded), nil
}

func resolveJobOutputEdit(input jobOutputInput, previous OutputConfig, exists, creating bool) (OutputConfig, error) {
	cfg := input.OutputConfig
	var secretField, wrongField json.RawMessage
	var oldSecret string
	switch cfg.Type {
	case "telegram":
		secretField, wrongField, oldSecret = input.BotToken, input.SMTPPass, previous.BotToken
		cfg = OutputConfig{Type: cfg.Type, ChatID: strings.TrimSpace(cfg.ChatID), Template: cfg.Template, CustomTemplate: cfg.CustomTemplate}
		if cfg.ChatID == "" {
			return OutputConfig{}, ErrInvalidJobOutputs
		}
	case "email":
		secretField, wrongField, oldSecret = input.SMTPPass, input.BotToken, previous.SMTPPass
		cfg = OutputConfig{Type: cfg.Type, SMTPHost: strings.TrimSpace(cfg.SMTPHost), SMTPPort: cfg.SMTPPort, SMTPUser: cfg.SMTPUser,
			From: strings.TrimSpace(cfg.From), To: cfg.To, Template: cfg.Template, CustomTemplate: cfg.CustomTemplate}
		if cfg.SMTPHost == "" || cfg.SMTPPort < 1 || cfg.SMTPPort > 65535 || cfg.From == "" || len(splitComma(cfg.To)) == 0 {
			return OutputConfig{}, ErrInvalidJobOutputs
		}
	default:
		return OutputConfig{}, ErrInvalidJobOutputs
	}
	if len(wrongField) != 0 {
		return OutputConfig{}, ErrInvalidJobOutputs
	}
	var secret string
	if len(secretField) != 0 && json.Unmarshal(secretField, &secret) != nil {
		return OutputConfig{}, ErrInvalidJobOutputs
	}
	action := input.SecretAction
	if creating && action == "" {
		action = "replace"
		if cfg.Type == "email" && cfg.SMTPUser == "" && secret == "" {
			action = "clear"
			secretField = nil // old create forms could send an empty password
		}
	}
	switch action {
	case "keep":
		if !exists || len(secretField) != 0 || !sameJobOutputDestination(cfg, previous) {
			return OutputConfig{}, ErrInvalidJobOutputs
		}
		secret = oldSecret
	case "replace":
		if len(secretField) == 0 || strings.TrimFunc(secret, func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune("*•●", r)
		}) == "" {
			return OutputConfig{}, ErrInvalidJobOutputs
		}
	case "clear":
		if len(secretField) != 0 || cfg.Type != "email" || cfg.SMTPUser != "" {
			return OutputConfig{}, ErrInvalidJobOutputs
		}
	default:
		return OutputConfig{}, ErrInvalidJobOutputs
	}
	if cfg.Type == "telegram" {
		cfg.BotToken = secret
	} else {
		cfg.SMTPPass = secret
	}
	return cfg, nil
}

func sameJobOutputDestination(a, b OutputConfig) bool {
	if a.Type != b.Type {
		return false
	}
	if a.Type == "telegram" {
		return strings.TrimSpace(a.ChatID) == strings.TrimSpace(b.ChatID)
	}
	if !strings.EqualFold(strings.TrimSpace(a.SMTPHost), strings.TrimSpace(b.SMTPHost)) ||
		a.SMTPPort != b.SMTPPort || a.SMTPUser != b.SMTPUser || strings.TrimSpace(a.From) != strings.TrimSpace(b.From) {
		return false
	}
	recipientsA, recipientsB := splitComma(a.To), splitComma(b.To)
	sort.Strings(recipientsA)
	sort.Strings(recipientsB)
	return slices.Equal(slices.Compact(recipientsA), slices.Compact(recipientsB))
}
