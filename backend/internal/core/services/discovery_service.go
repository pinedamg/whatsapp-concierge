package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// DiscoveryTopicInput is a topic accepted/edited by the user in discovery apply/preview.
type DiscoveryTopicInput struct {
	Name              string   `json:"name"`
	Action            string   `json:"action"`
	Keywords          []string `json:"keywords"`
	RequiredFields    []string `json:"required_fields"`
	ExtraInstructions string   `json:"extra_instructions"`
}

// DiscoveryApplyInput is the payload for POST /api/v1/chats/{id}/discovery/apply and preview.
type DiscoveryApplyInput struct {
	Topics      []DiscoveryTopicInput `json:"topics"`
	CustomNoise []string              `json:"custom_noise"`
}

// DiscoveryPreviewTopic reports deterministic Level 0+2 match counts and noise conflicts.
type DiscoveryPreviewTopic struct {
	Name         string   `json:"name"`
	MatchedCount int      `json:"matched_count"`
	Conflicts    []string `json:"conflicts"`
}

// DiscoveryPreviewResult is the $0 dry-run preview response before applying a proposal.
type DiscoveryPreviewResult struct {
	TotalMessages int                     `json:"total_messages"`
	NoiseCount    int                     `json:"noise_count"`
	Topics        []DiscoveryPreviewTopic `json:"topics"`
}

// DiscoveryService handles initial group discovery, $0 preview, and idempotent rule application.
type DiscoveryService struct {
	chats       ports.ChatRepository
	categories  ports.CategoryRepository
	messages    ports.MessageRepository
	rules       ports.RuleRepository
	filter      *HeuristicFilter
	scorer      *DeterministicScorer
	llm         func() ports.LLMGateway
	events      ports.EventPublisher
	waha        ports.WhatsAppGateway
	sessionName string
	newID       func() string
}

// SetHistorySource attaches WAHA to pull historical messages (is_history=true) for discovery.
func (s *DiscoveryService) SetHistorySource(waha ports.WhatsAppGateway, sessionName string) {
	s.waha = waha
	if sessionName == "" {
		sessionName = domain.DefaultWAHASession
	}
	s.sessionName = sessionName
}

// SetCategoryRepo attaches the category repository for autonomy-aware discovery.
func (s *DiscoveryService) SetCategoryRepo(categories ports.CategoryRepository) {
	s.categories = categories
}

// SetPreviewEngines attaches Level 0 and Level 2 engines for $0 discovery previews.
func (s *DiscoveryService) SetPreviewEngines(filter *HeuristicFilter, scorer *DeterministicScorer) {
	s.filter = filter
	s.scorer = scorer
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
		filter:   NewHeuristicFilter(),
		scorer:   NewDeterministicScorer(nil),
		llm:      llm,
		events:   events,
		newID:    newID,
	}
}

