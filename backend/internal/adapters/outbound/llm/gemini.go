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

const defaultGeminiBaseURL = "https://generativelanguage.googleapis.com"

// GeminiAdapter calls Gemini API with response_mime_type=application/json, response_schema,
// and low thinkingLevel.
type GeminiAdapter struct {
	model      string
	apiKey     string
	baseURL    string
	httpClient *http.Client
	limiter    *PacingLimiter
}

var _ ports.LLMGateway = (*GeminiAdapter)(nil)

func NewGeminiAdapter(cfg domain.LLMSettings) *GeminiAdapter {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultGeminiBaseURL
	}
	model := cfg.Model
	if model == "" {
		model = "gemini-3.5-flash-lite"
	}
	limits := LookupGeminiRateLimit(model)
	return &GeminiAdapter{
		model:      model,
		apiKey:     cfg.APIKey,
		baseURL:    base,
		httpClient: &http.Client{Timeout: domain.LLMTimeout},
		limiter:    NewPacingLimiter(limits.MinInterval),
	}
}

func (g *GeminiAdapter) Provider() string { return domain.LLMProviderGemini }
func (g *GeminiAdapter) Model() string    { return g.model }

func (g *GeminiAdapter) Analyze(ctx context.Context, req ports.LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error) {
	schema, err := ReflectSchema[domain.LLMAnalysis]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildPrompt(req)
	raw, err := g.complete(ctx, sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeAnalysis(raw)
	return out, raw, err
}

func (g *GeminiAdapter) Discover(ctx context.Context, groupName, categoryAutonomy, sampleMessages string) (*domain.DiscoveryProposal, string, error) {
	schema, err := ReflectSchema[domain.DiscoveryProposal]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildDiscoveryPrompt(groupName, categoryAutonomy, sampleMessages)
	raw, err := g.complete(ctx, sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeDiscovery(raw)
	return out, raw, err
}

func (g *GeminiAdapter) Ping(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	pingCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	body := map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": "hi"}}},
		},
		"generationConfig": map[string]any{
			"maxOutputTokens": 8,
		},
	}
	if _, err := g.doSingleRequest(pingCtx, body); err != nil {
		return time.Since(start), err
	}
	return time.Since(start), nil
}

func (g *GeminiAdapter) complete(ctx context.Context, sys, usr string, schema map[string]any) (string, error) {
	body := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]string{{"text": sys}},
		},
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": usr}}},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"responseSchema":   SanitizeGeminiSchema(schema),
			"maxOutputTokens":  domain.LLMMaxOutputTokens,
			"thinkingConfig": map[string]any{
				"thinkingLevel": "low",
			},
		},
	}
	resp, err := g.doRequest(ctx, body)
	if err != nil {
		return "", err
	}
	if len(resp.Candidates) == 0 {
		return "", domain.ErrLLMRefusal
	}
	cand := resp.Candidates[0]
	switch cand.FinishReason {
	case "SAFETY", "RECITATION", "PROHIBITED_CONTENT", "SPII", "BLOCKLIST":
		return "", domain.ErrLLMRefusal
	case "MAX_TOKENS":
		return "", domain.ErrLLMTruncated
	}
	var text strings.Builder
	for _, p := range cand.Content.Parts {
		text.WriteString(p.Text)
	}
	return text.String(), nil
}

type geminiResponse struct {
	Candidates []struct {
		FinishReason string `json:"finishReason"`
		Content      struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func (g *GeminiAdapter) doRequest(ctx context.Context, payload map[string]any) (*geminiResponse, error) {
	return DoWithRetry(ctx, g.limiter, defaultRetryConfig(), func(attemptCtx context.Context) (*geminiResponse, error) {
		return g.doSingleRequest(attemptCtx, payload)
	})
}

func (g *GeminiAdapter) doSingleRequest(ctx context.Context, payload map[string]any) (*geminiResponse, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent", g.baseURL, g.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if g.apiKey != "" {
		req.Header.Set("x-goog-api-key", g.apiKey)
	}
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, &HTTPStatusError{
			Provider:   "gemini",
			StatusCode: resp.StatusCode,
			Body:       string(data),
			RetryAfter: ParseRetryAfter(resp.Header.Get("Retry-After")),
		}
	}
	var out geminiResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("gemini decode: %w", err)
	}
	return &out, nil
}

// SanitizeGeminiSchema strips JSON Schema keywords rejected by Gemini v1beta responseSchema.
func SanitizeGeminiSchema(node any) any {
	switch v := node.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, val := range v {
			switch k {
			case "$schema", "$id", "$defs", "additionalProperties":
				continue
			default:
				out[k] = SanitizeGeminiSchema(val)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, val := range v {
			out[i] = SanitizeGeminiSchema(val)
		}
		return out
	default:
		return node
	}
}
