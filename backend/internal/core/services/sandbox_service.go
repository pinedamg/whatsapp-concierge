package services

import (
	"context"
	"fmt"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// AnnotatedMessage attaches deterministic Level 0 and Level 2 inspection metadata to a Message.
type AnnotatedMessage struct {
	domain.Message
	IsNoise          bool    `json:"is_noise"`
	NoiseReason      string  `json:"noise_reason"`
	MatchedRuleID    string  `json:"matched_rule_id"`
	MatchedRuleName  string  `json:"matched_rule_name"`
	Score            float64 `json:"score"`
	WouldTriggerLLM  bool    `json:"would_trigger_llm"`
	MediaThumbBase64 string  `json:"media_thumb_base64,omitempty"`
}

// ChatHistoryInspectResult is the Glass-Box ($0) history view for a monitored chat.
type ChatHistoryInspectResult struct {
	ChatID            string             `json:"chat_id"`
	ChatName          string             `json:"chat_name"`
	ChatAvatarURL     string             `json:"chat_avatar_url,omitempty"`
	CategoryID        string             `json:"category_id"`
	CategoryName      string             `json:"category_name"`
	EffectiveAutonomy string             `json:"effective_autonomy"`
	CustomNoise       []string           `json:"custom_noise"`
	Total             int                `json:"total"`
	NoiseCount        int                `json:"noise_count"`
	MatchedCount      int                `json:"matched_count"`
	Items             []AnnotatedMessage `json:"items"`
}

// SandboxSimulateInput configures a read-only What-If or LLM sandbox simulation.
type SandboxSimulateInput struct {
	MessageText string `json:"message_text"`
	UseLLM      bool   `json:"use_llm"`
}

// SandboxPreviewCard represents the simulated thread/approval card produced without side effects.
type SandboxPreviewCard struct {
	Title                string  `json:"title"`
	Summary              string  `json:"summary"`
	IsEvent              bool    `json:"is_event"`
	Date                 string  `json:"date"`
	Time                 string  `json:"time"`
	Location             string  `json:"location"`
	SuggestedReply       string  `json:"suggested_reply"`
	Confidence           float64 `json:"confidence"`
	Reasoning            string  `json:"reasoning"`
	ProposedAction       string  `json:"proposed_action"`
	WouldRequireApproval bool    `json:"would_require_approval"`
}

// SandboxSimulateResult is returned by POST /api/v1/chats/{id}/sandbox/simulate.
type SandboxSimulateResult struct {
	IsNoise           bool                `json:"is_noise"`
	NoiseReason       string              `json:"noise_reason"`
	MatchedRuleID     string              `json:"matched_rule_id"`
	MatchedRuleName   string              `json:"matched_rule_name"`
	Score             float64             `json:"score"`
	WouldTriggerLLM   bool                `json:"would_trigger_llm"`
	EffectiveAutonomy string              `json:"effective_autonomy"`
	UsedMessages      []string            `json:"used_messages"`
	PreviewCard       *SandboxPreviewCard `json:"preview_card,omitempty"`
	LLMError          string              `json:"llm_error,omitempty"`
}

// SandboxService provides non-destructive chat history inspection and sandbox simulation.
type SandboxService struct {
	chats       ports.ChatRepository
	categories  ports.CategoryRepository
	rules       ports.RuleRepository
	messages    ports.MessageRepository
	filter      *HeuristicFilter
	scorer      *DeterministicScorer
	llm         func() ports.LLMGateway
	meta        ports.ChatMetadataResolver
	sessionName string
}

// SetMetadataResolver attaches optional WAHA contact/avatar/thumbnail enrichment.
func (s *SandboxService) SetMetadataResolver(resolver ports.ChatMetadataResolver, sessionName string) {
	s.meta = resolver
	if sessionName == "" {
		sessionName = domain.DefaultWAHASession
	}
	s.sessionName = sessionName
}

func NewSandboxService(
	chats ports.ChatRepository,
	categories ports.CategoryRepository,
	rules ports.RuleRepository,
	messages ports.MessageRepository,
	filter *HeuristicFilter,
	scorer *DeterministicScorer,
	llm func() ports.LLMGateway,
) *SandboxService {
	if filter == nil {
		filter = NewHeuristicFilter()
	}
	if scorer == nil {
		scorer = NewDeterministicScorer(nil)
	}
	return &SandboxService{
		chats:      chats,
		categories: categories,
		rules:      rules,
		messages:   messages,
		filter:     filter,
		scorer:     scorer,
		llm:        llm,
	}
}

// InspectHistory returns chronological chat messages annotated with Level 0 & Level 2 decisions ($0).
func (s *SandboxService) InspectHistory(ctx context.Context, chatID string, limit int) (*ChatHistoryInspectResult, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}
	chat, err := s.chats.GetByID(ctx, chatID)
	if err != nil {
		return nil, err
	}
	cat, err := s.categories.GetByID(ctx, chat.CategoryID)
	if err != nil {
		return nil, err
	}
	rules, err := s.rules.ListByCategory(ctx, cat.ID)
	if err != nil {
		return nil, err
	}
	msgs, err := s.messages.ListRecentByChat(ctx, chat.ID, limit)
	if err != nil {
		return nil, err
	}

	effective := cat.AutonomyMode
	if chat.AutonomyOverride != nil && *chat.AutonomyOverride != "" {
		effective = *chat.AutonomyOverride
	}

	customNoise := chat.CustomNoise
	if customNoise == nil {
		customNoise = []string{}
	}

	var senderNames map[string]string
	var chatAvatarURL string
	var thumbs map[string]string
	if s.meta != nil {
		senderNames, chatAvatarURL = s.meta.ResolveGroupSenders(ctx, s.sessionName, chat.WAHAChatID)
		thumbs = s.meta.GetMessageThumbnails(ctx, s.sessionName, chat.WAHAChatID, limit)
	}

	// Reverse to chronological order (oldest -> newest) for WhatsApp-style bubble rendering.
	items := make([]AnnotatedMessage, 0, len(msgs))
	noiseCount := 0
	matchedCount := 0
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]
		if resolved := senderNames[m.SenderID]; resolved != "" && (strings.TrimSpace(m.SenderName) == "" || isNumericLike(m.SenderName)) {
			m.SenderName = resolved
		}
		isNoise, reason := s.filter.ClassifyNoiseReason(m.Body, m.HasImage, customNoise)
		ann := AnnotatedMessage{
			Message:          m,
			IsNoise:          isNoise,
			NoiseReason:      reason,
			MediaThumbBase64: thumbs[m.WAHAMessageID],
		}
		if isNoise {
			noiseCount++
		} else {
			sc := s.scorer.Score(ctx, m, rules, false)
			ann.Score = sc.Total
			ann.MatchedRuleID = sc.MatchedRuleID
			if rule := findRule(rules, sc.MatchedRuleID); rule != nil {
				ann.MatchedRuleName = rule.Name
			}
			if sc.Total >= domain.MinScoreForLLM {
				ann.WouldTriggerLLM = true
				matchedCount++
			}
		}
		items = append(items, ann)
	}

	return &ChatHistoryInspectResult{
		ChatID:            chat.ID,
		ChatName:          chat.Name,
		ChatAvatarURL:     chatAvatarURL,
		CategoryID:        cat.ID,
		CategoryName:      cat.Name,
		EffectiveAutonomy: effective,
		CustomNoise:       customNoise,
		Total:             len(items),
		NoiseCount:        noiseCount,
		MatchedCount:      matchedCount,
		Items:             items,
	}, nil
}

