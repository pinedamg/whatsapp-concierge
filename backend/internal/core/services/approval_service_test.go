package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

type stubEvents struct{ events []domain.SSEEvent }

func (s *stubEvents) Publish(e domain.SSEEvent) { s.events = append(s.events, e) }

type stubPush struct {
	enabled bool
	sent    []ports.PushMessage
}

func (s *stubPush) IsEnabled() bool { return s.enabled }
func (s *stubPush) SendToAll(_ context.Context, msg ports.PushMessage) error {
	s.sent = append(s.sent, msg)
	return nil
}

type stubWAHA struct {
	connected bool
	sentTexts []string
	mediaData []byte
	mediaMIME string
}

func (s *stubWAHA) CheckConnection(_ context.Context, _ string) (bool, error) { return s.connected, nil }
func (s *stubWAHA) GetQR(_ context.Context, _ string) (string, string, error) {
	return "qr", "scan_qr", nil
}
func (s *stubWAHA) ListChats(_ context.Context, _ string) ([]domain.WAHAChatSummary, error) {
	return nil, nil
}
func (s *stubWAHA) ListMessages(_ context.Context, _, _ string, _ int) ([]domain.WAHAHistoryMessage, error) {
	return nil, nil
}
func (s *stubWAHA) SendSeen(_ context.Context, _, _ string) error { return nil }
func (s *stubWAHA) SendText(_ context.Context, _, _, text, _ string) error {
	s.sentTexts = append(s.sentTexts, text)
	return nil
}
func (s *stubWAHA) DownloadMedia(_ context.Context, _ string) ([]byte, string, error) {
	return s.mediaData, s.mediaMIME, nil
}

type stubOCR struct {
	text string
	err  error
}

func (s *stubOCR) ExtractText(_ context.Context, _ []byte, _ string) (string, error) {
	return s.text, s.err
}

type stubCal struct {
	configured bool
	status     string
	events     []ports.CalendarEventInput
}

func (s *stubCal) IsConfigured() bool                          { return s.configured }
func (s *stubCal) Status(_ context.Context) string             { return s.status }
func (s *stubCal) AuthURL(state string) (string, error)        { return "https://auth/" + state, nil }
func (s *stubCal) ExchangeCode(_ context.Context, _ string) error { return nil }
func (s *stubCal) CreateEvent(_ context.Context, ev ports.CalendarEventInput) (string, error) {
	s.events = append(s.events, ev)
	return "cal-ev-1", nil
}

type stubLLM struct {
	provider      string
	model         string
	discoverCalls int
	proposal      *domain.DiscoveryProposal
	analysis      *domain.LLMAnalysis
	err           error
}

func (s *stubLLM) Provider() string { return s.provider }
func (s *stubLLM) Model() string    { return s.model }
func (s *stubLLM) Analyze(_ context.Context, _ ports.LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error) {
	if s.err != nil {
		return nil, "", s.err
	}
	if s.analysis != nil {
		return s.analysis, "", nil
	}
	return nil, "", errors.New("should not be called")
}
func (s *stubLLM) Discover(_ context.Context, _, _, _ string) (*domain.DiscoveryProposal, string, error) {
	s.discoverCalls++
	if s.err != nil {
		return nil, "", s.err
	}
	return s.proposal, "", nil
}
func (s *stubLLM) Ping(_ context.Context) (time.Duration, error) { return time.Millisecond, nil }

type memApprovalRepo struct{ items map[string]*domain.ApprovalRequest }

