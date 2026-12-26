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

const defaultOllamaBaseURL = "http://localhost:11434"

// OllamaAdapter calls local Ollama /api/chat with strict JSON Schema in format.
type OllamaAdapter struct {
	model      string
	baseURL    string
	httpClient *http.Client
}

var _ ports.LLMGateway = (*OllamaAdapter)(nil)

func NewOllamaAdapter(cfg domain.LLMSettings) *OllamaAdapter {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultOllamaBaseURL
	}
	model := cfg.Model
	if model == "" {
		model = "llama3.2"
	}
	return &OllamaAdapter{
		model:      model,
		baseURL:    base,
		httpClient: &http.Client{Timeout: domain.LLMTimeout},
	}
}

func (o *OllamaAdapter) Provider() string { return domain.LLMProviderOllama }
func (o *OllamaAdapter) Model() string    { return o.model }

func (o *OllamaAdapter) Analyze(ctx context.Context, req ports.LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error) {
	schema, err := ReflectSchema[domain.LLMAnalysis]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildPrompt(req)
	raw, err := o.complete(ctx, sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeAnalysis(raw)
	return out, raw, err
}

func (o *OllamaAdapter) Discover(ctx context.Context, groupName, categoryAutonomy, sampleMessages string) (*domain.DiscoveryProposal, string, error) {
	schema, err := ReflectSchema[domain.DiscoveryProposal]()
	if err != nil {
		return nil, "", err
	}
	sys, usr := BuildDiscoveryPrompt(groupName, categoryAutonomy, sampleMessages)
	raw, err := o.complete(ctx, sys, usr, schema)
	if err != nil {
		return nil, raw, err
	}
	out, err := DecodeDiscovery(raw)
	return out, raw, err
}

func (o *OllamaAdapter) Ping(ctx context.Context) (time.Duration, error) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+"/api/tags", nil)
	if err != nil {
		return time.Since(start), err
	}
	resp, err := o.httpClient.Do(req)
	if err != nil {
		return time.Since(start), err
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return time.Since(start), fmt.Errorf("ollama HTTP %d", resp.StatusCode)
	}
	return time.Since(start), nil
}

func (o *OllamaAdapter) complete(ctx context.Context, sys, usr string, schema map[string]any) (string, error) {
	body := map[string]any{
		"model":  o.model,
		"stream": false,
		"format": schema,
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": usr},
		},
	}
	b, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/chat", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("ollama HTTP %d: %s", resp.StatusCode, string(data))
	}
	var out struct {
		DoneReason string `json:"done_reason"`
		Message    struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("ollama decode: %w", err)
	}
	if out.DoneReason == "length" {
		return "", domain.ErrLLMTruncated
	}
	return out.Message.Content, nil
}
