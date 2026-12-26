package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// ApprovalService manages approve (5s server-side Undo), undo, edit+approve, and reject.
type ApprovalService struct {
	approvals   ports.ApprovalRepository
	threads     ports.ThreadRepository
	chats       ports.ChatRepository
	corrections ports.CorrectionRepository
	queue       ports.JobQueue
	waha        ports.WhatsAppGateway
	calendar    ports.CalendarGateway
	events      ports.EventPublisher
	sessionName string
	newID       func() string
	now         func() time.Time
}

func NewApprovalService(
	approvals ports.ApprovalRepository,
	threads ports.ThreadRepository,
	chats ports.ChatRepository,
	corrections ports.CorrectionRepository,
	queue ports.JobQueue,
	waha ports.WhatsAppGateway,
	calendar ports.CalendarGateway,
	events ports.EventPublisher,
	sessionName string,
	newID func() string,
) *ApprovalService {
	if sessionName == "" {
		sessionName = domain.DefaultWAHASession
	}
	return &ApprovalService{
		approvals:   approvals,
		threads:     threads,
		chats:       chats,
		corrections: corrections,
		queue:       queue,
		waha:        waha,
		calendar:    calendar,
		events:      events,
		sessionName: sessionName,
		newID:       newID,
		now:         func() time.Time { return time.Now().UTC() },
	}
}

// Approve transitions an approval request to undo_pending and enqueues execution with a 5s delay.
func (s *ApprovalService) Approve(ctx context.Context, id string) (*domain.ApprovalRequest, time.Time, error) {
	a, err := s.approvals.GetByID(ctx, id)
	if err != nil {
		return nil, time.Time{}, err
	}
	if a.Status != domain.ApprovalStatusPending {
		return nil, time.Time{}, domain.ErrConflict
	}
	jobID, err := s.queue.EnqueueApprovalExecution(ctx, a.ID, domain.UndoWindowDelay)
	if err != nil {
		return nil, time.Time{}, err
	}
	a.Status = domain.ApprovalStatusUndoPending
	a.UndoJobID = &jobID
	if err := s.approvals.Update(ctx, a); err != nil {
		return nil, time.Time{}, err
	}
	deadline := s.now().Add(domain.UndoWindowDelay)
	s.publishUpdated(ctx, a)
	return a, deadline, nil
}

// Undo cancels the delayed execution job if still in undo_pending and reverts status to pending.
func (s *ApprovalService) Undo(ctx context.Context, id string) (*domain.ApprovalRequest, error) {
	a, err := s.approvals.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Status != domain.ApprovalStatusUndoPending {
		return nil, domain.ErrUndoWindowExpired
	}
	if a.UndoJobID != nil && *a.UndoJobID != "" {
		_ = s.queue.DeleteApprovalJob(ctx, *a.UndoJobID)
	}
	a.Status = domain.ApprovalStatusPending
	a.UndoJobID = nil
	if err := s.approvals.Update(ctx, a); err != nil {
		return nil, err
	}
	s.publishUpdated(ctx, a)
	return a, nil
}

// EditAndExecute saves before->after in correction_memory and executes immediately.
func (s *ApprovalService) EditAndExecute(ctx context.Context, id string, edited domain.ProposedPayload) (*domain.ApprovalRequest, error) {
	a, err := s.approvals.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Status != domain.ApprovalStatusPending && a.Status != domain.ApprovalStatusUndoPending {
		return nil, domain.ErrConflict
	}
	if a.UndoJobID != nil && *a.UndoJobID != "" {
		_ = s.queue.DeleteApprovalJob(ctx, *a.UndoJobID)
		a.UndoJobID = nil
	}
	thread, err := s.threads.GetByID(ctx, a.ThreadID)
	if err != nil {
		return nil, err
	}

	beforeBytes, _ := json.Marshal(a.ProposedPayload)
	afterBytes, _ := json.Marshal(edited)
	afterStr := string(afterBytes)
	catID := thread.CategoryID
	_ = s.corrections.Create(ctx, &domain.CorrectionMemory{
		ID:         s.newID(),
		CategoryID: &catID,
		RuleID:     a.RuleID,
		Kind:       domain.CorrectionKindEdit,
		BeforeJSON: string(beforeBytes),
		AfterJSON:  &afterStr,
		CreatedAt:  s.now(),
	})

	a.ProposedPayload = edited
	if err := s.approvals.Update(ctx, a); err != nil {
		return nil, err
	}
	return s.ExecuteApproved(ctx, a.ID)
}

