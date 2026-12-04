package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// validateAIResult treats provider output as untrusted. A parsed JSON object
// alone is not evidence that the requested evaluation was produced.
func validateAIResult(jobType string, payload []byte) error {
	switch jobType {
	case "qc_analysis":
		var result struct {
			Verdict    *string `json:"verdict"`
			Score      *int    `json:"score"`
			Review     *string `json:"review"`
			Summary    *string `json:"summary"`
			Violations *[]struct {
				Severity    string `json:"severity"`
				Rule        string `json:"rule"`
				Evidence    string `json:"evidence"`
				Explanation string `json:"explanation"`
			} `json:"violations"`
		}
		if err := json.Unmarshal(payload, &result); err != nil {
			return fmt.Errorf("invalid QC JSON: %w", err)
		}
		if result.Verdict == nil || result.Score == nil || result.Review == nil ||
			result.Summary == nil || result.Violations == nil {
			return fmt.Errorf("QC result is missing required fields")
		}
		if *result.Verdict != "PASS" && *result.Verdict != "FAIL" && *result.Verdict != "SKIP" {
			return fmt.Errorf("invalid QC verdict")
		}
		if *result.Score < 0 || *result.Score > 100 || strings.TrimSpace(*result.Review) == "" ||
			strings.TrimSpace(*result.Summary) == "" {
			return fmt.Errorf("invalid QC score or explanation")
		}
		if *result.Verdict == "FAIL" && len(*result.Violations) == 0 {
			return fmt.Errorf("FAIL verdict requires a violation")
		}
		if *result.Verdict != "FAIL" && len(*result.Violations) != 0 {
			return fmt.Errorf("PASS or SKIP cannot contain violations")
		}
		for _, item := range *result.Violations {
			if (item.Severity != "NGHIEM_TRONG" && item.Severity != "CAN_CAI_THIEN") ||
				strings.TrimSpace(item.Rule) == "" || strings.TrimSpace(item.Evidence) == "" ||
				strings.TrimSpace(item.Explanation) == "" {
				return fmt.Errorf("invalid QC violation evidence")
			}
		}
		return nil
	case "classification":
		var result struct {
			Summary *string `json:"summary"`
			Tags    *[]struct {
				RuleName   string   `json:"rule_name"`
				Confidence *float64 `json:"confidence"`
				Evidence   string   `json:"evidence"`
			} `json:"tags"`
		}
		if err := json.Unmarshal(payload, &result); err != nil {
			return fmt.Errorf("invalid classification JSON: %w", err)
		}
		if result.Summary == nil || result.Tags == nil || strings.TrimSpace(*result.Summary) == "" {
			return fmt.Errorf("classification result is missing required fields")
		}
		for _, tag := range *result.Tags {
			if strings.TrimSpace(tag.RuleName) == "" || strings.TrimSpace(tag.Evidence) == "" ||
				tag.Confidence == nil || *tag.Confidence < 0 || *tag.Confidence > 1 {
				return fmt.Errorf("invalid classification tag evidence")
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported analysis type: %s", jobType)
	}
}

// resultPayload accepts the Markdown wrapper used by both Analyzer modes.
func resultPayload(payload []byte) []byte {
	payload = bytes.TrimSpace(payload)
	if bytes.HasPrefix(payload, []byte("```")) && bytes.HasSuffix(payload, []byte("```")) {
		if _, body, ok := bytes.Cut(payload, []byte("\n")); ok {
			return bytes.TrimSpace(bytes.TrimSuffix(body, []byte("```")))
		}
	}
	return payload
}

func validateExpectedIDs(expectedIDs []string) error {
	if len(expectedIDs) == 0 {
		return errors.New("result binding requires at least one input")
	}
	seen := make(map[string]struct{}, len(expectedIDs))
	for _, id := range expectedIDs {
		if strings.TrimSpace(id) == "" {
			return errors.New("result binding input ID is empty")
		}
		if _, duplicate := seen[id]; duplicate {
			return errors.New("result binding input IDs are duplicated")
		}
		seen[id] = struct{}{}
	}
	return nil
}

// validateResultIdentity inspects the unmodified top-level key sequence.
// Decoder.Token unescapes key spellings before duplicate and alias checks.
func validateResultIdentity(raw []byte, expectedID string, required bool) error {
	if strings.TrimSpace(expectedID) == "" {
		return errors.New("result binding input ID is empty")
	}
	if trimmed := bytes.TrimSpace(raw); len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return errors.New("result must be a JSON object")
	}
	const canonical = "conversation_id"
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.Token(); err != nil {
		return errors.New("invalid result JSON")
	}
	seen := false
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return errors.New("invalid result JSON")
		}
		key, ok := token.(string)
		if !ok {
			return errors.New("invalid result JSON")
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return errors.New("invalid result JSON")
		}
		if key != canonical {
			if strings.EqualFold(key, canonical) {
				return errors.New("noncanonical conversation_id property")
			}
			continue
		}
		if seen {
			return errors.New("duplicate conversation_id property")
		}
		seen = true
		var id string
		if err := json.Unmarshal(value, &id); err != nil || id == "" {
			return errors.New("conversation_id must be a nonempty string")
		}
		if id != expectedID {
			return errors.New("mismatched conversation_id")
		}
	}
	if required && !seen {
		return errors.New("missing conversation_id")
	}
	return nil
}

// parseBatchResults confirms every response's position before the caller can
// publish any member. Raw JSON is retained for normal result persistence.
func parseBatchResults(expectedIDs []string, payload []byte) ([]json.RawMessage, error) {
	if err := validateExpectedIDs(expectedIDs); err != nil {
		return nil, err
	}
	payload = resultPayload(payload)
	var results []json.RawMessage
	switch {
	case len(payload) != 0 && payload[0] == '[':
		if err := json.Unmarshal(payload, &results); err != nil {
			return nil, errors.New("invalid batch JSON")
		}
	case len(expectedIDs) == 1:
		results = []json.RawMessage{payload}
	default:
		return nil, errors.New("batch response must be a JSON array")
	}
	if len(results) != len(expectedIDs) {
		return nil, errors.New("batch result count does not match input count")
	}
	for i, raw := range results {
		if err := validateResultIdentity(raw, expectedIDs[i], len(expectedIDs) > 1); err != nil {
			return nil, fmt.Errorf("batch result %d: %w", i, err)
		}
	}
	return results, nil
}
