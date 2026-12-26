package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

func (p *PipelineService) executeActions(ctx context.Context, chat *domain.Chat, thread *domain.Thread, a *domain.LLMAnalysis, replyToWAHAID string) (badge, calID string, err error) {
	scheduled := false
	replied := false
	if a.IsEvent && a.Date != "" && p.d.Calendar != nil && p.d.Calendar.IsConfigured() {
		id, calErr := p.d.Calendar.CreateEvent(ctx, ports.CalendarEventInput{
			Title:       thread.Title,
			Description: thread.Summary,
			Date:        a.Date,
			Time:        a.Time,
			Location:    a.Location,
		})
		if calErr != nil {
			return "", "", calErr
		}
		calID = id
		scheduled = true
	}
	if strings.TrimSpace(a.SuggestedReply) != "" && p.d.WAHA != nil {
		if sendErr := p.d.WAHA.SendText(ctx, p.d.SessionName, chat.WAHAChatID, a.SuggestedReply, replyToWAHAID); sendErr != nil {
			return "", calID, sendErr
		}
		replied = true
	}
	switch {
	case scheduled && replied:
		badge = domain.ExecutionBadgeScheduledAndReplied
	case scheduled:
		badge = domain.ExecutionBadgeScheduled
	case replied:
		badge = domain.ExecutionBadgeReplied
	}
	return badge, calID, nil
}

func (p *PipelineService) linkThreadMessages(ctx context.Context, threadID string, group []domain.Message, scores map[string]domain.ScoreBreakdown, keyMsgID string) {
	for _, m := range group {
		_ = p.d.Threads.LinkMessage(ctx, &domain.ThreadMessage{
			ThreadID:     threadID,
			MessageID:    m.ID,
			Weight:       scores[m.ID].Total,
			IsKeyMessage: m.ID == keyMsgID,
		})
	}
}

func (p *PipelineService) recordAudit(
	ctx context.Context,
	traceID, chatID, batchID string,
	ruleID *string,
	status string,
	payload map[string]any,
	weightsJSON *string,
	confidence *float64,
	llmOutJSON *string,
	actionTaken string,
) {
	_ = p.d.Audits.Create(ctx, &domain.AuditLog{
		ID:            p.d.NewID(),
		TraceID:       traceID,
		ChatID:        &chatID,
		BatchID:       &batchID,
		RuleID:        ruleID,
		PipelineLevel: domain.PipelineLevel3LLM,
		Status:        status,
		PayloadJSON:   mustJSON(payload),
		WeightsJSON:   weightsJSON,
		Confidence:    confidence,
		LLMOutputJSON: llmOutJSON,
		ActionTaken:   &actionTaken,
		CreatedAt:     p.now(),
	})
}

func (p *PipelineService) doneBatch(ctx context.Context, b *domain.MessageBatch) error {
	now := p.now()
	b.Status = domain.BatchStatusDone
	b.ClosedAt = &now
	return p.d.Batches.Update(ctx, b)
}

func (p *PipelineService) failBatch(ctx context.Context, b *domain.MessageBatch, traceID string, err error) error {
	now := p.now()
	b.Status = domain.BatchStatusFailed
	b.ClosedAt = &now
	_ = p.d.Batches.Update(ctx, b)
	msg := err.Error()
	_ = p.d.Audits.Create(ctx, &domain.AuditLog{
		ID: p.d.NewID(), TraceID: traceID, ChatID: &b.ChatID, BatchID: &b.ID,
		PipelineLevel: domain.PipelineLevel3LLM, Status: domain.AuditStatusError,
		PayloadJSON: "{}", ErrorMessage: &msg, CreatedAt: now,
	})
	return err
}

func (p *PipelineService) publishEvent(eventType string, data map[string]any) {
	if p.d.Events == nil {
		return
	}
	raw, _ := json.Marshal(data)
	p.d.Events.Publish(domain.SSEEvent{ID: p.d.NewID(), Type: eventType, Data: string(raw)})
}

