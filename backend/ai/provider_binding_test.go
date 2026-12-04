package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNormalizeDestination(t *testing.T) {
	for _, tc := range []struct{ provider, input, want string }{
		{"claude", "", "https://api.anthropic.com"},
		{"gemini", "", "https://generativelanguage.googleapis.com"},
		{"openai", "", "https://api.openai.com/v1"},
		{"xai", "", "https://api.x.ai/v1"},
		{"openai", "HTTPS://API.OPENAI.COM:443/v1/", "https://api.openai.com/v1"},
		{"claude", "HTTP://Example.test:80/Api/v1/", "http://example.test/Api/v1"},
		{"gemini", "http://[::1]:008081/Api", "http://[::1]:8081/Api"},
		{"xai", "https://example.test:8081/Api%20Base", "https://example.test:8081/Api%20Base"},
	} {
		if got, err := NormalizeDestination(tc.provider, tc.input); err != nil || got != tc.want {
			t.Fatalf("canonical destination differs for %q", tc.input)
		}
	}
	for _, bad := range []string{
		"ftp://example.test", "https:example.test", "//example.test", "http://:80",
		"http://username@example.test", "https://example.test?", "https://example.test#",
		"https://example.test:bogus", "https://example.test:", "https://example.test:0",
		"http://example.test:65536", "https://[dns.test]", "https://::1",
		"https://example.test/api//", "https://example.test//api", "https://example.test/api//v1",
		"https://example.test/api/./v1", "https://example.test/api/../v1",
		"https://example.test/api/%2e%2e/v1", "https://example.test/api%2fother",
		"https://example.test/api%252fother", "https://example.test/api%5cother",
		"https://example.test/api%00", "https://example.test/api\n", "https://example.test/api\\other",
	} {
		if _, err := NormalizeDestination("openai", bad); !errors.Is(err, errInvalidDestination) {
			t.Fatalf("invalid destination accepted: %q", bad)
		}
	}
	if _, err := NormalizeDestination("unknown", ""); !errors.Is(err, errInvalidDestination) {
		t.Fatal("unknown provider resolved a default")
	}
}

func TestValidateModel(t *testing.T) {
	for _, model := range []string{"gemini-3.8-flash", "models/gemini-3.8-flash", "tunedModels/customer-model"} {
		if err := ValidateModel("gemini", model); err != nil {
			t.Fatalf("valid Gemini model rejected: %q", model)
		}
	}
	for _, model := range []string{
		"", ".", "..", "models/../other", "models/%2e%2e", "models/a%2fb",
		"models/a:b", "models/a?query", "models/a#fragment", "models/a\\other",
		"models/a/other", "models//item", "projects/item", " models/item",
	} {
		if err := ValidateModel("gemini", model); !errors.Is(err, errInvalidModel) {
			t.Fatalf("invalid Gemini model accepted: %q", model)
		}
	}
	if err := ValidateModel("openai", "fine-tune:team/custom"); err != nil {
		t.Fatal("body-only model identifier was rejected")
	}
}

type providerWireCase struct {
	provider, model, path, authHeader, authValue, response string
	status                                                 int
	redirect                                               bool
}

const (
	transportKey = "synthetic-r164-transport-key"
	claudeResult = `{"id":"message","type":"message","role":"assistant","model":"fixture-claude","content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":2,"output_tokens":1}}`
	geminiResult = `{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":2,"candidatesTokenCount":1}}`
	openAIResult = `{"model":"fixture-openai","choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`
)

