package services

import (
	"context"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// DryRunService simulates Levels 0 and 2 on recent chat messages.
// NON-NEGOTIABLE: DryRunService NEVER calls the LLM.
type DryRunService struct {
	rules    ports.RuleRepository
	chats    ports.ChatRepository
	messages ports.MessageRepository
	filter   *HeuristicFilter
	scorer   *DeterministicScorer
}

func NewDryRunService(
	rules ports.RuleRepository,
	chats ports.ChatRepository,
	messages ports.MessageRepository,
	filter *HeuristicFilter,
	scorer *DeterministicScorer,
) *DryRunService {
	return &DryRunService{
		rules:    rules,
		chats:    chats,
		messages: messages,
		filter:   filter,
		scorer:   scorer,
	}
}

// Run evaluates the given rule against recent messages of chatID without calling any LLM.
func (s *DryRunService) Run(ctx context.Context, ruleID, chatID string, limit int) (domain.DryRunResult, error) {
	rule, err := s.rules.GetByID(ctx, ruleID)
	if err != nil {
		return domain.DryRunResult{}, err
	}
	chat, err := s.chats.GetByID(ctx, chatID)
	if err != nil {
		return domain.DryRunResult{}, err
	}
	msgs, err := s.messages.ListRecentByChat(ctx, chatID, limit)
	if err != nil {
		return domain.DryRunResult{}, err
	}

	result := domain.DryRunResult{
		Matches: make([]domain.DryRunMatch, 0),
	}
	result.Funnel.Total = len(msgs)
	ruleSlice := []domain.Rule{*rule}

	for _, m := range msgs {
		if s.filter.IsNoise(m.Body, m.HasImage, chat.CustomNoise) {
			result.Funnel.Noise++
			continue
		}
		result.Funnel.Passed++
		score := s.scorer.Score(ctx, m, ruleSlice, false)
		if score.Total >= domain.MinScoreForLLM {
			result.Funnel.Matched++
			result.Matches = append(result.Matches, domain.DryRunMatch{
				MessageID: m.ID,
				Body:      m.Body,
				Weight:    score.Total,
			})
		}
	}
	return result, nil
}
