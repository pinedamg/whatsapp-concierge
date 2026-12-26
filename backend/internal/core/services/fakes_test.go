package services_test

import (
	"context"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
)

type fakeChatRepo struct {
	byWAHA map[string]*domain.Chat
	byID   map[string]*domain.Chat
}

func (f *fakeChatRepo) Create(_ context.Context, c *domain.Chat) error {
	f.byID[c.ID] = c
	f.byWAHA[c.WAHAChatID] = c
	return nil
}
func (f *fakeChatRepo) GetByID(_ context.Context, id string) (*domain.Chat, error) {
	if c, ok := f.byID[id]; ok {
		return c, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeChatRepo) GetByWAHAChatID(_ context.Context, w string) (*domain.Chat, error) {
	if c, ok := f.byWAHA[w]; ok {
		return c, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeChatRepo) List(_ context.Context) ([]domain.Chat, error) { return nil, nil }
func (f *fakeChatRepo) Update(_ context.Context, c *domain.Chat) error {
	f.byID[c.ID] = c
	f.byWAHA[c.WAHAChatID] = c
	return nil
}
func (f *fakeChatRepo) Delete(_ context.Context, _ string) error { return nil }

type fakeBatchRepo struct {
	batches map[string]*domain.MessageBatch
}

func (f *fakeBatchRepo) GetOpenByChat(_ context.Context, chatID string) (*domain.MessageBatch, error) {
	for _, b := range f.batches {
		if b.ChatID == chatID && b.Status == domain.BatchStatusOpen {
			return b, nil
		}
	}
	return nil, domain.ErrNotFound
}
func (f *fakeBatchRepo) GetByID(_ context.Context, id string) (*domain.MessageBatch, error) {
	if b, ok := f.batches[id]; ok {
		return b, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeBatchRepo) Create(_ context.Context, b *domain.MessageBatch) error {
	cp := *b
	f.batches[b.ID] = &cp
	return nil
}
func (f *fakeBatchRepo) Update(_ context.Context, b *domain.MessageBatch) error {
	cp := *b
	f.batches[b.ID] = &cp
	return nil
}
func (f *fakeBatchRepo) CloseAndQueue(_ context.Context, id string, closedAt time.Time) error {
	b, ok := f.batches[id]
	if !ok {
		return domain.ErrNotFound
	}
	b.Status = domain.BatchStatusQueued
	b.ClosedAt = &closedAt
	return nil
}

type fakeMsgRepo struct {
	msgs   map[string]*domain.Message
	byWAHA map[string]*domain.Message
}

func (f *fakeMsgRepo) Create(_ context.Context, m *domain.Message) error {
	if _, dup := f.byWAHA[m.WAHAMessageID]; dup {
		return domain.ErrDuplicate
	}
	cp := *m
	f.msgs[m.ID] = &cp
	f.byWAHA[m.WAHAMessageID] = &cp
	return nil
}
func (f *fakeMsgRepo) GetByID(_ context.Context, id string) (*domain.Message, error) {
	if m, ok := f.msgs[id]; ok {
		return m, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeMsgRepo) GetByWAHAMessageID(_ context.Context, w string) (*domain.Message, error) {
	if m, ok := f.byWAHA[w]; ok {
		return m, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeMsgRepo) ListByBatch(_ context.Context, batchID string) ([]domain.Message, error) {
	var out []domain.Message
	for _, m := range f.msgs {
		if m.BatchID != nil && *m.BatchID == batchID {
			out = append(out, *m)
		}
	}
	return out, nil
}
func (f *fakeMsgRepo) ListRecentByChat(_ context.Context, chatID string, _ int) ([]domain.Message, error) {
	var out []domain.Message
	for _, m := range f.msgs {
		if m.ChatID == chatID {
			out = append(out, *m)
		}
	}
	return out, nil
}
func (f *fakeMsgRepo) UpdateOCRAndWeight(_ context.Context, id, ocr string, w float64) error {
	if m, ok := f.msgs[id]; ok {
		m.OCRText = ocr
		m.Weight = w
	}
	return nil
}

type fakeQueue struct {
	enqueuedBatches []string
	delays          []time.Duration
	approvalJobs    map[string]string
	extended        int
}

func (f *fakeQueue) EnqueueBatch(_ context.Context, batchID string, delay time.Duration) (string, error) {
	f.enqueuedBatches = append(f.enqueuedBatches, batchID)
	f.delays = append(f.delays, delay)
	return "job-" + batchID, nil
}
func (f *fakeQueue) EnqueueApprovalExecution(_ context.Context, approvalID string, delay time.Duration) (string, error) {
	id := "app-job-" + approvalID
	f.approvalJobs[id] = approvalID
	f.delays = append(f.delays, delay)
	return id, nil
}
func (f *fakeQueue) EnqueueDiscovery(_ context.Context, chatID string) (string, error) {
	return "disc-job-" + chatID, nil
}
func (f *fakeQueue) DeleteApprovalJob(_ context.Context, jobID string) error {
	delete(f.approvalJobs, jobID)
	return nil
}
func (f *fakeQueue) Extend(_ context.Context, _ string, _ time.Duration) error {
	f.extended++
	return nil
}
