package ai

import (
	"strings"
	"testing"
)

func TestBuildQCPrompt(t *testing.T) {
	rules := "## Phải chào hỏi lịch sự"
	prompt := BuildQCPrompt(rules, "")

	if !strings.Contains(prompt, rules) {
		t.Error("QC prompt should contain the rules content")
	}
	if !strings.Contains(prompt, "violations") {
		t.Error("QC prompt should mention violations in output format")
	}
	if !strings.Contains(prompt, "JSON") {
		t.Error("QC prompt should request JSON output")
	}
	if strings.Contains(prompt, "Điều kiện bỏ qua") {
		t.Error("QC prompt should not have a skip section when skipConditions is empty")
	}
}

func TestBuildQCPromptWithSkipConditions(t *testing.T) {
	rules := "## Phải chào hỏi lịch sự"
	skip := "Chat chỉ có 1 tin nhắn"
	prompt := BuildQCPrompt(rules, skip)

	if !strings.Contains(prompt, skip) {
		t.Error("QC prompt should contain the skip conditions")
	}
	if !strings.Contains(prompt, "SKIP") {
		t.Error("QC prompt should tell the model to return SKIP verdict")
	}
	if !strings.Contains(prompt, rules) {
		t.Error("QC prompt should still contain the rules content")
	}
}

func TestBuildClassificationPrompt(t *testing.T) {
	rules := `[{"name":"complaint","description":"Customer complaint"}]`
	prompt := BuildClassificationPrompt(rules)

	if !strings.Contains(prompt, rules) {
		t.Error("Classification prompt should contain rules config")
	}
	if !strings.Contains(prompt, "tags") {
		t.Error("Classification prompt should mention tags in output format")
	}
}

func TestFormatChatTranscript(t *testing.T) {
	messages := []ChatMessage{
		{SenderType: "customer", SenderName: "Nguyen Van A", Content: "Xin chào", SentAt: "09:00"},
		{SenderType: "agent", SenderName: "CSKH", Content: "Dạ, em chào anh", SentAt: "09:01"},
	}

	transcript := FormatChatTranscript(messages)

	if !strings.Contains(transcript, "Nguyen Van A") {
		t.Error("Transcript should contain sender name")
	}
	if !strings.Contains(transcript, "Xin chào") {
		t.Error("Transcript should contain message content")
	}
	if !strings.Contains(transcript, "09:00") {
		t.Error("Transcript should contain timestamp")
	}
	if !strings.Contains(transcript, "09:01") {
		t.Error("Transcript should contain all timestamps")
	}
}

func TestFormatChatTranscriptFallbackSenderType(t *testing.T) {
	messages := []ChatMessage{
		{SenderType: "customer", SenderName: "", Content: "Hello", SentAt: "10:00"},
	}

	transcript := FormatChatTranscript(messages)

	if !strings.Contains(transcript, "customer") {
		t.Error("Should fallback to sender_type when name is empty")
	}
}

func TestFormatChatTranscriptCarriesSourceIdentity(t *testing.T) {
	transcript := FormatChatTranscript([]ChatMessage{
		{MessageID: "m-1", SenderType: "customer", SenderName: "Khách", Content: "Chờ 3 ngày rồi 😡", SentAt: "2026-09-27T14:30:00+07:00"},
	})
	want := "[2026-09-27T14:30:00+07:00 | msg:m-1] Khách (customer): Chờ 3 ngày rồi 😡\n"
	if transcript != want {
		t.Fatalf("transcript = %q, want %q", transcript, want)
	}
}

func TestPromptsRequireEvidenceRefs(t *testing.T) {
	for name, prompt := range map[string]string{
		"qc":             BuildQCPrompt("rule", ""),
		"classification": BuildClassificationPrompt("[]"),
	} {
		if !strings.Contains(prompt, `"evidence_refs"`) || !strings.Contains(prompt, "message_id") ||
			!strings.Contains(prompt, "quote") || !strings.Contains(prompt, "code point") {
			t.Errorf("%s prompt lacks the evidence_refs contract", name)
		}
	}
}

func TestCR7F05BatchPromptRequiresOrderedIDs(t *testing.T) {
	items := []BatchItem{
		{ConversationID: "input-b", Transcript: "First transcript"},
		{ConversationID: "input-a", Transcript: "Second transcript"},
	}
	transcript := FormatBatchTranscript(items)
	first := strings.Index(transcript, "=== CUỘC HỘI THOẠI 1 (ID: input-b) ===\nFirst transcript")
	second := strings.Index(transcript, "=== CUỘC HỘI THOẠI 2 (ID: input-a) ===\nSecond transcript")
	if first < 0 || second <= first {
		t.Fatal("batch input headings lost their exact ID or position")
	}
	for _, base := range []string{BuildQCPrompt("rule", ""), BuildClassificationPrompt("[]")} {
		wrapped := WrapBatchPrompt(base, len(items))
		for _, want := range []string{
			base,
			"JSON ARRAY chứa 2 phần tử",
			"1 cuộc hội thoại theo đúng thứ tự",
			`đúng một trường "conversation_id"`,
			"sao chép nguyên văn ID từ tiêu đề",
		} {
			if !strings.Contains(wrapped, want) {
				t.Fatalf("missing ordered batch prompt contract %q", want)
			}
		}
	}
}
