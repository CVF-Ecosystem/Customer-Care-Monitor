// Package catalog lấy danh sách model đang khả dụng từ nhà cung cấp AI.
//
// Danh sách trả về từ nhà cung cấp cũng là dữ liệu ngoài: tên model được kiểm
// tra dạng thức, số lượng bị giới hạn, và model không dùng được cho việc chấm
// chat (embedding, sinh ảnh, đọc/ghi âm thanh) bị loại bỏ.
package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/ai"
)

const (
	fetchTimeout    = 20 * time.Second
	maxResponseSize = 2 << 20 // 2MB, danh sách model không bao giờ lớn hơn thế
	maxModels       = 200
	maxModelNameLen = 100
)

var validModelID = regexp.MustCompile(`^[a-zA-Z0-9._\-]+$`)

// Model là một lựa chọn hiển thị trong phần cấu hình.
type Model struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Những dòng model không phục vụ việc chấm chat.
var excludedKeywords = []string{
	"embedding", "embed", "imagen", "image-generation", "veo", "aqa",
	"tts", "text-to-speech", "audio", "vision-only", "learnlm",
	"whisper", "dall-e", "moderation", "transcribe", "realtime", "sora",
}

func usableForChat(id string) bool {
	lower := strings.ToLower(id)
	for _, kw := range excludedKeywords {
		if strings.Contains(lower, kw) {
			return false
		}
	}
	return true
}

func validID(id string) bool {
	return id != "" && len(id) <= maxModelNameLen && validModelID.MatchString(id)
}

// Fetch retrieves the catalog from the effective base captured in an ordinary
// settings snapshot.
func Fetch(ctx context.Context, provider, apiKey, effectiveBase string) ([]Model, error) {
	base, err := ai.NormalizeDestination(provider, effectiveBase)
	if err != nil || effectiveBase != base {
		return nil, fmt.Errorf("ai_destination_invalid")
	}
	switch provider {
	case "claude":
		return fetchClaude(ctx, apiKey, base)
	case "gemini":
		return fetchGemini(ctx, apiKey, base)
	case "openai", "xai":
		return fetchOpenAICompatible(ctx, apiKey, base)
	default:
		return nil, fmt.Errorf("ai_destination_invalid")
	}
}

