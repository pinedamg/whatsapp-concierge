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

// PipelineDeps holds dependencies for PipelineService.
type PipelineDeps struct {
	Categories  ports.CategoryRepository
	Chats       ports.ChatRepository
	Rules       ports.RuleRepository
	Batches     ports.BatchRepository
	Messages    ports.MessageRepository
	Threads     ports.ThreadRepository
	Approvals   ports.ApprovalRepository
	Audits      ports.AuditRepository
	Corrections ports.CorrectionRepository
	Queue       ports.JobQueue
	Scorer      *DeterministicScorer
	LLM         func() ports.LLMGateway
	WAHA        ports.WhatsAppGateway
	Calendar    ports.CalendarGateway
	Push        ports.PushGateway
	Events      ports.EventPublisher
	SessionName string
	NewID       func() string
}

// PipelineService orchestrates Levels 2–3, fall-safe evaluation, and autonomous/approval routing.
type PipelineService struct {
	d   PipelineDeps
	now func() time.Time
}

func NewPipelineService(d PipelineDeps) *PipelineService {
	if d.SessionName == "" {
		d.SessionName = domain.DefaultWAHASession
	}
	return &PipelineService{
		d:   d,
		now: func() time.Time { return time.Now().UTC() },
	}
}

// ProcessBatch processes a queued batch of messages through scoring, segmentation, LLM, and fall-safe checks.
func (p *PipelineService) ProcessBatch(ctx context.Context, batchID, jobID, traceID string) error {
	batch, err := p.d.Batches.GetByID(ctx, batchID)
	if err != nil {
		return err
	}
	batch.Status = domain.BatchStatusProcessing
	_ = p.d.Batches.Update(ctx, batch)

	chat, err := p.d.Chats.GetByID(ctx, batch.ChatID)
	if err != nil {
		return p.failBatch(ctx, batch, traceID, err)
	}
	category, err := p.d.Categories.GetByID(ctx, chat.CategoryID)
	if err != nil {
		return p.failBatch(ctx, batch, traceID, err)
	}
	rules, err := p.d.Rules.ListByCategory(ctx, category.ID)
	if err != nil {
		return p.failBatch(ctx, batch, traceID, err)
	}
	msgs, err := p.d.Messages.ListByBatch(ctx, batch.ID)
	if err != nil {
		return p.failBatch(ctx, batch, traceID, err)
	}
	if len(msgs) == 0 {
		return p.doneBatch(ctx, batch)
	}

	scores, passed := p.scoreMessages(ctx, batch, chat, rules, msgs, traceID)
	if len(passed) == 0 {
		return p.doneBatch(ctx, batch)
	}

	groups := p.d.Scorer.SegmentThreads(ctx, passed)
	recentThreads, _ := p.d.Threads.ListRecentByChat(ctx, chat.ID, domain.RecentContextLimit)
	var recentContext []string
	for _, t := range recentThreads {
		recentContext = append(recentContext, fmt.Sprintf("%s: %s", t.Title, t.Summary))
	}
	fewShot, _ := p.d.Corrections.ListRecentByCategory(ctx, category.ID, domain.FewShotExamplesLimit)

	effectiveMode := category.AutonomyMode
	if chat.AutonomyOverride != nil && *chat.AutonomyOverride != "" {
		effectiveMode = *chat.AutonomyOverride
	}

	for _, group := range groups {
		if p.d.Queue != nil && jobID != "" {
			_ = p.d.Queue.Extend(ctx, jobID, domain.GoqiteJobExtendDuration)
		}
		if err := p.processThreadGroup(ctx, batch, chat, category, rules, group, scores, recentContext, fewShot, effectiveMode, traceID); err != nil {
			return p.failBatch(ctx, batch, traceID, err)
		}
	}

	return p.doneBatch(ctx, batch)
}

func (p *PipelineService) scoreMessages(
	ctx context.Context,
	batch *domain.MessageBatch,
	chat *domain.Chat,
	rules []domain.Rule,
	msgs []domain.Message,
	traceID string,
) (map[string]domain.ScoreBreakdown, []domain.Message) {
	scores := make(map[string]domain.ScoreBreakdown, len(msgs))
	var passed []domain.Message
	for _, m := range msgs {
		sc := p.d.Scorer.Score(ctx, m, rules, true)
		scores[m.ID] = sc
		_ = p.d.Messages.UpdateOCRAndWeight(ctx, m.ID, m.OCRText, sc.Total)
		if sc.Total >= domain.MinScoreForLLM {
			passed = append(passed, m)
			continue
		}
		wJSON, _ := json.Marshal(sc)
		wStr := string(wJSON)
		_ = p.d.Audits.Create(ctx, &domain.AuditLog{
			ID:            p.d.NewID(),
			TraceID:       traceID,
			ChatID:        &chat.ID,
			BatchID:       &batch.ID,
			PipelineLevel: domain.PipelineLevel2Scoring,
			Status:        domain.AuditStatusDiscarded,
			PayloadJSON:   mustJSON(map[string]any{"message_id": m.ID, "body": m.Body}),
			WeightsJSON:   &wStr,
			CreatedAt:     p.now(),
		})
	}
	return scores, passed
}

