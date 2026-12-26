package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

const defaultOpenAIBaseURL = "https://api.openai.com/v1"

// OpenAICompatAdapter supports OpenAI and compatible endpoints (OpenRouter, Groq, etc.).
type OpenAICompatAdapter struct {
	model      string
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

var _ ports.LLMGateway = (*OpenAICompatAdapter)(nil)

func NewOpenAICompatAdapter(cfg domain.LLMSettings) *OpenAICompatAdapter {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultOpenAIBaseURL
	}
	model := cfg.Model
	if model == "" {
		model = "gpt-4.1-mini"
	}
	return &OpenAICompatAdapter{
		model:      model,
		apiKey:     cfg.APIKey,
		baseURL:    base,
		httpClient: &http.Client{Timeout: domain.LLMTimeout},
	}
}

func (o *OpenAICompatAdapter) Provider() string { return domain.LLMProviderOpenAI }
func (o *OpenAICompatAdapter) Model() string    { return o.model }

func (o *OpenAICompatAdapter) Analyze(ctx context.Context, req ports.LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error) {
	schema, err := ReflectSchema[domain.LLMAnalysis]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildPrompt(req)
	raw, err := o.complete(ctx, "llm_analysis", sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeAnalysis(raw)
	return out, raw, err
}

func (o *OpenAICompatAdapter) Discover(ctx context.Context, groupName, categoryAutonomy, sampleMessages string) (*domain.DiscoveryProposal, string, error) {
	schema, err := ReflectSchema[domain.DiscoveryProposal]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildDiscoveryPrompt(groupName, categoryAutonomy, sampleMessages)
	raw, err := o.complete(ctx, "discovery_proposal", sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeDiscovery(raw)
	return out, raw, err
}

func (o *OpenAICompatAdapter) Ping(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	body := map[string]any{
		"model":      o.model,
		"max_tokens": 8,
		"messages": []map[string]string{
			{"role": "user", "content": "ping"},
		},
	}
	if _, err := o.doRequest(ctx, body); err != nil {
		return time.Since(start), err
	}
	return time.Since(start), nil
}

func (o *OpenAICompatAdapter) complete(ctx context.Context, schemaName, sys, usr string, schema map[string]any) (string, error) {
	body := map[string]any{
		"model":      o.model,
		"max_tokens": domain.LLMMaxOutputTokens,
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": usr},
		},
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   schemaName,
				"strict": true,
				"schema": schema,
			},
		},
	}
	resp, err := o.doRequest(ctx, body)
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", domain.ErrLLMRefusal
	}
	choice := resp.Choices[0]
	if choice.Message.Refusal != "" || choice.FinishReason == "content_filter" {
		return "", domain.ErrLLMRefusal
	}
	if choice.FinishReason == "length" {
		return "", domain.ErrLLMTruncated
	}
	return choice.Message.Content, nil
}

type openAIResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
			Refusal string `json:"refusal"`
		} `json:"message"`
	} `json:"choices"`
}

func (o *OpenAICompatAdapter) doRequest(ctx context.Context, payload map[string]any) (*openAIResponse, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if o.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+o.apiKey)
	}
	resp, err := o.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("openai HTTP %d: %s", resp.StatusCode, string(data))
	}
	var out openAIResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("openai decode: %w", err)
	}
	return &out, nil
}