// RunDiscovery analyzes recent chat messages with the LLM and stores a sanitized safe proposal.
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

	catAutonomy := domain.AutonomyApproval
	if s.categories != nil {
		if cat, cErr := s.categories.GetByID(ctx, chat.CategoryID); cErr == nil && cat.AutonomyMode != "" {
			catAutonomy = cat.AutonomyMode
		}
	}

	if chat.HistoryDays > 0 && s.waha != nil {
		if history, hErr := s.waha.ListMessages(ctx, s.sessionName, chat.WAHAChatID, 100); hErr == nil {
			cutoff := time.Now().UTC().AddDate(0, 0, -chat.HistoryDays)
			for _, hm := range history {
				if hm.Timestamp.Before(cutoff) {
					continue
				}
				err := s.messages.Create(ctx, &domain.Message{
					ID:            s.newID(),
					WAHAMessageID: hm.WAHAMessageID,
					ChatID:        chat.ID,
					SenderID:      hm.SenderID,
					SenderName:    hm.SenderName,
					Body:          hm.Body,
					HasImage:      hm.HasImage,
					IsFromMe:      hm.IsFromMe,
					IsHistory:     true,
					Timestamp:     hm.Timestamp,
					CreatedAt:     time.Now().UTC(),
				})
				if err != nil && !errors.Is(err, domain.ErrDuplicate) {
					continue
				}
			}
		}
	}

	msgs, err := s.messages.ListRecentByChat(ctx, chatID, 100)
	if err != nil {
		return nil, err
	}
	var sb strings.Builder
	count := 0
	for _, m := range msgs {
		if strings.TrimSpace(m.Body) == "" {
			continue
		}
		sender := strings.TrimSpace(m.SenderName)
		if sender == "" {
			sender = strings.TrimSpace(m.SenderID)
		}
		if sender == "" {
			sender = "Contacto"
		}
		fmt.Fprintf(&sb, "- [%s] [%s]: %s\n", m.Timestamp.UTC().Format("2006-01-02 15:04"), sender, m.Body)
		count++
		if count >= 60 {
			break
		}
	}

	proposal, _, err := s.llm().Discover(ctx, chat.Name, catAutonomy, sb.String())
	if err != nil {
		chat.DiscoveryStatus = domain.DiscoveryStatusFailed
		_ = s.chats.Update(ctx, chat)
		s.publishStatus(chat.ID, chat.DiscoveryStatus)
		return nil, err
	}

	sanitizeDiscoveryProposal(proposal, catAutonomy)
	rawBytes, _ := json.Marshal(proposal)
	raw := string(rawBytes)

	chat.DiscoveryStatus = domain.DiscoveryStatusReady
	chat.DiscoveryProposalJSON = &raw
	if err := s.chats.Update(ctx, chat); err != nil {
		return nil, err
	}
	s.publishStatus(chat.ID, chat.DiscoveryStatus)
	return proposal, nil
}

func sanitizeDiscoveryProposal(p *domain.DiscoveryProposal, catAutonomy string) {
	if p == nil {
		return
	}
	maxSafeAction := domain.AutonomyApproval
	if catAutonomy == domain.AutonomySummaryOnly {
		maxSafeAction = domain.AutonomySummaryOnly
	}
	keywordSet := make(map[string]struct{})
	for i := range p.Topics {
		action := strings.TrimSpace(p.Topics[i].SuggestedAction)
		if action == "" || action == domain.AutonomyAutonomous {
			p.Topics[i].SuggestedAction = maxSafeAction
		} else if catAutonomy == domain.AutonomySummaryOnly && action == domain.AutonomyApproval {
			p.Topics[i].SuggestedAction = domain.AutonomySummaryOnly
		}
		for _, kw := range p.Topics[i].Keywords {
			if nkw := normalizeText(kw); nkw != "" {
				keywordSet[nkw] = struct{}{}
			}
		}
	}

	cleanNoise := make([]string, 0, len(p.NoiseExamples))
	seenNoise := make(map[string]struct{})
	for _, n := range p.NoiseExamples {
		norm := normalizeText(n)
		if norm == "" {
			continue
		}
		if _, isKw := keywordSet[norm]; isKw {
			continue
		}
		if _, dup := seenNoise[norm]; dup {
			continue
		}
		seenNoise[norm] = struct{}{}
		cleanNoise = append(cleanNoise, n)
	}
	p.NoiseExamples = cleanNoise
}