func (p *PipelineService) processThreadGroup(
	ctx context.Context,
	batch *domain.MessageBatch,
	chat *domain.Chat,
	category *domain.Category,
	rules []domain.Rule,
	group []domain.Message,
	scores map[string]domain.ScoreBreakdown,
	recentContext []string,
	fewShot []domain.CorrectionMemory,
	effectiveMode string,
	traceID string,
) error {
	bestScore, keyMsgID, messagesText := aggregateGroup(group, scores)
	matchedRule := findRule(rules, bestScore.MatchedRuleID)
	ruleName := "General"
	extraInstr := category.ExtraInstructions
	threshold := domain.DefaultConfidenceThreshold
	if matchedRule != nil {
		ruleName = matchedRule.Name
		if matchedRule.ExtraInstructions != "" {
			extraInstr = strings.TrimSpace(extraInstr + "\n" + matchedRule.ExtraInstructions)
		}
		if matchedRule.ConfidenceThreshold > 0 {
			threshold = matchedRule.ConfidenceThreshold
		}
		if matchedRule.Action != "" && autonomyRank(matchedRule.Action) < autonomyRank(effectiveMode) {
			effectiveMode = matchedRule.Action
		}
	}

	analysis, rawLLM, fallSafeReason := p.invokeLLM(ctx, category.Name, chat.Name, ruleName, extraInstr, messagesText, recentContext, fewShot)
	if fallSafeReason == "" {
		if p.hasRuleDiscrepancy(ctx, group, rules) {
			fallSafeReason = domain.FallSafeRuleDiscrepancy
		} else {
			fallSafeReason = evaluateFallSafe(batch, matchedRule, analysis, threshold)
		}
	}

	thread := &domain.Thread{
		ID:            p.d.NewID(),
		ChatID:        chat.ID,
		CategoryID:    category.ID,
		Title:         nonEmpty(analysis.Title, ruleName),
		Summary:       nonEmpty(analysis.Summary, messagesText),
		Status:        domain.ThreadStatusSummary,
		EventDate:     optionalPtr(analysis.Date),
		EventTime:     optionalPtr(analysis.Time),
		EventLocation: optionalPtr(analysis.Location),
		CreatedAt:     p.now(),
		UpdatedAt:     p.now(),
	}

	var ruleIDPtr *string
	if matchedRule != nil {
		id := matchedRule.ID
		ruleIDPtr = &id
	}
	wStr := mustJSON(bestScore)
	conf := analysis.Confidence
	var llmOutPtr *string
	if rawLLM != "" {
		llmOutPtr = &rawLLM
	}

	if effectiveMode == domain.AutonomySummaryOnly {
		if err := p.d.Threads.Create(ctx, thread); err != nil {
			return err
		}
		p.linkThreadMessages(ctx, thread.ID, group, scores, keyMsgID)
		p.publishEvent(domain.SSEEventThreadCreated, map[string]any{"thread_id": thread.ID, "category_id": thread.CategoryID})
		p.recordAudit(ctx, traceID, chat.ID, batch.ID, ruleIDPtr, domain.AuditStatusExecuted, map[string]any{"thread_id": thread.ID}, &wStr, &conf, llmOutPtr, "summary_only")
		return nil
	}

	partialCalendarEventID := ""
	if effectiveMode == domain.AutonomyAutonomous && fallSafeReason == "" {
		replyToWAHAID := keyMessageWAHAID(group, keyMsgID)
		badge, calEventID, execErr := p.executeActions(ctx, chat, thread, analysis, replyToWAHAID)
		if execErr == nil {
			thread.Status = domain.ThreadStatusExecuted
			thread.ExecutionBadge = optionalPtr(badge)
			thread.CalendarEventID = optionalPtr(calEventID)
			if err := p.d.Threads.Create(ctx, thread); err != nil {
				return err
			}
			p.linkThreadMessages(ctx, thread.ID, group, scores, keyMsgID)
			p.publishEvent(domain.SSEEventThreadCreated, map[string]any{"thread_id": thread.ID, "category_id": thread.CategoryID})
			p.recordAudit(ctx, traceID, chat.ID, batch.ID, ruleIDPtr, domain.AuditStatusExecuted, map[string]any{"thread_id": thread.ID}, &wStr, &conf, llmOutPtr, "autonomous_"+badge)
			return nil
		}
		if calEventID != "" {
			// Calendar event was already created; preserve ID and disable Calendar on retry to prevent duplicates.
			partialCalendarEventID = calEventID
			thread.CalendarEventID = &partialCalendarEventID
			fallSafeReason = domain.FallSafeLLMError
		} else {
			fallSafeReason = domain.FallSafeCalendarUnavailable
		}
	}

	if fallSafeReason == "" {
		fallSafeReason = domain.FallSafeApprovalMode
	}
	thread.Status = domain.ThreadStatusPending
	if err := p.d.Threads.Create(ctx, thread); err != nil {
		return err
	}
	p.linkThreadMessages(ctx, thread.ID, group, scores, keyMsgID)

	calendarEnabled := analysis.IsEvent && analysis.Date != "" && partialCalendarEventID == ""
	approval := &domain.ApprovalRequest{
		ID:             p.d.NewID(),
		ThreadID:       thread.ID,
		RuleID:         ruleIDPtr,
		Status:         domain.ApprovalStatusPending,
		FallSafeReason: &fallSafeReason,
		ProposedAction: determineProposedAction(analysis),
		ProposedPayload: domain.ProposedPayload{
			Date:            analysis.Date,
			Time:            analysis.Time,
			Location:        analysis.Location,
			ReplyText:       analysis.SuggestedReply,
			CalendarEnabled: calendarEnabled,
		},
		Confidence: analysis.Confidence,
		CreatedAt:  p.now(),
	}
	if err := p.d.Approvals.Create(ctx, approval); err != nil {
		return err
	}

	pendingCount, _ := p.d.Approvals.CountPending(ctx)
	p.publishEvent(domain.SSEEventApprovalCreated, map[string]any{
		"approval_id":   approval.ID,
		"thread_id":     thread.ID,
		"pending_count": pendingCount,
	})
	if p.d.Push != nil && p.d.Push.IsEnabled() {
		_ = p.d.Push.SendToAll(ctx, ports.PushMessage{
			Title: thread.Title,
			Body:  thread.Summary,
			Data: map[string]string{
				"type":        "approval",
				"approval_id": approval.ID,
				"thread_id":   thread.ID,
			},
		})
	}
	p.recordAudit(ctx, traceID, chat.ID, batch.ID, ruleIDPtr, domain.AuditStatusPending, map[string]any{"thread_id": thread.ID, "approval_id": approval.ID}, &wStr, &conf, llmOutPtr, "approval_created:"+fallSafeReason)
	return nil
}