func (m *memApprovalRepo) Create(_ context.Context, a *domain.ApprovalRequest) error {
	cp := *a
	m.items[a.ID] = &cp
	return nil
}
func (m *memApprovalRepo) GetByID(_ context.Context, id string) (*domain.ApprovalRequest, error) {
	if a, ok := m.items[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}
func (m *memApprovalRepo) ListPending(_ context.Context) ([]domain.ApprovalRequest, error) {
	var out []domain.ApprovalRequest
	for _, a := range m.items {
		if a.Status == domain.ApprovalStatusPending || a.Status == domain.ApprovalStatusUndoPending {
			out = append(out, *a)
		}
	}
	return out, nil
}
func (m *memApprovalRepo) CountPending(_ context.Context) (int, error) {
	list, _ := m.ListPending(context.Background())
	return len(list), nil
}
func (m *memApprovalRepo) CountConsecutiveUneditedByRule(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (m *memApprovalRepo) Update(_ context.Context, a *domain.ApprovalRequest) error {
	cp := *a
	m.items[a.ID] = &cp
	return nil
}

type memThreadRepo struct{ items map[string]*domain.Thread }

func (m *memThreadRepo) Create(_ context.Context, t *domain.Thread) error {
	cp := *t
	m.items[t.ID] = &cp
	return nil
}
func (m *memThreadRepo) GetByID(_ context.Context, id string) (*domain.Thread, error) {
	if t, ok := m.items[id]; ok {
		cp := *t
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}
func (m *memThreadRepo) ListByCategory(_ context.Context, _ string, _ bool) ([]domain.Thread, error) {
	return nil, nil
}
func (m *memThreadRepo) ListRecentByChat(_ context.Context, _ string, _ int) ([]domain.Thread, error) {
	return nil, nil
}
func (m *memThreadRepo) Update(_ context.Context, t *domain.Thread) error {
	cp := *t
	m.items[t.ID] = &cp
	return nil
}
func (m *memThreadRepo) MarkRead(_ context.Context, id string) error {
	if t, ok := m.items[id]; ok {
		t.IsRead = true
	}
	return nil
}
func (m *memThreadRepo) LinkMessage(_ context.Context, _ *domain.ThreadMessage) error { return nil }
func (m *memThreadRepo) ListMessages(_ context.Context, _ string) ([]domain.Message, map[string]domain.ThreadMessage, error) {
	return nil, nil, nil
}

type memRuleRepo struct{ items map[string]*domain.Rule }

func (m *memRuleRepo) Create(_ context.Context, r *domain.Rule) error {
	cp := *r
	m.items[r.ID] = &cp
	return nil
}
func (m *memRuleRepo) GetByID(_ context.Context, id string) (*domain.Rule, error) {
	if r, ok := m.items[id]; ok {
		cp := *r
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}
func (m *memRuleRepo) List(_ context.Context) ([]domain.Rule, error)           { return nil, nil }
func (m *memRuleRepo) ListByCategory(_ context.Context, catID string) ([]domain.Rule, error) {
	var out []domain.Rule
	for _, r := range m.items {
		if r.CategoryID == catID {
			out = append(out, *r)
		}
	}
	return out, nil
}
func (m *memRuleRepo) Update(_ context.Context, r *domain.Rule) error {
	cp := *r
	m.items[r.ID] = &cp
	return nil
}
func (m *memRuleRepo) Delete(_ context.Context, id string) error { delete(m.items, id); return nil }

type memCorrectionRepo struct{ items []domain.CorrectionMemory }

func (m *memCorrectionRepo) Create(_ context.Context, c *domain.CorrectionMemory) error {
	m.items = append(m.items, *c)
	return nil
}
func (m *memCorrectionRepo) List(_ context.Context, _ int) ([]domain.CorrectionMemory, error) {
	return m.items, nil
}
func (m *memCorrectionRepo) ListRecentByCategory(_ context.Context, _ string, _ int) ([]domain.CorrectionMemory, error) {
	return m.items, nil
}
func (m *memCorrectionRepo) Delete(_ context.Context, _ string) error { return nil }

type memAuditRepo struct{ items []domain.AuditLog }

func (m *memAuditRepo) Create(_ context.Context, a *domain.AuditLog) error {
	m.items = append(m.items, *a)
	return nil
}
func (m *memAuditRepo) List(_ context.Context, _ ports.AuditFilter) ([]domain.AuditLog, error) {
	return m.items, nil
}

func TestApprovalServiceApproveUndoEditRejectExecute(t *testing.T) {
	ctx := context.Background()
	seq := 0
	newID := func() string { seq++; return "id-" + string(rune('a'+seq)) }

	approvals := &memApprovalRepo{items: map[string]*domain.ApprovalRequest{
		"a1": {
			ID:       "a1",
			ThreadID: "t1",
			Status:   domain.ApprovalStatusPending,
			ProposedPayload: domain.ProposedPayload{
				Date:            "2026-12-28",
				Time:            "16:00",
				Location:        "Salón",
				ReplyText:       "Ahí estaremos",
				CalendarEnabled: true,
			},
		},
	}}
	threads := &memThreadRepo{items: map[string]*domain.Thread{
		"t1": {ID: "t1", ChatID: "c1", CategoryID: "cat1", Title: "Cumple", Summary: "Cumple Santi"},
	}}
	chats := &fakeChatRepo{
		byID:   map[string]*domain.Chat{"c1": {ID: "c1", WAHAChatID: "123@g.us"}},
		byWAHA: map[string]*domain.Chat{"123@g.us": {ID: "c1", WAHAChatID: "123@g.us"}},
	}
	corrections := &memCorrectionRepo{}
	queue := &fakeQueue{approvalJobs: map[string]string{}}
	waha := &stubWAHA{}
	cal := &stubCal{configured: true, status: domain.HealthLinked}
	events := &stubEvents{}

	svc := services.NewApprovalService(approvals, threads, chats, corrections, queue, waha, cal, events, "default", newID)

	a, deadline, err := svc.Approve(ctx, "a1")
	if err != nil {
		t.Fatalf("Approve error: %v", err)
	}
	if a.Status != domain.ApprovalStatusUndoPending || time.Until(deadline) <= 0 || len(queue.approvalJobs) != 1 {
		t.Fatalf("unexpected approve state: status=%q jobs=%d", a.Status, len(queue.approvalJobs))
	}

	undone, err := svc.Undo(ctx, "a1")
	if err != nil {
		t.Fatalf("Undo error: %v", err)
	}
	if undone.Status != domain.ApprovalStatusPending || len(queue.approvalJobs) != 0 {
		t.Fatalf("unexpected undo state: status=%q jobs=%d", undone.Status, len(queue.approvalJobs))
	}

	if _, err := svc.Undo(ctx, "a1"); !errors.Is(err, domain.ErrUndoWindowExpired) {
		t.Fatalf("expected ErrUndoWindowExpired, got %v", err)
	}

	edited := domain.ProposedPayload{
		Date:            "2026-12-28",
		Time:            "17:00",
		Location:        "Casa",
		ReplyText:       "Vamos a las 17",
		CalendarEnabled: true,
	}
	execd, err := svc.EditAndExecute(ctx, "a1", edited)
	if err != nil {
		t.Fatalf("EditAndExecute error: %v", err)
	}
	if execd.Status != domain.ApprovalStatusExecuted || len(corrections.items) != 1 {
		t.Fatalf("unexpected executed state: status=%q corrections=%d", execd.Status, len(corrections.items))
	}
	if len(cal.events) != 1 || len(waha.sentTexts) != 1 {
		t.Fatalf("expected calendar+waha execution, cal=%d waha=%d", len(cal.events), len(waha.sentTexts))
	}
	if th := threads.items["t1"]; th.ExecutionBadge == nil || *th.ExecutionBadge != domain.ExecutionBadgeScheduledAndReplied {
		t.Fatalf("expected scheduled_and_replied badge, got %+v", th.ExecutionBadge)
	}

	approvals.items["a2"] = &domain.ApprovalRequest{ID: "a2", ThreadID: "t1", Status: domain.ApprovalStatusPending}
	if _, err := svc.Reject(ctx, "a2", "invalid_reason"); err == nil {
		t.Fatal("expected error for invalid rejection reason")
	}
	rej, err := svc.Reject(ctx, "a2", domain.RejectionNoise)
	if err != nil || rej.Status != domain.ApprovalStatusRejected {
		t.Fatalf("Reject error=%v status=%v", err, rej)
	}
}
