package services_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

type fakeCatRepo struct{ cats map[string]*domain.Category }

func (f *fakeCatRepo) Create(_ context.Context, c *domain.Category) error { f.cats[c.ID] = c; return nil }
func (f *fakeCatRepo) GetByID(_ context.Context, id string) (*domain.Category, error) {
	if c, ok := f.cats[id]; ok {
		return c, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeCatRepo) List(_ context.Context) ([]domain.Category, error) { return nil, nil }
func (f *fakeCatRepo) Update(_ context.Context, c *domain.Category) error { f.cats[c.ID] = c; return nil }
func (f *fakeCatRepo) Delete(_ context.Context, id string) error         { delete(f.cats, id); return nil }

type fakeRuleRepo struct{ rules map[string]*domain.Rule }

func (f *fakeRuleRepo) Create(_ context.Context, r *domain.Rule) error { f.rules[r.ID] = r; return nil }
func (f *fakeRuleRepo) GetByID(_ context.Context, id string) (*domain.Rule, error) {
	if r, ok := f.rules[id]; ok {
		return r, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeRuleRepo) List(_ context.Context) ([]domain.Rule, error) { return nil, nil }
func (f *fakeRuleRepo) ListByCategory(_ context.Context, catID string) ([]domain.Rule, error) {
	var out []domain.Rule
	for _, r := range f.rules {
		if r.CategoryID == catID {
			out = append(out, *r)
		}
	}
	return out, nil
}
func (f *fakeRuleRepo) Update(_ context.Context, r *domain.Rule) error { f.rules[r.ID] = r; return nil }
func (f *fakeRuleRepo) Delete(_ context.Context, id string) error      { delete(f.rules, id); return nil }

type fakeThreadRepo struct {
	threads map[string]*domain.Thread
	links   []domain.ThreadMessage
}

func (f *fakeThreadRepo) Create(_ context.Context, t *domain.Thread) error {
	cp := *t
	f.threads[t.ID] = &cp
	return nil
}
func (f *fakeThreadRepo) GetByID(_ context.Context, id string) (*domain.Thread, error) {
	if t, ok := f.threads[id]; ok {
		cp := *t
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeThreadRepo) ListByCategory(_ context.Context, _ string, _ bool) ([]domain.Thread, error) {
	return nil, nil
}
func (f *fakeThreadRepo) ListRecentByChat(_ context.Context, _ string, _ int) ([]domain.Thread, error) {
	return nil, nil
}
func (f *fakeThreadRepo) Update(_ context.Context, t *domain.Thread) error {
	cp := *t
	f.threads[t.ID] = &cp
	return nil
}
func (f *fakeThreadRepo) MarkRead(_ context.Context, id string) error {
	if t, ok := f.threads[id]; ok {
		t.IsRead = true
	}
	return nil
}
func (f *fakeThreadRepo) LinkMessage(_ context.Context, tm *domain.ThreadMessage) error {
	f.links = append(f.links, *tm)
	return nil
}
func (f *fakeThreadRepo) ListMessages(_ context.Context, _ string) ([]domain.Message, map[string]domain.ThreadMessage, error) {
	return nil, nil, nil
}

type fakeApprovalRepo struct {
	items map[string]*domain.ApprovalRequest
}

func (f *fakeApprovalRepo) Create(_ context.Context, a *domain.ApprovalRequest) error {
	cp := *a
	f.items[a.ID] = &cp
	return nil
}
func (f *fakeApprovalRepo) GetByID(_ context.Context, id string) (*domain.ApprovalRequest, error) {
	if a, ok := f.items[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}
func (f *fakeApprovalRepo) ListPending(_ context.Context) ([]domain.ApprovalRequest, error) {
	var out []domain.ApprovalRequest
	for _, a := range f.items {
		if a.Status == domain.ApprovalStatusPending || a.Status == domain.ApprovalStatusUndoPending {
			out = append(out, *a)
		}
	}
	return out, nil
}
func (f *fakeApprovalRepo) CountPending(_ context.Context) (int, error) {
	l, _ := f.ListPending(context.Background())
	return len(l), nil
}
func (f *fakeApprovalRepo) CountConsecutiveUneditedByRule(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (f *fakeApprovalRepo) Update(_ context.Context, a *domain.ApprovalRequest) error {
	cp := *a
	f.items[a.ID] = &cp
	return nil
}

type realFakeAuditRepo struct{ logs []domain.AuditLog }

func (f *realFakeAuditRepo) Create(_ context.Context, a *domain.AuditLog) error {
	f.logs = append(f.logs, *a)
	return nil
}
func (f *realFakeAuditRepo) List(_ context.Context, _ ports.AuditFilter) ([]domain.AuditLog, error) {
	return f.logs, nil
}

type fakeCorrectionRepo struct{ items []domain.CorrectionMemory }

func (f *fakeCorrectionRepo) Create(_ context.Context, c *domain.CorrectionMemory) error {
	f.items = append(f.items, *c)
	return nil
}
func (f *fakeCorrectionRepo) List(_ context.Context, _ int) ([]domain.CorrectionMemory, error) {
	return f.items, nil
}
func (f *fakeCorrectionRepo) ListRecentByCategory(_ context.Context, _ string, _ int) ([]domain.CorrectionMemory, error) {
	return f.items, nil
}
func (f *fakeCorrectionRepo) Delete(_ context.Context, _ string) error { return nil }

type fakeLLM struct {
	analysis *domain.LLMAnalysis
	err      error
	calls    int
}

func (f *fakeLLM) Provider() string { return "fake" }
func (f *fakeLLM) Model() string    { return "fake-1" }
func (f *fakeLLM) Analyze(_ context.Context, _ ports.LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error) {
	f.calls++
	return f.analysis, `{"ok":true}`, f.err
}
func (f *fakeLLM) Discover(_ context.Context, _, _, _ string) (*domain.DiscoveryProposal, string, error) {
	f.calls++
	return &domain.DiscoveryProposal{GroupSummary: "sum"}, `{}`, f.err
}
func (f *fakeLLM) Ping(_ context.Context) (time.Duration, error) { return time.Millisecond, f.err }

type fakeWAHA struct{ sent []string }

func (f *fakeWAHA) CheckConnection(_ context.Context, _ string) (bool, error) { return true, nil }
func (f *fakeWAHA) GetQR(_ context.Context, _ string) (string, string, error) {
	return "qr", "scan_qr", nil
}
func (f *fakeWAHA) ListChats(_ context.Context, _ string) ([]domain.WAHAChatSummary, error) {
	return nil, nil
}
func (f *fakeWAHA) ListMessages(_ context.Context, _, _ string, _ int) ([]domain.WAHAHistoryMessage, error) {
	return nil, nil
}
func (f *fakeWAHA) SendSeen(_ context.Context, _, _ string) error { return nil }
func (f *fakeWAHA) SendText(_ context.Context, _, _, text, _ string) error {
	f.sent = append(f.sent, text)
	return nil
}
func (f *fakeWAHA) DownloadMedia(_ context.Context, _ string) ([]byte, string, error) {
	return nil, "", nil
}

type fakeCalendar struct {
	configured bool
	events     []ports.CalendarEventInput
}

func (f *fakeCalendar) IsConfigured() bool              { return f.configured }
func (f *fakeCalendar) AuthURL(state string) (string, error) { return "https://auth/" + state, nil }
func (f *fakeCalendar) ExchangeCode(_ context.Context, _ string) error { return nil }
func (f *fakeCalendar) Status(_ context.Context) string {
	if f.configured {
		return domain.HealthLinked
	}
	return domain.HealthUnlinked
}
func (f *fakeCalendar) CreateEvent(_ context.Context, in ports.CalendarEventInput) (string, error) {
	f.events = append(f.events, in)
	return fmt.Sprintf("cal-%d", len(f.events)), nil
}

func TestBatchWorkerBurstCreatesSingleOpenBatch(t *testing.T) {
	ctx := context.Background()
	chats := &fakeChatRepo{byWAHA: map[string]*domain.Chat{}, byID: map[string]*domain.Chat{}}
	_ = chats.Create(ctx, &domain.Chat{ID: "c1", WAHAChatID: "111@g.us", CategoryID: "cat1", Name: "Grupo"})
	batches := &fakeBatchRepo{batches: map[string]*domain.MessageBatch{}}
	msgs := &fakeMsgRepo{msgs: map[string]*domain.Message{}, byWAHA: map[string]*domain.Message{}}
	audits := &realFakeAuditRepo{}
	queue := &fakeQueue{approvalJobs: map[string]string{}}

	seq := 0
	newID := func() string { seq++; return fmt.Sprintf("id-%d", seq) }
	w := services.NewBatchWorker(chats, batches, msgs, audits, queue, services.NewHeuristicFilter(), newID)

	var batchID string
	for i := 0; i < 20; i++ {
		res, err := w.Ingest(ctx, services.IncomingMessage{
			WAHAMessageID: fmt.Sprintf("wm-%d", i),
			WAHAChatID:    "111@g.us",
			SenderID:      "u1",
			Body:          fmt.Sprintf("Mensaje importante numero %d sobre el torneo", i),
			TraceID:       "tr",
		})
		if err != nil {
			t.Fatalf("Ingest %d: %v", i, err)
		}
		if !res.Accepted {
			t.Fatalf("expected message %d accepted", i)
		}
		if batchID == "" {
			batchID = res.BatchID
		} else if res.BatchID != batchID {
			t.Fatalf("expected single batch %s, got %s", batchID, res.BatchID)
		}
	}

	if len(batches.batches) != 1 {
		t.Fatalf("expected 1 open batch, got %d", len(batches.batches))
	}
	if len(queue.enqueuedBatches) != 1 {
		t.Fatalf("expected 1 delayed enqueue, got %d", len(queue.enqueuedBatches))
	}
	if queue.delays[0] != domain.BatchInactivityWindow {
		t.Fatalf("expected delay %v, got %v", domain.BatchInactivityWindow, queue.delays[0])
	}

	dupRes, err := w.Ingest(ctx, services.IncomingMessage{WAHAMessageID: "wm-0", WAHAChatID: "111@g.us", Body: "dup"})
	if err != nil || dupRes.Accepted {
		t.Fatalf("expected duplicate ignored, got %+v err=%v", dupRes, err)
	}

	imgRes, err := w.Ingest(ctx, services.IncomingMessage{WAHAMessageID: "wm-img", WAHAChatID: "111@g.us", Body: "", HasImage: true})
	if err != nil || !imgRes.Accepted || imgRes.Noise {
		t.Fatalf("expected image accepted and not noise, got %+v err=%v", imgRes, err)
	}
}