// Simulate evaluates a hypothetical message or recent matched history in strict read-only sandbox mode.
func (s *SandboxService) Simulate(ctx context.Context, chatID string, in SandboxSimulateInput) (*SandboxSimulateResult, error) {
	chat, err := s.chats.GetByID(ctx, chatID)
	if err != nil {
		return nil, err
	}
	cat, err := s.categories.GetByID(ctx, chat.CategoryID)
	if err != nil {
		return nil, err
	}
	rules, err := s.rules.ListByCategory(ctx, cat.ID)
	if err != nil {
		return nil, err
	}

	effective := cat.AutonomyMode
	if chat.AutonomyOverride != nil && *chat.AutonomyOverride != "" {
		effective = *chat.AutonomyOverride
	}

	res := &SandboxSimulateResult{
		EffectiveAutonomy: effective,
		UsedMessages:      make([]string, 0),
	}

	trimmedInput := strings.TrimSpace(in.MessageText)
	var llmText string
	var matchedRule *domain.Rule

	if trimmedInput != "" {
		res.UsedMessages = append(res.UsedMessages, trimmedInput)
		isNoise, reason := s.filter.ClassifyNoiseReason(trimmedInput, false, chat.CustomNoise)
		res.IsNoise = isNoise
		res.NoiseReason = reason
		if !isNoise {
			sc := s.scorer.Score(ctx, domain.Message{Body: trimmedInput}, rules, false)
			res.Score = sc.Total
			res.MatchedRuleID = sc.MatchedRuleID
			matchedRule = findRule(rules, sc.MatchedRuleID)
			if matchedRule != nil {
				res.MatchedRuleName = matchedRule.Name
				if matchedRule.Action != "" && autonomyRank(matchedRule.Action) < autonomyRank(res.EffectiveAutonomy) {
					res.EffectiveAutonomy = matchedRule.Action
				}
			}
			res.WouldTriggerLLM = sc.Total >= domain.MinScoreForLLM
		}
		llmText = fmt.Sprintf("[Simulación]: %s\n", trimmedInput)
	} else {
		msgs, err := s.messages.ListRecentByChat(ctx, chat.ID, 60)
		if err != nil {
			return nil, err
		}
		var sb strings.Builder
		bestScore := -1.0
		for i := len(msgs) - 1; i >= 0; i-- {
			m := msgs[i]
			if isNoise, _ := s.filter.ClassifyNoiseReason(m.Body, m.HasImage, chat.CustomNoise); isNoise {
				continue
			}
			sc := s.scorer.Score(ctx, m, rules, false)
			if sc.Total < domain.MinScoreForLLM {
				continue
			}
			if sc.Total >= bestScore {
				bestScore = sc.Total
				res.Score = sc.Total
				res.MatchedRuleID = sc.MatchedRuleID
				matchedRule = findRule(rules, sc.MatchedRuleID)
				if matchedRule != nil {
					res.MatchedRuleName = matchedRule.Name
				}
			}
			sender := strings.TrimSpace(m.SenderName)
			if sender == "" {
				sender = "Contacto"
			}
			line := fmt.Sprintf("[%s]: %s", sender, m.Body)
			res.UsedMessages = append(res.UsedMessages, line)
			sb.WriteString(line)
			sb.WriteByte('\n')
			if len(res.UsedMessages) >= 12 {
				break
			}
		}
		if matchedRule != nil && matchedRule.Action != "" && autonomyRank(matchedRule.Action) < autonomyRank(res.EffectiveAutonomy) {
			res.EffectiveAutonomy = matchedRule.Action
		}
		res.WouldTriggerLLM = len(res.UsedMessages) > 0
		llmText = sb.String()
	}

	if !in.UseLLM {
		return res, nil
	}
	if strings.TrimSpace(llmText) == "" {
		res.LLMError = "No hay mensajes que coincidan con las reglas para simular."
		return res, nil
	}
	if s.llm == nil || s.llm() == nil {
		res.LLMError = domain.ErrLLMNotConfigured.Error()
		return res, nil
	}

	ruleName := "General"
	extraInstr := cat.ExtraInstructions
	if matchedRule != nil {
		ruleName = matchedRule.Name
		if matchedRule.ExtraInstructions != "" {
			extraInstr = strings.TrimSpace(extraInstr + "\n" + matchedRule.ExtraInstructions)
		}
	}

	analysis, _, err := s.llm().Analyze(ctx, ports.LLMAnalyzeRequest{
		CategoryName:      cat.Name,
		ChatName:          chat.Name,
		RuleName:          ruleName,
		ExtraInstructions: extraInstr,
		MessagesText:      llmText,
	})
	if err != nil {
		res.LLMError = err.Error()
		return res, nil
	}

	res.PreviewCard = &SandboxPreviewCard{
		Title:                analysis.Title,
		Summary:              analysis.Summary,
		IsEvent:              analysis.IsEvent,
		Date:                 analysis.Date,
		Time:                 analysis.Time,
		Location:             analysis.Location,
		SuggestedReply:       analysis.SuggestedReply,
		Confidence:           analysis.Confidence,
		Reasoning:            analysis.Reasoning,
		ProposedAction:       determineProposedAction(analysis),
		WouldRequireApproval: res.EffectiveAutonomy == domain.AutonomyApproval,
	}
	return res, nil
}

func isNumericLike(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return true
	}
	for _, r := range trimmed {
		if (r < '0' || r > '9') && r != '+' && r != '-' && r != ' ' {
			return false
		}
	}
	return true
}
