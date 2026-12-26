package llm

import (
	"context"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// UnconfiguredAdapter is returned when no LLM provider is configured.
type UnconfiguredAdapter struct{}

var _ ports.LLMGateway = (*UnconfiguredAdapter)(nil)

func (UnconfiguredAdapter) Provider() string { return "" }
func (UnconfiguredAdapter) Model() string    { return "" }
func (UnconfiguredAdapter) Analyze(_ context.Context, _ ports.LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error) {
	return nil, "", domain.ErrLLMNotConfigured
}
func (UnconfiguredAdapter) Discover(_ context.Context, _, _, _ string) (*domain.DiscoveryProposal, string, error) {
	return nil, "", domain.ErrLLMNotConfigured
}
func (UnconfiguredAdapter) Ping(_ context.Context) (time.Duration, error) {
	return 0, domain.ErrLLMNotConfigured
}

// NewFromSettings builds the appropriate LLMGateway for the given settings.
func NewFromSettings(cfg domain.LLMSettings) ports.LLMGateway {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	switch provider {
	case domain.LLMProviderGemini:
		if strings.TrimSpace(cfg.APIKey) == "" {
			return UnconfiguredAdapter{}
		}
		return NewGeminiAdapter(cfg)
	case domain.LLMProviderOpenAI:
		if strings.TrimSpace(cfg.APIKey) == "" {
			return UnconfiguredAdapter{}
		}
		return NewOpenAICompatAdapter(cfg)
	case domain.LLMProviderAnthropic:
		if strings.TrimSpace(cfg.APIKey) == "" {
			return UnconfiguredAdapter{}
		}
		return NewAnthropicAdapter(cfg)
	case domain.LLMProviderOllama:
		return NewOllamaAdapter(cfg)
	default:
		return UnconfiguredAdapter{}
	}
}