func TestBoundProviderTransport(t *testing.T) {
	var alternateHits, boundHits atomic.Int32
	starts := 0
	alternate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		alternateHits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	starts++
	defer alternate.Close()

	var expected atomic.Pointer[providerWireCase]
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		boundHits.Add(1)
		match := expected.Load()
		if match == nil || r.Method != http.MethodPost || r.URL.EscapedPath() != match.path ||
			r.URL.RawQuery != "" || !validProviderWireAuth(r.Header, match.authHeader, match.authValue) {
			t.Error("unexpected inference wire request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if match.redirect {
			w.Header().Set("Location", alternate.URL+"/redirect")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(match.status)
		fmt.Fprint(w, match.response)
	}))
	starts++
	defer sink.Close()
	t.Setenv("ANTHROPIC_BASE_URL", alternate.URL)
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "synthetic-r164-ambient-auth")
	t.Setenv("ANTHROPIC_API_KEY", "synthetic-r164-ambient-claude")
	t.Setenv("GOOGLE_GEMINI_BASE_URL", alternate.URL)
	t.Setenv("GEMINI_API_KEY", "synthetic-r164-ambient-gemini")
	t.Setenv("GOOGLE_GENAI_USE_VERTEXAI", "true")

	base := sink.URL + "/api"
	for _, tc := range []providerWireCase{
		{"claude", "fixture-claude", "/api/v1/messages", "x-api-key", transportKey, claudeResult, 200, false},
		{"gemini", "fixture-gemini", "/api/v1beta/models/fixture-gemini:generateContent", "x-goog-api-key", transportKey, geminiResult, 200, false},
		{"gemini", "models/fixture-gemini", "/api/v1beta/models/fixture-gemini:generateContent", "x-goog-api-key", transportKey, geminiResult, 200, false},
		{"gemini", "tunedModels/fixture-tuned", "/api/v1beta/tunedModels/fixture-tuned:generateContent", "x-goog-api-key", transportKey, geminiResult, 200, false},
		{"openai", "fixture-openai", "/api/chat/completions", "Authorization", "Bearer " + transportKey, openAIResult, 200, false},
		{"xai", "fixture-xai", "/api/chat/completions", "Authorization", "Bearer " + transportKey, openAIResult, 200, false},
		{"claude", "fixture-claude", "/api/v1/messages", "x-api-key", transportKey, claudeResult, 302, true},
		{"gemini", "fixture-gemini", "/api/v1beta/models/fixture-gemini:generateContent", "x-goog-api-key", transportKey, geminiResult, 302, true},
		{"openai", "fixture-openai", "/api/chat/completions", "Authorization", "Bearer " + transportKey, openAIResult, 302, true},
		{"xai", "fixture-xai", "/api/chat/completions", "Authorization", "Bearer " + transportKey, openAIResult, 302, true},
		{"gemini", "fixture-gemini", "/api/v1beta/models/fixture-gemini:generateContent", "x-goog-api-key", transportKey,
			`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED"}}`, 401, false},
	} {
		expected.Store(&tc)
		before := boundHits.Load()
		provider, err := NewBoundProvider(tc.provider, base, tc.model, transportKey, 128)
		if err != nil {
			t.Fatalf("bound %s constructor rejected fixture", tc.provider)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		response, err := provider.AnalyzeChat(ctx, "system", "fixture")
		cancel()
		if tc.status == 200 {
			if err != nil || response.Content != "ok" || response.Model != tc.model {
				t.Fatalf("bound %s successful request did not return fixture result", tc.provider)
			}
		} else if !errors.Is(err, providerStatusError(tc.status)) || response.Content != "" {
			t.Fatalf("bound %s failed to classify actual HTTP %d", tc.provider, tc.status)
		}
		if boundHits.Load() != before+1 || alternateHits.Load() != 0 {
			t.Fatalf("bound %s sent outside the single expected request", tc.provider)
		}
	}
	expected.Store(nil)

	before := boundHits.Load()
	unsafeModel := NewGeminiProvider(transportKey, "models/%2e%2e", base)
	if _, err := unsafeModel.AnalyzeChat(context.Background(), "system", "fixture"); !errors.Is(err, errInvalidModel) {
		t.Fatal("unsafe SDK path parameter reached the request pipeline")
	}
	client, err := NewBoundHTTPClient(base, 2*time.Second)
	if err != nil {
		t.Fatal("bound HTTP client rejected canonical fixture")
	}
	for _, target := range []string{
		sink.URL + "/apiv2/v1/messages",
		base + "/%2e%2e/v1/messages",
		base + "/safe%2fother",
		alternate.URL + "/api/v1/messages",
	} {
		req, err := http.NewRequest(http.MethodGet, target, nil)
		if err != nil {
			t.Fatal("invalid local test request")
		}
		req.Header.Set("x-api-key", transportKey)
		resp, err := client.Do(req)
		if resp != nil {
			_ = resp.Body.Close()
		}
		if !errors.Is(err, errInvalidDestination) {
			t.Fatal("unsafe final request URL was accepted")
		}
	}
	if boundHits.Load() != before || alternateHits.Load() != 0 {
		t.Fatal("destination rejection sent an HTTP request")
	}

	fmt.Printf("R164-LISTENERS bound_transport %d %d\n", starts, starts)
	fmt.Println("R164-WITNESS sdk_request_destinations")
	fmt.Println("R164-WITNESS sdk_ambient_auth_and_redirect")
}

