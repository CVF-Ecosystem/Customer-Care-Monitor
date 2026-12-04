package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/ai/catalog"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/aisettings"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/gin-gonic/gin"
)

// Danh sách model đổi rất hiếm, nên bản lưu dùng được cả ngày.
const modelCacheTTL = 24 * time.Hour

type modelListResponse struct {
	Revision  string          `json:"ai_config_revision"`
	Provider  string          `json:"provider"`
	Models    []catalog.Model `json:"models"`
	Source    string          `json:"source"` // provider | cache | static
	FetchedAt string          `json:"fetched_at,omitempty"`
	Message   string          `json:"message,omitempty"`
}

// Danh sách dự phòng khi chưa từng lấy được từ nhà cung cấp.
var staticClaudeModels = []catalog.Model{
	{ID: "claude-sonnet-5", Title: "Claude Sonnet 5 (Khuyến nghị)"},
	{ID: "claude-haiku-4-5", Title: "Claude Haiku 4.5 (Nhanh & rẻ)"},
	{ID: "claude-opus-5", Title: "Claude Opus 5 (Mạnh nhất)"},
	{ID: "claude-sonnet-4-6", Title: "Claude Sonnet 4.6 (Thế hệ cũ)"},
	{ID: "claude-opus-4-6", Title: "Claude Opus 4.6 (Thế hệ cũ)"},
}

var staticGeminiModels = []catalog.Model{
	{ID: "gemini-3.8-flash", Title: "Gemini 3.8 Flash (Khuyến nghị)"},
	{ID: "gemini-3.1-flash-lite", Title: "Gemini 3.1 Flash Lite (Nhanh & rẻ nhất)"},
	{ID: "gemini-3.5-flash-lite", Title: "Gemini 3.5 Flash Lite (Rẻ)"},
	{ID: "gemini-3.5-flash", Title: "Gemini 3.5 Flash (Mạnh hơn)"},
	{ID: "gemini-2.5-pro", Title: "Gemini 2.5 Pro (Thế hệ cũ)"},
	{ID: "gemini-2.5-flash", Title: "Gemini 2.5 Flash (Thế hệ cũ)"},
}

var staticOpenAIModels = []catalog.Model{
	{ID: "gpt-5", Title: "GPT-5 (Khuyến nghị)"},
	{ID: "gpt-5-mini", Title: "GPT-5 mini (Nhanh & rẻ)"},
	{ID: "o3", Title: "o3 (Suy luận sâu)"},
}

var staticXAIModels = []catalog.Model{
	{ID: "grok-4", Title: "Grok 4 (Khuyến nghị)"},
	{ID: "grok-3", Title: "Grok 3 (Thế hệ cũ)"},
}

func staticModels(provider string) []catalog.Model {
	switch provider {
	case "gemini":
		return staticGeminiModels
	case "openai":
		return staticOpenAIModels
	case "xai":
		return staticXAIModels
	default:
		return staticClaudeModels
	}
}

type modelCache struct {
	Revision  string          `json:"revision"`
	Provider  string          `json:"provider"`
	Endpoint  string          `json:"endpoint"`
	Models    []catalog.Model `json:"models"`
	FetchedAt time.Time       `json:"fetched_at"`
}

func safeCatalogModels(models []catalog.Model, credential string) []catalog.Model {
	safe := make([]catalog.Model, 0, len(models))
	for _, model := range models {
		if model.ID == "" || strings.Contains(model.ID, credential) {
			continue
		}
		if strings.Contains(model.Title, credential) {
			model.Title = model.ID
		}
		safe = append(safe, catalog.Model{ID: model.ID, Title: model.Title})
	}
	return safe
}

func catalogReply(snapshot aisettings.Snapshot, models []catalog.Model, source string, fetched time.Time) modelListResponse {
	provider := snapshot.Provider
	if provider == "" {
		provider = "claude"
	}
	reply := modelListResponse{Revision: snapshot.Revision, Provider: provider, Source: source,
		Models: catalog.EnsureContains(models, snapshot.Model)}
	if credential, err := snapshot.Credential(); err == nil {
		reply.Models = safeCatalogModels(reply.Models, credential)
	}
	if !fetched.IsZero() {
		reply.FetchedAt = fetched.Format(time.RFC3339)
	}
	return reply
}

// ListAIModels returns a same-revision cache or fetches using the captured settings.
func ListAIModels(c *gin.Context) {
	snapshot, err := readAISettings(c)
	if err != nil {
		writeAISettingsError(c, err)
		return
	}
	credential, err := snapshot.Credential()
	if err == nil {
		var cached modelCache
		if json.Unmarshal([]byte(snapshot.Cache()), &cached) == nil && cached.Revision == snapshot.Revision &&
			cached.Provider == snapshot.Provider && cached.Endpoint == snapshot.EffectiveBaseURL && !cached.FetchedAt.IsZero() {
			if time.Since(cached.FetchedAt) >= modelCacheTTL {
				go refreshModelsInBackground(snapshot, credential)
			}
			c.JSON(http.StatusOK, catalogReply(snapshot, cached.Models, "cache", cached.FetchedAt))
			return
		}
		reply, err := fetchAndPublishModels(c.Request.Context(), snapshot, credential)
		if err == nil {
			c.JSON(http.StatusOK, reply)
			return
		}
	}
	reply := catalogReply(snapshot, staticModels(snapshot.Provider), "static", time.Time{})
	reply.Message = "Chưa lấy được danh sách từ nhà cung cấp, đang hiển thị danh sách có sẵn"
	c.JSON(http.StatusOK, reply)
}

func RefreshAIModels(c *gin.Context) {
	snapshot, err := readAISettings(c)
	if err != nil {
		writeAISettingsError(c, err)
		return
	}
	credential, err := snapshot.Credential()
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "ai_destination_key_required", "ai_config_revision": snapshot.Revision})
		return
	}
	reply, err := fetchAndPublishModels(c.Request.Context(), snapshot, credential)
	if err != nil {
		code, message := classifyProviderError(err)
		if code == "test_failed" {
			code = "model_list_failed"
			message = "Không lấy được danh sách model từ nhà cung cấp"
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": code, "message": message, "ai_config_revision": snapshot.Revision})
		return
	}
	c.JSON(http.StatusOK, reply)
}

func refreshModelsInBackground(snapshot aisettings.Snapshot, credential string) {
	defer func() {
		if recover() != nil {
			log.Print("[ai] background catalog refresh stopped")
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = fetchAndPublishModels(ctx, snapshot, credential)
}

func fetchAndPublishModels(ctx context.Context, snapshot aisettings.Snapshot, credential string) (modelListResponse, error) {
	fetched, err := catalog.Fetch(ctx, snapshot.Provider, credential, snapshot.EffectiveBaseURL)
	if err != nil {
		return modelListResponse{}, err
	}
	fetched = safeCatalogModels(fetched, credential)
	now := time.Now().UTC()
	payload, err := json.Marshal(modelCache{Revision: snapshot.Revision, Provider: snapshot.Provider,
		Endpoint: snapshot.EffectiveBaseURL, Models: fetched, FetchedAt: now})
	published := false
	if err == nil {
		published, _ = aisettings.PublishCache(ctx, db.DB, snapshot, string(payload))
	}
	if !published {
		now = time.Time{}
	}
	return catalogReply(snapshot, fetched, "provider", now), nil
}