// Preview runs Level 0 + Level 2 ($0, no LLM) on stored messages to inspect matches and conflicts.
func (s *DiscoveryService) Preview(ctx context.Context, chatID string, in DiscoveryApplyInput) (*DiscoveryPreviewResult, error) {
	if _, err := s.chats.GetByID(ctx, chatID); err != nil {
		return nil, err
	}
	msgs, err := s.messages.ListRecentByChat(ctx, chatID, 200)
	if err != nil {
		return nil, err
	}

	filter := s.filter
	if filter == nil {
		filter = NewHeuristicFilter()
	}
	scorer := s.scorer
	if scorer == nil {
		scorer = NewDeterministicScorer(nil)
	}

	noiseSet := make(map[string]string, len(in.CustomNoise))
	for _, n := range in.CustomNoise {
		if norm := normalizeText(n); norm != "" {
			noiseSet[norm] = n
		}
	}

	res := &DiscoveryPreviewResult{
		TotalMessages: len(msgs),
		Topics:        make([]DiscoveryPreviewTopic, 0, len(in.Topics)),
	}

	passed := make([]domain.Message, 0, len(msgs))
	for _, m := range msgs {
		if filter.IsNoise(m.Body, m.HasImage, in.CustomNoise) {
			res.NoiseCount++
			continue
		}
		passed = append(passed, m)
	}

	for _, t := range in.Topics {
		rule := domain.Rule{
			ID:             t.Name,
			Enabled:        true,
			Keywords:       t.Keywords,
			DetectDatetime: true,
		}
		matched := 0
		for _, m := range passed {
			sc := scorer.Score(ctx, m, []domain.Rule{rule}, false)
			if sc.Total >= domain.MinScoreForLLM {
				matched++
			}
		}
		conflicts := make([]string, 0)
		seenConflict := make(map[string]struct{})
		for _, kw := range t.Keywords {
			nkw := normalizeText(kw)
			if nkw == "" {
				continue
			}
			if _, ok := noiseSet[nkw]; ok {
				if _, dup := seenConflict[nkw]; !dup {
					seenConflict[nkw] = struct{}{}
					conflicts = append(conflicts, kw)
				}
			}
		}
		res.Topics = append(res.Topics, DiscoveryPreviewTopic{
			Name:         t.Name,
			MatchedCount: matched,
			Conflicts:    conflicts,
		})
	}
	return res, nil
}

// Apply saves custom noise phrases, idempotently creates rules, and resets discovery status to idle.
func (s *DiscoveryService) Apply(ctx context.Context, chatID string, in DiscoveryApplyInput) error {
	chat, err := s.chats.GetByID(ctx, chatID)
	if err != nil {
		return err
	}

	noise := in.CustomNoise
	if noise == nil {
		noise = []string{}
	}
	chat.CustomNoise = noise
	chat.DiscoveryStatus = domain.DiscoveryStatusIdle
	chat.DiscoveryProposalJSON = nil
	if err := s.chats.Update(ctx, chat); err != nil {
		return err
	}

	existingRules, _ := s.rules.ListByCategory(ctx, chat.CategoryID)
	existingNames := make(map[string]struct{}, len(existingRules))
	for _, r := range existingRules {
		existingNames[normalizeText(r.Name)] = struct{}{}
	}

	for _, t := range in.Topics {
		normName := normalizeText(t.Name)
		if normName == "" {
			continue
		}
		if _, exists := existingNames[normName]; exists {
			continue
		}
		action := strings.TrimSpace(t.Action)
		if action == "" {
			action = domain.AutonomyApproval
		}
		reqFields := t.RequiredFields
		if reqFields == nil {
			reqFields = []string{}
		}
		kws := t.Keywords
		if kws == nil {
			kws = []string{}
		}
		rule := &domain.Rule{
			ID:                  s.newID(),
			CategoryID:          chat.CategoryID,
			Name:                t.Name,
			Enabled:             true,
			Keywords:            kws,
			RegexPatterns:       []string{},
			DetectDatetime:      true,
			Action:              action,
			RequiredFields:      reqFields,
			ConfidenceThreshold: domain.DefaultConfidenceThreshold,
			ExtraInstructions:   t.ExtraInstructions,
		}
		if err := s.rules.Create(ctx, rule); err != nil {
			return err
		}
		existingNames[normName] = struct{}{}
	}

	s.publishStatus(chat.ID, chat.DiscoveryStatus)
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