func validProviderWireAuth(headers http.Header, wantHeader, wantValue string) bool {
	for _, header := range []string{"Authorization", "x-api-key", "x-goog-api-key"} {
		want := ""
		if header == wantHeader {
			want = wantValue
		}
		if headers.Get(header) != want {
			return false
		}
	}
	return true
}

func TestBoundProviderResponsePrivacy(t *testing.T) {
	const marker = "synthetic-r164-reflected-provider"
	var output bytes.Buffer
	originalLogger := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(originalLogger)

	type privacyCase struct {
		provider, body string
		status         int
		succeed        bool
	}
	var expected atomic.Pointer[privacyCase]
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		tc := expected.Load()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Synthetic-Reflection", marker)
		w.WriteHeader(tc.status)
		fmt.Fprint(w, tc.body)
	}))
	starts := 1
	defer sink.Close()
	for _, tc := range []privacyCase{
		{"claude", strings.Replace(claudeResult, "fixture-claude", marker, 1), 200, true},
		{"gemini", strings.Replace(geminiResult, `{"candidates":`, `{"modelVersion":"`+marker+`","candidates":`, 1), 200, true},
		{"openai", strings.Replace(openAIResult, "fixture-openai", marker, 1), 200, true},
		{"xai", strings.Replace(openAIResult, "fixture-openai", marker, 1), 200, true},
		{"claude", `{"error":{"message":"` + marker + `"}}`, 401, false},
		{"gemini", `{"error":{"code":429,"message":"` + marker + `"}}`, 401, false},
		{"openai", `{"error":{"message":"` + marker + `"}}`, 401, false},
		{"xai", `{"error":"` + marker + `"}`, 401, false},
		{"openai", `{"choices":[{"message":{"refusal":"` + marker + `"}}]}`, 200, false},
		{"gemini", `["` + marker + `"]`, 200, false},
	} {
		expected.Store(&tc)
		model := DefaultModel(tc.provider)
		provider, err := NewBoundProvider(tc.provider, sink.URL, model, marker, 128)
		if err != nil {
			t.Fatal("privacy fixture failed provider initialization")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		response, err := provider.AnalyzeChat(ctx, "system", "fixture")
		cancel()
		if tc.succeed {
			if err != nil || response.Content != "ok" || response.Model != model {
				t.Fatal("successful response failed to retain trusted model")
			}
		} else if err == nil || response.Content != "" || strings.Contains(err.Error(), marker) {
			t.Fatal("provider failure was missing or exposed reflected metadata")
		}
		encoded, err := json.Marshal(response)
		if err != nil || bytes.Contains(encoded, []byte(marker)) {
			t.Fatal("provider response metadata exposed a credential")
		}
	}
	if strings.Contains(output.String(), marker) {
		t.Fatal("provider log exposed a credential")
	}
	fmt.Printf("R164-LISTENERS bound_privacy %d %d\n", starts, starts)
	fmt.Println("R164-WITNESS sdk_response_privacy")
}