func (p *PipelineService) invokeLLM(
	ctx context.Context,
	catName, chatName, ruleName, extraInstr, messagesText string,
	recentContext []string,
	fewShot []domain.CorrectionMemory,
) (*domain.LLMAnalysis, string, string) {
	if p.d.LLM == nil || p.d.LLM() == nil {
		return &domain.LLMAnalysis{Title: chatName + " - " + ruleName, Summary: strings.TrimSpace(messagesText)}, "", domain.FallSafeLLMNotConfigured
	}
	analysis, raw, err := p.d.LLM().Analyze(ctx, ports.LLMAnalyzeRequest{
		CategoryName:      catName,
		ChatName:          chatName,
		RuleName:          ruleName,
		ExtraInstructions: extraInstr,
		MessagesText:      messagesText,
		RecentContext:     recentContext,
		FewShotExamples:   fewShot,
	})
	if err == nil {
		return analysis, raw, ""
	}
	reason := domain.FallSafeLLMError
	switch {
	case errors.Is(err, domain.ErrLLMNotConfigured):
		reason = domain.FallSafeLLMNotConfigured
	case errors.Is(err, domain.ErrLLMRefusal):
		reason = domain.FallSafeLLMRefusal
	case errors.Is(err, domain.ErrLLMTruncated):
		reason = domain.FallSafeLLMTruncated
	}
	return &domain.LLMAnalysis{Title: chatName + " - " + ruleName, Summary: strings.TrimSpace(messagesText)}, raw, reason
}
