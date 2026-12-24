package services

import (
	"context"
	"encoding/json"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// DiscoveryApplyInput is the payload for POST /api/v1/chats/{id}/discovery/apply.
type DiscoveryApplyInput struct {
	Topics []struct {
		Name              string   `json:"name"`
		Action            string   `json:"action"`
		Keywords          []string `json:"keywords"`
		ExtraInstructions string   `json:"extra_instructions"`
	} `json:"topics"`
	CustomNoise []string `json:"custom_noise"`
}

// DiscoveryService handles initial group discovery and applying proposed rules.
type DiscoveryService struct {
	chats    ports.ChatRepository
	messages ports.MessageRepository
	rules    ports.RuleRepository
	llm      func() ports.LLMGateway
	events   ports.EventPublisher
	newID    func() string
}

func NewDiscoveryService(
	chats ports.ChatRepository,
	messages ports.MessageRepository,
	rules ports.RuleRepository,
	llm func() ports.LLMGateway,
	events ports.EventPublisher,
	newID func() string,
) *DiscoveryService {
	return &DiscoveryService{
		chats:    chats,
		messages: messages,
		rules:    rules,
		llm:      llm,
		events:   events,
		newID:    newID,
	}
}

// RunDiscovery analyzes recent chat messages with the LLM and stores the proposal.
func (s *DiscoveryService) RunDiscovery(ctx context.Context, chatID string) (*domain.DiscoveryProposal, error) {
	chat, err := s.chats.GetByID(ctx, chatID)
	if err != nil {
		return nil, err
	}
	chat.DiscoveryStatus = domain.DiscoveryStatusAnalyzing
	_ = s.chats.Update(ctx, chat)
	s.publishStatus(chat.ID, chat.DiscoveryStatus)

	if s.llm == nil || s.llm() == nil {
		chat.DiscoveryStatus = domain.DiscoveryStatusFailed
		_ = s.chats.Update(ctx, chat)
		s.publishStatus(chat.ID, chat.DiscoveryStatus)
		return nil, domain.ErrLLMNotConfigured
	}

	msgs, err := s.messages.ListRecentByChat(ctx, chatID, 100)
	if err != nil {
		return nil, err
	}
	var sb strings.Builder
	for _, m := range msgs {
		if strings.TrimSpace(m.Body) == "" {
			continue
		}
		sb.WriteString("- ")
		sb.WriteString(m.Body)
		sb.WriteByte('\n')
	}

	proposal, raw, err := s.llm().Discover(ctx, chat.Name, sb.String())
	if err != nil {
		chat.DiscoveryStatus = domain.DiscoveryStatusFailed
		_ = s.chats.Update(ctx, chat)
		s.publishStatus(chat.ID, chat.DiscoveryStatus)
		return nil, err
	}
	if raw == "" {
		b, _ := json.Marshal(proposal)
		raw = string(b)
	}
	chat.DiscoveryStatus = domain.DiscoveryStatusReady
	chat.DiscoveryProposalJSON = &raw
	if err := s.chats.Update(ctx, chat); err != nil {
		return nil, err
	}
	s.publishStatus(chat.ID, chat.DiscoveryStatus)
	return proposal, nil
}

// Apply saves custom noise phrases and creates rules from accepted discovery topics.
func (s *DiscoveryService) Apply(ctx context.Context, chatID string, in DiscoveryApplyInput) error {
	chat, err := s.chats.GetByID(ctx, chatID)
	if err != nil {
		return err
	}
	if len(in.CustomNoise) > 0 {
		chat.CustomNoise = in.CustomNoise
		if err := s.chats.Update(ctx, chat); err != nil {
			return err
		}
	}
	for _, t := range in.Topics {
		action := t.Action
		if action == "" {
			action = domain.AutonomyApproval
		}
		rule := &domain.Rule{
			ID:                  s.newID(),
			CategoryID:          chat.CategoryID,
			Name:                t.Name,
			Enabled:             true,
			Keywords:            t.Keywords,
			RegexPatterns:       []string{},
			DetectDatetime:      true,
			Action:              action,
			RequiredFields:      []string{},
			ConfidenceThreshold: domain.DefaultConfidenceThreshold,
			ExtraInstructions:   t.ExtraInstructions,
		}
		if err := s.rules.Create(ctx, rule); err != nil {
			return err
		}
	}
	return nil
}

func (s *DiscoveryService) publishStatus(chatID, status string) {
	if s.events == nil {
		return
	}
	raw, _ := json.Marshal(map[string]string{
		"chat_id": chatID,
		"status":  status,
	})
	s.events.Publish(domain.SSEEvent{
		ID:   s.newID(),
		Type: domain.SSEEventDiscoveryStatus,
		Data: string(raw),
	})
}
