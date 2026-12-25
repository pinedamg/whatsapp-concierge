package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
)

// LLMModelInfo describes an available model returned by a provider API,
// enriched with documented rate limits when available.
type LLMModelInfo struct {
	ID               string `json:"id"`
	DisplayName      string `json:"display_name"`
	InputTokenLimit  int    `json:"input_token_limit"`
	OutputTokenLimit int    `json:"output_token_limit"`
	RPM              int    `json:"rpm"`
	TPM              int    `json:"tpm"`
	RPD              int    `json:"rpd"`
	LimitsNote       string `json:"limits_note"`
}

// ListModels queries the provider's live model catalog to validate credentials
// and return selectable models with rate-limit metadata.
func ListModels(ctx context.Context, cfg domain.LLMSettings) ([]LLMModelInfo, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	client := &http.Client{Timeout: domain.LLMTimeout}
	switch provider {
	case domain.LLMProviderGemini:
		return listGeminiModels(ctx, client, cfg)
	case domain.LLMProviderOpenAI:
		return listOpenAIModels(ctx, client, cfg)
	case domain.LLMProviderAnthropic:
		return listAnthropicModels(ctx, client, cfg)
	case domain.LLMProviderOllama:
		return listOllamaModels(ctx, client, cfg)
	default:
		return nil, domain.ErrLLMNotConfigured
	}
}

func listGeminiModels(ctx context.Context, client *http.Client, cfg domain.LLMSettings) ([]LLMModelInfo, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, domain.ErrLLMNotConfigured
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultGeminiBaseURL
	}
	url := fmt.Sprintf("%s/v1beta/models?key=%s", base, cfg.APIKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, &HTTPStatusError{Provider: "gemini", StatusCode: resp.StatusCode, Body: string(data)}
	}
	var payload struct {
		Models []struct {
			Name                       string   `json:"name"`
			DisplayName                string   `json:"displayName"`
			InputTokenLimit            int      `json:"inputTokenLimit"`
			OutputTokenLimit           int      `json:"outputTokenLimit"`
			SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("gemini list models decode: %w", err)
	}
	out := make([]LLMModelInfo, 0, len(payload.Models))
	for _, m := range payload.Models {
		if !supportsMethod(m.SupportedGenerationMethods, "generateContent") {
			continue
		}
		id := strings.TrimPrefix(m.Name, "models/")
		limits := LookupGeminiRateLimit(id)
		name := strings.TrimSpace(m.DisplayName)
		if name == "" {
			name = id
		}
		out = append(out, LLMModelInfo{
			ID:               id,
			DisplayName:      name,
			InputTokenLimit:  m.InputTokenLimit,
			OutputTokenLimit: m.OutputTokenLimit,
			RPM:              limits.RPM,
			TPM:              limits.TPM,
			RPD:              limits.RPD,
			LimitsNote:       limits.Notes,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].RPD != out[j].RPD {
			return out[i].RPD > out[j].RPD
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func listOpenAIModels(ctx context.Context, client *http.Client, cfg domain.LLMSettings) ([]LLMModelInfo, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, domain.ErrLLMNotConfigured
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://api.openai.com"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, &HTTPStatusError{Provider: "openai", StatusCode: resp.StatusCode, Body: string(data)}
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("openai list models decode: %w", err)
	}
	out := make([]LLMModelInfo, 0, len(payload.Data))
	for _, m := range payload.Data {
		out = append(out, LLMModelInfo{
			ID:          m.ID,
			DisplayName: m.ID,
			LimitsNote:  "Ver límites en panel del proveedor",
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func listAnthropicModels(ctx context.Context, client *http.Client, cfg domain.LLMSettings) ([]LLMModelInfo, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, domain.ErrLLMNotConfigured
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = defaultAnthropicBaseURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("anthropic-version", anthropicAPIVersion)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, &HTTPStatusError{Provider: "anthropic", StatusCode: resp.StatusCode, Body: string(data)}
	}
	var payload struct {
		Data []struct {
			ID          string `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("anthropic list models decode: %w", err)
	}
	out := make([]LLMModelInfo, 0, len(payload.Data))
	for _, m := range payload.Data {
		name := strings.TrimSpace(m.DisplayName)
		if name == "" {
			name = m.ID
		}
		out = append(out, LLMModelInfo{
			ID:          m.ID,
			DisplayName: name,
			LimitsNote:  "Ver límites en Anthropic Console",
		})
	}
	return out, nil
}

func listOllamaModels(ctx context.Context, client *http.Client, cfg domain.LLMSettings) ([]LLMModelInfo, error) {
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "http://localhost:11434"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, &HTTPStatusError{Provider: "ollama", StatusCode: resp.StatusCode, Body: string(data)}
	}
	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("ollama list models decode: %w", err)
	}
	out := make([]LLMModelInfo, 0, len(payload.Models))
	for _, m := range payload.Models {
		out = append(out, LLMModelInfo{
			ID:          m.Name,
			DisplayName: m.Name,
			LimitsNote:  "Local (sin cuota remota)",
		})
	}
	return out, nil
}

func supportsMethod(methods []string, want string) bool {
	for _, m := range methods {
		if m == want {
			return true
		}
	}
	return false
}
