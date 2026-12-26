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

const defaultAnthropicBaseURL = "https://api.anthropic.com"
const anthropicAPIVersion = "2026-10-21"

// AnthropicAdapter calls Anthropic Messages API (2026-10-21) using output_config.format.
// NON-NEGOTIABLE: NEVER sends temperature, top_p, or top_k; validates stop_reason == "end_turn".
type AnthropicAdapter struct {
	model      string
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

var _ ports.LLMGateway = (*AnthropicAdapter)(nil)

func NewAnthropicAdapter(cfg domain.LLMSettings) *AnthropicAdapter {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultAnthropicBaseURL
	}
	model := cfg.Model
	if model == "" {
		model = "claude-sonnet-4-5"
	}
	return &AnthropicAdapter{
		model:      model,
		apiKey:     cfg.APIKey,
		baseURL:    base,
		httpClient: &http.Client{Timeout: domain.LLMTimeout},
	}
}

func (a *AnthropicAdapter) Provider() string { return domain.LLMProviderAnthropic }
func (a *AnthropicAdapter) Model() string    { return a.model }

func (a *AnthropicAdapter) Analyze(ctx context.Context, req ports.LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error) {
	schema, err := ReflectSchema[domain.LLMAnalysis]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildPrompt(req)
	raw, err := a.complete(ctx, sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeAnalysis(raw)
	return out, raw, err
}

func (a *AnthropicAdapter) Discover(ctx context.Context, groupName, categoryAutonomy, sampleMessages string) (*domain.DiscoveryProposal, string, error) {
	schema, err := ReflectSchema[domain.DiscoveryProposal]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildDiscoveryPrompt(groupName, categoryAutonomy, sampleMessages)
	raw, err := a.complete(ctx, sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeDiscovery(raw)
	return out, raw, err
}

func (a *AnthropicAdapter) Ping(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	body := map[string]any{
		"model":      a.model,
		"max_tokens": 16,
		"messages": []map[string]string{
			{"role": "user", "content": "ping"},
		},
	}
	if _, err := a.doRequest(ctx, body); err != nil {
		return time.Since(start), err
	}
	return time.Since(start), nil
}

func (a *AnthropicAdapter) complete(ctx context.Context, systemPrompt, userPrompt string, schema map[string]any) (string, error) {
	// Intentionally omits temperature, top_p, and top_k (HTTP 400 on Anthropic API 2026-10-21).
	body := map[string]any{
		"model":      a.model,
		"max_tokens": domain.LLMMaxOutputTokens,
		"system":     systemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": userPrompt},
		},
		"output_config": map[string]any{
			"format": map[string]any{
				"type":   "json_schema",
				"schema": schema,
			},
		},
	}
	resp, err := a.doRequest(ctx, body)
	if err != nil {
		return "", err
	}
	switch resp.StopReason {
	case "refusal":
		return "", domain.ErrLLMRefusal
	case "max_tokens":
		return "", domain.ErrLLMTruncated
	case "end_turn":
		// valid
	default:
		return "", fmt.Errorf("%w: unexpected stop_reason %q", domain.ErrLLMRefusal, resp.StopReason)
	}
	var text strings.Builder
	for _, block := range resp.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	return text.String(), nil
}

type anthropicResponse struct {
	StopReason string `json:"stop_reason"`
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func (a *AnthropicAdapter) doRequest(ctx context.Context, payload map[string]any) (*anthropicResponse, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/v1/messages", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("anthropic-version", anthropicAPIVersion)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("anthropic HTTP %d: %s", resp.StatusCode, string(data))
	}
	var out anthropicResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("anthropic decode: %w", err)
	}
	return &out, nil
}
