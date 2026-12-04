package ai

import (
	"context"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type ClaudeProvider struct {
	apiKey    string
	model     string
	maxTokens int
	baseURL   string
}

func NewClaudeProvider(apiKey, model string, maxTokens int, baseURL string) *ClaudeProvider {
	if model == "" {
		model = DefaultModel("claude")
	}
	if maxTokens <= 0 {
		maxTokens = 16384
	}
	return &ClaudeProvider{
		apiKey:    apiKey,
		model:     model,
		maxTokens: maxTokens,
		baseURL:   baseURL,
	}
}

func (c *ClaudeProvider) AnalyzeChat(ctx context.Context, systemPrompt string, chatTranscript string) (AIResponse, error) {
	base, httpClient, err := ordinaryClient("claude", c.baseURL, c.model, c.apiKey)
	if err != nil {
		return AIResponse{}, err
	}
	client := anthropic.NewClient(
		option.WithBaseURL(base+"/"),
		option.WithAPIKey(c.apiKey),
		option.WithHTTPClient(httpClient),
		option.WithHeaderDel("Authorization"),
	)
	return withRetry(ctx, "claude", func() (AIResponse, error) {
		var wireResponse *http.Response
		message, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.Model(c.model),
			MaxTokens: int64(c.maxTokens),
			System: []anthropic.TextBlockParam{
				{Text: systemPrompt},
			},
			Messages: []anthropic.MessageParam{
				anthropic.NewUserMessage(anthropic.NewTextBlock(chatTranscript)),
			},
		}, option.WithResponseInto(&wireResponse))
		if wireResponse != nil && (wireResponse.StatusCode < 200 || wireResponse.StatusCode >= 300) {
			return AIResponse{}, providerStatusError(wireResponse.StatusCode)
		}
		if err != nil {
			return AIResponse{}, providerRequestError(err)
		}

		// Extract text from response content blocks
		var text string
		for _, block := range message.Content {
			if block.Type == "text" {
				text = block.Text
				break
			}
		}
		if text == "" {
			return AIResponse{}, fmt.Errorf("claude api returned empty content")
		}

		return AIResponse{
			Content:       text,
			InputTokens:   int(message.Usage.InputTokens),
			OutputTokens:  int(message.Usage.OutputTokens),
			UsagePresence: anthropicUsagePresence(message),
			Model:         ordinaryResponseModel("claude", c.model, c.apiKey),
			Provider:      "claude",
		}, nil
	})
}

func (c *ClaudeProvider) AnalyzeChatBatch(ctx context.Context, systemPrompt string, items []BatchItem) (AIResponse, error) {
	batchPrompt := WrapBatchPrompt(systemPrompt, len(items))
	batchTranscript := FormatBatchTranscript(items)
	return c.AnalyzeChat(ctx, batchPrompt, batchTranscript)
}