func aggregateGroup(group []domain.Message, scores map[string]domain.ScoreBreakdown) (domain.ScoreBreakdown, string, string) {
	best := domain.ScoreBreakdown{}
	var keyMsgID string
	var sb strings.Builder
	for _, m := range group {
		sc := scores[m.ID]
		if sc.Total >= best.Total {
			best = sc
			keyMsgID = m.ID
		}
		sender := m.SenderName
		if sender == "" {
			sender = m.SenderID
		}
		fmt.Fprintf(&sb, "[%s]: %s\n", sender, m.Body)
		if m.OCRText != "" {
			fmt.Fprintf(&sb, "[OCR]: %s\n", m.OCRText)
		}
	}
	return best, keyMsgID, sb.String()
}

func evaluateFallSafe(batch *domain.MessageBatch, matchedRule *domain.Rule, a *domain.LLMAnalysis, threshold float64) string {
	switch {
	case batch.IsHistory:
		return domain.FallSafeHistoryImport
	case batch.IsReconnectBacklog:
		return domain.FallSafeReconnectBacklog
	case a.Confidence < threshold:
		return domain.FallSafeLowConfidence
	case matchedRule != nil && hasMissingRequiredField(a, matchedRule.RequiredFields):
		return domain.FallSafeMissingRequired
	default:
		return ""
	}
}

func autonomyRank(mode string) int {
	switch mode {
	case domain.AutonomySummaryOnly:
		return 0
	case domain.AutonomyApproval:
		return 1
	case domain.AutonomyAutonomous:
		return 2
	default:
		return 1
	}
}

func (p *PipelineService) hasRuleDiscrepancy(ctx context.Context, group []domain.Message, rules []domain.Rule) bool {
	if len(rules) < 2 {
		return false
	}
	actions := make(map[string]struct{})
	for _, r := range rules {
		if !r.Enabled {
			continue
		}
		for _, m := range group {
			sc := p.d.Scorer.Score(ctx, m, []domain.Rule{r}, false)
			if sc.Total >= domain.MinScoreForLLM {
				actions[r.Action] = struct{}{}
				break
			}
		}
		if len(actions) > 1 {
			return true
		}
	}
	return false
}

func keyMessageWAHAID(group []domain.Message, keyMsgID string) string {
	for _, m := range group {
		if m.ID == keyMsgID && m.WAHAMessageID != "" {
			return m.WAHAMessageID
		}
	}
	if len(group) > 0 {
		return group[0].WAHAMessageID
	}
	return ""
}

func findRule(rules []domain.Rule, id string) *domain.Rule {
	if id == "" {
		return nil
	}
	for i := range rules {
		if rules[i].ID == id {
			return &rules[i]
		}
	}
	return nil
}

func hasMissingRequiredField(a *domain.LLMAnalysis, required []string) bool {
	for _, f := range required {
		switch strings.ToLower(strings.TrimSpace(f)) {
		case domain.RequiredFieldDate:
			if strings.TrimSpace(a.Date) == "" {
				return true
			}
		case domain.RequiredFieldTime:
			if strings.TrimSpace(a.Time) == "" {
				return true
			}
		case domain.RequiredFieldLocation:
			if strings.TrimSpace(a.Location) == "" {
				return true
			}
		}
	}
	return false
}

func determineProposedAction(a *domain.LLMAnalysis) string {
	hasCal := a.IsEvent && strings.TrimSpace(a.Date) != ""
	hasReply := strings.TrimSpace(a.SuggestedReply) != ""
	switch {
	case hasCal && hasReply:
		return domain.ProposedActionBoth
	case hasCal:
		return domain.ProposedActionCalendar
	case hasReply:
		return domain.ProposedActionReply
	default:
		return domain.ProposedActionNone
	}
}

func optionalPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func nonEmpty(val, fallback string) string {
	if strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return strings.TrimSpace(fallback)
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
