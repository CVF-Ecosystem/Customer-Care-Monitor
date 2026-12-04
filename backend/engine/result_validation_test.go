package engine

import (
	"strings"
	"testing"
)

func TestValidateAIResultRejectsIncompleteOrFabricatedEvidence(t *testing.T) {
	tests := []struct {
		name, kind, body string
		valid            bool
	}{
		{"valid pass", "qc_analysis", `{"verdict":"PASS","score":92,"review":"Good response","summary":"Resolved","violations":[]}`, true},
		{"missing verdict", "qc_analysis", `{"score":92,"review":"Good","summary":"Resolved","violations":[]}`, false},
		{"score outside range", "qc_analysis", `{"verdict":"PASS","score":120,"review":"Good","summary":"Resolved","violations":[]}`, false},
		{"fail without evidence", "qc_analysis", `{"verdict":"FAIL","score":20,"review":"Poor","summary":"Unresolved","violations":[]}`, false},
		{"valid failure", "qc_analysis", `{"verdict":"FAIL","score":20,"review":"Poor","summary":"Unresolved","violations":[{"severity":"NGHIEM_TRONG","rule":"Greeting","evidence":"Exact quote","explanation":"No greeting"}]}`, true},
		{"invalid confidence", "classification", `{"summary":"Question","tags":[{"rule_name":"Inquiry","confidence":1.5,"evidence":"Exact quote"}]}`, false},
		{"valid classification", "classification", `{"summary":"Question","tags":[{"rule_name":"Inquiry","confidence":0.7,"evidence":"Exact quote"}]}`, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateAIResult(tc.kind, []byte(tc.body))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, got error=%v", tc.valid, err)
			}
		})
	}
}

func TestParseBatchResultsPreservesConversationBinding(t *testing.T) {
	tests := []struct {
		name  string
		ids   []string
		body  string
		valid bool
	}{
		{"matching_ids", []string{"a", "b"}, `[{"conversation_id":"a"},{"conversation_id":"b"}]`, true},
		{"ordered_without_ids", []string{"a", "b"}, `[{},{}]`, false},
		{"swapped_ids", []string{"a", "b"}, `[{"conversation_id":"b"},{"conversation_id":"a"}]`, false},
		{"missing_result", []string{"a", "b"}, `[{"conversation_id":"a"}]`, false},
		{"extra_result", []string{"a"}, `[{},{}]`, false},
		{"object_for_multiple_chats", []string{"a", "b"}, `{}`, false},
		{"object_for_one_chat", []string{"a"}, `{"conversation_id":"a"}`, true},
		{"invalid_json", []string{"a", "b"}, `[{"conversation_id": provider-controlled-secret}]`, false},
		{"trailing_json", []string{"a", "b"}, `[{"conversation_id":"a"},{"conversation_id":"b"}] {"x":"provider-controlled-secret"}`, false},
		{"empty_expected", nil, `[]`, false},
		{"empty_expected_member", []string{"a", ""}, `[{"conversation_id":"a"},{"conversation_id":""}]`, false},
		{"duplicate_expected_members", []string{"a", "a"}, `[{"conversation_id":"a"},{"conversation_id":"a"}]`, false},
		{"single_escaped_key", []string{"a", "b"}, `[{"conversation_\u0069d":"a"},{"conversation_id":"b"}]`, true},
		{"duplicate_escaped_after_literal", []string{"a", "b"}, `[{"conversation_id":"a"},{"conversation_id":"b","conversation_\u0069d":"b"}]`, false},
		{"duplicate_literal_after_escaped", []string{"a", "b"}, `[{"conversation_id":"a"},{"conversation_\u0069d":"b","conversation_id":"b"}]`, false},
		{"nested_key_only", []string{"a", "b"}, `[{"conversation_id":"a"},{"nested":{"conversation_id":"b"}}]`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			results, err := parseBatchResults(tc.ids, []byte(tc.body))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, got error=%v", tc.valid, err)
			}
			if !tc.valid && (results != nil || strings.Contains(err.Error(), "provider-controlled-secret")) {
				t.Fatal("rejected response exposed result bytes or a provider-controlled diagnostic")
			}
		})
	}
	t.Run("raw_membership", func(t *testing.T) {
		first := `{"conversation_id" : "a", "review":"first"}`
		second := `{"review":"second", "conversation_\u0069d":"b","other":{"conversation_id":"nested"}}`
		body := "```json\n[" + first + ",\n " + second + "]\n```"
		results, err := parseBatchResults([]string{"a", "b"}, []byte(body))
		if err != nil || len(results) != 2 || string(results[0]) != first || string(results[1]) != second {
			t.Fatalf("fenced response changed raw member bytes or order: %v", err)
		}
		if trailing, err := parseBatchResults([]string{"a", "b"}, []byte(body+" {}")); err == nil || trailing != nil {
			t.Fatal("fenced response accepted trailing JSON")
		}
	})
}
