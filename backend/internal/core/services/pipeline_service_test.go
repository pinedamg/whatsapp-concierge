package services_test

import (
	"context"
	"fmt"
	"testing"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

func newPipelineFixture(mode string, isHistory, isBacklog bool, llm *fakeLLM) (*services.PipelineService, *fakeApprovalRepo, *fakeThreadRepo, *fakeWAHA, *fakeCalendar, *fakeQueue) {
	ctx := context.Background()
	cats := &fakeCatRepo{cats: map[string]*domain.Category{
		"cat1": {ID: "cat1", Name: "Colegio", AutonomyMode: mode},
	}}
	chats := &fakeChatRepo{byWAHA: map[string]*domain.Chat{}, byID: map[string]*domain.Chat{}}
	_ = chats.Create(ctx, &domain.Chat{ID: "ch1", WAHAChatID: "123@g.us", CategoryID: "cat1", Name: "3ro A"})
	rules := &fakeRuleRepo{rules: map[string]*domain.Rule{
		"r1": {
			ID:                  "r1",
			CategoryID:          "cat1",
			Name:                "Cumpleaños",
			Enabled:             true,
			Keywords:            []string{"cumple"},
			DetectDatetime:      true,
			Action:              mode,
			RequiredFields:      []string{"date", "time", "location"},
			ConfidenceThreshold: 0.75,
		},
	}}
	batchID := "b1"
	batches := &fakeBatchRepo{batches: map[string]*domain.MessageBatch{
		batchID: {ID: batchID, ChatID: "ch1", Status: domain.BatchStatusQueued, IsHistory: isHistory, IsReconnectBacklog: isBacklog},
	}}
	msgs := &fakeMsgRepo{msgs: map[string]*domain.Message{
		"m1": {ID: "m1", WAHAMessageID: "w1", ChatID: "ch1", BatchID: &batchID, SenderID: "u1", Body: "El cumple de Santi es el sábado 28 a las 16:00"},
	}, byWAHA: map[string]*domain.Message{}}
	threads := &fakeThreadRepo{threads: map[string]*domain.Thread{}}
	approvals := &fakeApprovalRepo{items: map[string]*domain.ApprovalRequest{}}
	audits := &realFakeAuditRepo{}
	corrections := &fakeCorrectionRepo{}
	queue := &fakeQueue{approvalJobs: map[string]string{}}
	waha := &fakeWAHA{}
	cal := &fakeCalendar{configured: true}

	seq := 0
	p := services.NewPipelineService(services.PipelineDeps{
		Categories:  cats,
		Chats:       chats,
		Rules:       rules,
		Batches:     batches,
		Messages:    msgs,
		Threads:     threads,
		Approvals:   approvals,
		Audits:      audits,
		Corrections: corrections,
		Queue:       queue,
		Scorer:      services.NewDeterministicScorer(nil),
		LLM:         func() ports.LLMGateway { return llm },
		WAHA:        waha,
		Calendar:    cal,
		NewID:       func() string { seq++; return fmt.Sprintf("gen-%d", seq) },
	})
	return p, approvals, threads, waha, cal, queue
}

func TestPipelineDegradesOnHistoryAndBacklogAndMissingFields(t *testing.T) {
	fullAnalysis := &domain.LLMAnalysis{
		Title: "Cumple", Summary: "Sábado", IsEvent: true,
		Date: "2026-12-28", Time: "16:00", Location: "Salón X",
		SuggestedReply: "Vamos!", Confidence: 0.95,
	}

	// History import MUST degrade to approval even in autonomous mode.
	p, approvals, _, waha, cal, queue := newPipelineFixture(domain.AutonomyAutonomous, true, false, &fakeLLM{analysis: fullAnalysis})
	if err := p.ProcessBatch(context.Background(), "b1", "job-1", "tr-1"); err != nil {
		t.Fatalf("ProcessBatch history: %v", err)
	}
	if len(waha.sent) != 0 || len(cal.events) != 0 {
		t.Fatal("autonomous action MUST NOT execute on history import")
	}
	if len(approvals.items) != 1 || queue.extended == 0 {
		t.Fatalf("expected 1 approval and queue Extend called, got approvals=%d extended=%d", len(approvals.items), queue.extended)
	}
	for _, a := range approvals.items {
		if a.FallSafeReason == nil || *a.FallSafeReason != domain.FallSafeHistoryImport {
			t.Errorf("expected fall_safe_reason=%s, got %v", domain.FallSafeHistoryImport, a.FallSafeReason)
		}
	}

	// Missing required field MUST degrade to approval.
	missingLoc := *fullAnalysis
	missingLoc.Location = ""
	p2, approvals2, _, waha2, cal2, _ := newPipelineFixture(domain.AutonomyAutonomous, false, false, &fakeLLM{analysis: &missingLoc})
	if err := p2.ProcessBatch(context.Background(), "b1", "job-2", "tr-2"); err != nil {
		t.Fatalf("ProcessBatch missing field: %v", err)
	}
	if len(waha2.sent) != 0 || len(cal2.events) != 0 {
		t.Fatal("autonomous action MUST NOT execute when required field is missing")
	}
	for _, a := range approvals2.items {
		if a.FallSafeReason == nil || *a.FallSafeReason != domain.FallSafeMissingRequired {
			t.Errorf("expected fall_safe_reason=%s, got %v", domain.FallSafeMissingRequired, a.FallSafeReason)
		}
	}

	// Autonomous happy path executes both calendar and reply.
	p3, approvals3, threads3, waha3, cal3, _ := newPipelineFixture(domain.AutonomyAutonomous, false, false, &fakeLLM{analysis: fullAnalysis})
	if err := p3.ProcessBatch(context.Background(), "b1", "job-3", "tr-3"); err != nil {
		t.Fatalf("ProcessBatch autonomous: %v", err)
	}
	if len(approvals3.items) != 0 {
		t.Fatalf("expected 0 approvals, got %d", len(approvals3.items))
	}
	if len(waha3.sent) != 1 || len(cal3.events) != 1 {
		t.Fatalf("expected 1 reply and 1 calendar event, got sent=%d events=%d", len(waha3.sent), len(cal3.events))
	}
	if len(threads3.threads) != 1 {
		t.Fatalf("expected 1 thread, got %d", len(threads3.threads))
	}
}

func TestDryRunNeverCallsLLM(t *testing.T) {
	ctx := context.Background()
	rules := &fakeRuleRepo{rules: map[string]*domain.Rule{
		"r1": {ID: "r1", Enabled: true, Keywords: []string{"cumple"}, DetectDatetime: true},
	}}
	chats := &fakeChatRepo{byWAHA: map[string]*domain.Chat{}, byID: map[string]*domain.Chat{
		"ch1": {ID: "ch1", CustomNoise: []string{"gracias total"}},
	}}
	msgs := &fakeMsgRepo{msgs: map[string]*domain.Message{
		"1": {ID: "1", ChatID: "ch1", Body: "ok"},
		"2": {ID: "2", ChatID: "ch1", Body: "Cumple de Santi el sábado 28 a las 16:00"},
	}, byWAHA: map[string]*domain.Message{}}

	svc := services.NewDryRunService(rules, chats, msgs, services.NewHeuristicFilter(), services.NewDeterministicScorer(nil))
	res, err := svc.Run(ctx, "r1", "ch1", 50)
	if err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	if res.Funnel.Total != 2 || res.Funnel.Noise != 1 || res.Funnel.Passed != 1 || res.Funnel.Matched != 1 {
		t.Fatalf("unexpected funnel: %+v", res.Funnel)
	}
}

func TestApprovalUndoAndReject(t *testing.T) {
	ctx := context.Background()
	chats := &fakeChatRepo{byWAHA: map[string]*domain.Chat{}, byID: map[string]*domain.Chat{
		"ch1": {ID: "ch1", WAHAChatID: "123@g.us", CategoryID: "cat1"},
	}}
	threads := &fakeThreadRepo{threads: map[string]*domain.Thread{
		"t1": {ID: "t1", ChatID: "ch1", CategoryID: "cat1", Title: "Cumple", Status: domain.ThreadStatusPending},
	}}
	approvals := &fakeApprovalRepo{items: map[string]*domain.ApprovalRequest{
		"a1": {
			ID: "a1", ThreadID: "t1", Status: domain.ApprovalStatusPending,
			ProposedAction:  domain.ProposedActionBoth,
			ProposedPayload: domain.ProposedPayload{Date: "2026-12-28", Time: "16:00", ReplyText: "Vamos!", CalendarEnabled: true},
		},
	}}
	corrections := &fakeCorrectionRepo{}
	queue := &fakeQueue{approvalJobs: map[string]string{}}
	waha := &fakeWAHA{}
	cal := &fakeCalendar{configured: true}
	seq := 0
	svc := services.NewApprovalService(approvals, threads, chats, corrections, queue, waha, cal, nil, "default", func() string { seq++; return fmt.Sprintf("id-%d", seq) })

	a, _, err := svc.Approve(ctx, "a1")
	if err != nil || a.Status != domain.ApprovalStatusUndoPending {
		t.Fatalf("Approve: %+v err=%v", a, err)
	}
	if len(queue.approvalJobs) != 1 || queue.delays[0] != domain.UndoWindowDelay {
		t.Fatalf("expected 5s delayed job, got jobs=%d delays=%v", len(queue.approvalJobs), queue.delays)
	}

	undone, err := svc.Undo(ctx, "a1")
	if err != nil || undone.Status != domain.ApprovalStatusPending {
		t.Fatalf("Undo: %+v err=%v", undone, err)
	}
	if len(queue.approvalJobs) != 0 {
		t.Fatal("expected delayed job cancelled on Undo")
	}

	rej, err := svc.Reject(ctx, "a1", domain.RejectionNoise)
	if err != nil || rej.Status != domain.ApprovalStatusRejected {
		t.Fatalf("Reject: %+v err=%v", rej, err)
	}
	if len(corrections.items) != 1 {
		t.Fatalf("expected rejection saved to correction_memory, got %d", len(corrections.items))
	}
}