func fetchModelList(ctx context.Context, base, suffix, apiKey string, headers map[string]string) ([]byte, error) {
	if apiKey == "" || strings.IndexFunc(apiKey, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("ai_key_invalid")
	}
	client, err := ai.NewBoundHTTPClient(base, fetchTimeout)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+suffix, nil)
	if err != nil {
		return nil, fmt.Errorf("model_catalog_request_invalid")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("model_catalog_connection_failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("provider_status_%d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil || len(body) > maxResponseSize {
		return nil, fmt.Errorf("model_catalog_response_invalid")
	}
	return body, nil
}

func safeTitle(title, id, apiKey string) string {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > maxModelNameLen || strings.Contains(title, apiKey) ||
		strings.Contains(title, "//") || strings.IndexFunc(title, unicode.IsControl) >= 0 {
		return id
	}
	return title
}

// FetchClaude lấy danh sách model Claude khả dụng với API key đã cho.
func FetchClaude(ctx context.Context, apiKey, baseURL string) ([]Model, error) {
	base, err := ai.NormalizeDestination("claude", baseURL)
	if err != nil {
		return nil, err
	}
	return fetchClaude(ctx, apiKey, base)
}

func fetchClaude(ctx context.Context, apiKey, base string) ([]Model, error) {
	body, err := fetchModelList(ctx, base, "/v1/models?limit=100", apiKey, map[string]string{
		"x-api-key":         apiKey,
		"anthropic-version": "2023-06-01",
	})
	if err != nil {
		return nil, err
	}

	var payload struct {
		Data []struct {
			ID          string    `json:"id"`
			DisplayName string    `json:"display_name"`
			CreatedAt   time.Time `json:"created_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("model_catalog_response_invalid")
	}

	type dated struct {
		Model
		created time.Time
	}
	var items []dated
	for _, m := range payload.Data {
		if !validID(m.ID) || !usableForChat(m.ID) || strings.Contains(m.ID, apiKey) {
			continue
		}
		items = append(items, dated{Model{ID: m.ID, Title: safeTitle(m.DisplayName, m.ID, apiKey)}, m.CreatedAt})
		if len(items) >= maxModels {
			break
		}
	}
	// Model mới nhất lên đầu.
	sort.SliceStable(items, func(i, j int) bool { return items[i].created.After(items[j].created) })

	out := make([]Model, 0, len(items))
	for _, it := range items {
		out = append(out, it.Model)
	}
	return out, nil
}

// FetchGemini lấy danh sách model Gemini khả dụng với API key đã cho.
func FetchGemini(ctx context.Context, apiKey, baseURL string) ([]Model, error) {
	base, err := ai.NormalizeDestination("gemini", baseURL)
	if err != nil {
		return nil, err
	}
	return fetchGemini(ctx, apiKey, base)
}

func fetchGemini(ctx context.Context, apiKey, base string) ([]Model, error) {
	body, err := fetchModelList(ctx, base, "/v1beta/models?pageSize=200", apiKey, map[string]string{
		"x-goog-api-key": apiKey,
	})
	if err != nil {
		return nil, err
	}

	var payload struct {
		Models []struct {
			Name                       string   `json:"name"`
			DisplayName                string   `json:"displayName"`
			SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("model_catalog_response_invalid")
	}

	var out []Model
	for _, m := range payload.Models {
		id := strings.TrimPrefix(m.Name, "models/")
		if len(id) > maxModelNameLen || ai.ValidateModel("gemini", m.Name) != nil ||
			!usableForChat(id) || strings.Contains(m.Name, apiKey) {
			continue
		}
		// Chỉ giữ model sinh nội dung; bỏ embedding và các loại khác.
		if !supports(m.SupportedGenerationMethods, "generateContent") {
			continue
		}
		out = append(out, Model{ID: id, Title: safeTitle(m.DisplayName, id, apiKey)})
		if len(out) >= maxModels {
			break
		}
	}
	// Google không trả ngày tạo; xếp theo tên giảm dần để bản mới lên trước.
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func supports(methods []string, want string) bool {
	for _, m := range methods {
		if m == want {
			return true
		}
	}
	return false
}

// FetchOpenAICompatible lấy danh sách model từ dịch vụ theo chuẩn OpenAI
// (OpenAI, xAI, và các proxy tương thích).
func FetchOpenAICompatible(ctx context.Context, apiKey, baseURL, defaultBaseURL string) ([]Model, error) {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	base, err := ai.NormalizeDestination("openai", baseURL)
	if err != nil {
		return nil, err
	}
	return fetchOpenAICompatible(ctx, apiKey, base)
}

func fetchOpenAICompatible(ctx context.Context, apiKey, base string) ([]Model, error) {
	body, err := fetchModelList(ctx, base, "/models", apiKey, map[string]string{
		"Authorization": "Bearer " + apiKey,
	})
	if err != nil {
		return nil, err
	}

	var payload struct {
		Data []struct {
			ID      string `json:"id"`
			Created int64  `json:"created"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("model_catalog_response_invalid")
	}

	type dated struct {
		Model
		created int64
	}
	var items []dated
	for _, m := range payload.Data {
		if !validID(m.ID) || !usableForChat(m.ID) || strings.Contains(m.ID, apiKey) {
			continue
		}
		items = append(items, dated{Model{ID: m.ID, Title: m.ID}, m.Created})
		if len(items) >= maxModels {
			break
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].created > items[j].created })

	out := make([]Model, 0, len(items))
	for _, it := range items {
		out = append(out, it.Model)
	}
	return out, nil
}

// EnsureContains đảm bảo model đang được chọn luôn có mặt trong danh sách.
//
// Nhà cung cấp gỡ model cũ khỏi danh sách, hoặc bộ lọc loại nó ra, đều khiến ô
// chọn model hiện trống và người đang dùng model đó mất lựa chọn của mình.
func EnsureContains(models []Model, currentID string) []Model {
	if currentID == "" {
		return models
	}
	for _, m := range models {
		if m.ID == currentID {
			return models
		}
	}
	// Đặt lên đầu để người dùng thấy ngay model mình đang dùng.
	return append([]Model{{ID: currentID, Title: currentID + " (đang dùng)"}}, models...)
}
