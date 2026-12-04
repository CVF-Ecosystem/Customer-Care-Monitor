package ai

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/genai"
)

type GeminiProvider struct {
	apiKey  string
	model   string
	baseURL string
}

func NewGeminiProvider(apiKey, model string, baseURL string) *GeminiProvider {
	if model == "" {
		model = DefaultModel("gemini")
	}
	return &GeminiProvider{
		apiKey:  apiKey,
		model:   model,
		baseURL: baseURL,
	}
}

func (g *GeminiProvider) AnalyzeChat(ctx context.Context, systemPrompt string, chatTranscript string) (AIResponse, error) {
	base, httpClient, err := ordinaryClient("gemini", g.baseURL, g.model, g.apiKey)
	if err != nil {
		return AIResponse{}, err
	}
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:     g.apiKey,
		Backend:    genai.BackendGeminiAPI,
		HTTPClient: httpClient,
		HTTPOptions: genai.HTTPOptions{
			BaseURL:    base,
			APIVersion: "v1beta",
		},
	})
	if err != nil {
		return AIResponse{}, providerRequestError(err)
	}

	return withRetry(ctx, "gemini", func() (AIResponse, error) {
		result, err := client.Models.GenerateContent(ctx, g.model, genai.Text(chatTranscript), &genai.GenerateContentConfig{
			SystemInstruction: genai.NewContentFromText(systemPrompt, "user"),
		})
		if err != nil {
			// The bound transport withholds error bodies so Code comes
			// from HTTP status instead of provider-controlled JSON.
			var providerErr genai.APIError
			if errors.As(err, &providerErr) {
				return AIResponse{}, providerStatusError(providerErr.Code)
			}
			return AIResponse{}, providerRequestError(err)
		}

		text := result.Text()
		if text == "" {
			return AIResponse{}, fmt.Errorf("gemini api returned empty content")
		}

		aiResp := AIResponse{
			Content:  text,
			Model:    ordinaryResponseModel("gemini", g.model, g.apiKey),
			Provider: "gemini",
		}
		if result.UsageMetadata != nil {
			aiResp.InputTokens = int(result.UsageMetadata.PromptTokenCount)
			aiResp.OutputTokens = int(result.UsageMetadata.CandidatesTokenCount)
		}
		aiResp.UsagePresence = geminiUsagePresence(result)

		return aiResp, nil
	})
}

func (g *GeminiProvider) AnalyzeChatBatch(ctx context.Context, systemPrompt string, items []BatchItem) (AIResponse, error) {
	batchPrompt := WrapBatchPrompt(systemPrompt, len(items))
	batchTranscript := FormatBatchTranscript(items)
	return g.AnalyzeChat(ctx, batchPrompt, batchTranscript)
}