// ExecuteApproved performs the scheduled calendar/reply actions once the undo window elapses.
func (s *ApprovalService) ExecuteApproved(ctx context.Context, id string) (*domain.ApprovalRequest, error) {
	a, err := s.approvals.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Status == domain.ApprovalStatusExecuted {
		return a, nil
	}
	if a.Status != domain.ApprovalStatusUndoPending && a.Status != domain.ApprovalStatusPending {
		return nil, domain.ErrConflict
	}

	thread, err := s.threads.GetByID(ctx, a.ThreadID)
	if err != nil {
		return nil, err
	}
	chat, err := s.chats.GetByID(ctx, thread.ChatID)
	if err != nil {
		return nil, err
	}

	scheduled := false
	replied := false
	var calEventID string

	if a.ProposedPayload.CalendarEnabled && strings.TrimSpace(a.ProposedPayload.Date) != "" {
		if s.calendar == nil || !s.calendar.IsConfigured() {
			a.Status = domain.ApprovalStatusFailed
			_ = s.approvals.Update(ctx, a)
			s.publishUpdated(ctx, a)
			return a, domain.ErrCalendarDisabled
		}
		evID, calErr := s.calendar.CreateEvent(ctx, ports.CalendarEventInput{
			Title:       thread.Title,
			Description: thread.Summary,
			Date:        a.ProposedPayload.Date,
			Time:        a.ProposedPayload.Time,
			Location:    a.ProposedPayload.Location,
		})
		if calErr != nil {
			a.Status = domain.ApprovalStatusFailed
			_ = s.approvals.Update(ctx, a)
			s.publishUpdated(ctx, a)
			return a, calErr
		}
		calEventID = evID
		scheduled = true
	}

	if strings.TrimSpace(a.ProposedPayload.ReplyText) != "" && s.waha != nil {
		replyToWAHAID := ""
		if msgs, meta, err := s.threads.ListMessages(ctx, thread.ID); err == nil && len(msgs) > 0 {
			replyToWAHAID = msgs[0].WAHAMessageID
			for _, m := range msgs {
				if meta[m.ID].IsKeyMessage && m.WAHAMessageID != "" {
					replyToWAHAID = m.WAHAMessageID
					break
				}
			}
		}
		if err := s.waha.SendText(ctx, s.sessionName, chat.WAHAChatID, a.ProposedPayload.ReplyText, replyToWAHAID); err != nil {
			a.Status = domain.ApprovalStatusFailed
			_ = s.approvals.Update(ctx, a)
			s.publishUpdated(ctx, a)
			return a, err
		}
		replied = true
	}

	now := s.now()
	a.Status = domain.ApprovalStatusExecuted
	a.UndoJobID = nil
	a.ResolvedAt = &now
	if err := s.approvals.Update(ctx, a); err != nil {
		return nil, err
	}

	thread.Status = domain.ThreadStatusExecuted
	thread.EventDate = optionalPtr(a.ProposedPayload.Date)
	thread.EventTime = optionalPtr(a.ProposedPayload.Time)
	thread.EventLocation = optionalPtr(a.ProposedPayload.Location)
	if calEventID != "" {
		thread.CalendarEventID = &calEventID
	}
	switch {
	case scheduled && replied:
		b := domain.ExecutionBadgeScheduledAndReplied
		thread.ExecutionBadge = &b
	case scheduled:
		b := domain.ExecutionBadgeScheduled
		thread.ExecutionBadge = &b
	case replied:
		b := domain.ExecutionBadgeReplied
		thread.ExecutionBadge = &b
	}
	_ = s.threads.Update(ctx, thread)
	s.publishUpdated(ctx, a)
	return a, nil
}

// Reject rejects an approval request and records the reason in correction_memory.
func (s *ApprovalService) Reject(ctx context.Context, id, reason string) (*domain.ApprovalRequest, error) {
	a, err := s.approvals.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Status == domain.ApprovalStatusExecuted {
		return nil, domain.ErrConflict
	}
	if a.UndoJobID != nil && *a.UndoJobID != "" {
		_ = s.queue.DeleteApprovalJob(ctx, *a.UndoJobID)
		a.UndoJobID = nil
	}
	if reason != "" {
		switch reason {
		case domain.RejectionNotAnEvent, domain.RejectionDuplicate, domain.RejectionNoise:
		default:
			return nil, errors.New("invalid rejection reason")
		}
	}

	now := s.now()
	a.Status = domain.ApprovalStatusRejected
	a.ResolvedAt = &now
	a.RejectionReason = optionalPtr(reason)
	if err := s.approvals.Update(ctx, a); err != nil {
		return nil, err
	}

	if thread, err := s.threads.GetByID(ctx, a.ThreadID); err == nil {
		thread.Status = domain.ThreadStatusRejected
		_ = s.threads.Update(ctx, thread)
		beforeBytes, _ := json.Marshal(a.ProposedPayload)
		catID := thread.CategoryID
		_ = s.corrections.Create(ctx, &domain.CorrectionMemory{
			ID:              s.newID(),
			CategoryID:      &catID,
			RuleID:          a.RuleID,
			Kind:            domain.CorrectionKindRejection,
			BeforeJSON:      string(beforeBytes),
			RejectionReason: optionalPtr(reason),
			CreatedAt:       now,
		})
	}
	s.publishUpdated(ctx, a)
	return a, nil
}

func (s *ApprovalService) publishUpdated(ctx context.Context, a *domain.ApprovalRequest) {
	if s.events == nil {
		return
	}
	pendingCount, _ := s.approvals.CountPending(ctx)
	raw, _ := json.Marshal(map[string]any{
		"approval_id":   a.ID,
		"status":        a.Status,
		"pending_count": pendingCount,
	})
	s.events.Publish(domain.SSEEvent{
		ID:   s.newID(),
		Type: domain.SSEEventApprovalUpdated,
		Data: string(raw),
	})
}
