package services_test

import (
	"context"
	"testing"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

func TestDryRunServiceFunnelNeverCallsLLM(t *testing.T) {
	ctx := context.Background()
	rules := &memRuleRepo{items: map[string]*domain.Rule{
		"r1": {ID: "r1", CategoryID: "cat1", Name: "Cumple", Enabled: true, Keywords: []string{"cumple"}, DetectDatetime: true},
	}}
	chats := &fakeChatRepo{
		byID:   map[string]*domain.Chat{"c1": {ID: "c1", CustomNoise: []string{"besos"}}},
		byWAHA: map[string]*domain.Chat{},
	}
	msgs := &fakeMsgRepo{
		msgs: map[string]*domain.Message{
			"m1": {ID: "m1", ChatID: "c1", Body: "ok"},
			"m2": {ID: "m2", ChatID: "c1", Body: "besos"},
			"m3": {ID: "m3", ChatID: "c1", Body: "mañana a las 16hs es el cumple de Santi"},
			"m4": {ID: "m4", ChatID: "c1", Body: "hola como estan todos hoy"},
		},
		byWAHA: map[string]*domain.Message{},
	}
	svc := services.NewDryRunService(rules, chats, msgs, services.NewHeuristicFilter(), services.NewDeterministicScorer(nil))
	res, err := svc.Run(ctx, "r1", "c1", 50)
	if err != nil {
		t.Fatalf("DryRun error: %v", err)
	}
	if res.Funnel.Total != 4 || res.Funnel.Noise != 2 || res.Funnel.Passed != 2 || res.Funnel.Matched != 1 {
		t.Fatalf("unexpected funnel: %+v", res.Funnel)
	}
	if len(res.Matches) != 1 || res.Matches[0].MessageID != "m3" {
		t.Fatalf("unexpected matches: %+v", res.Matches)
	}
}

func TestDiscoveryServiceRunAndApply(t *testing.T) {
	ctx := context.Background()
	chats := &fakeChatRepo{
		byID:   map[string]*domain.Chat{"c1": {ID: "c1", CategoryID: "cat1", Name: "Mamás 3ro A", DiscoveryStatus: domain.DiscoveryStatusIdle}},
		byWAHA: map[string]*domain.Chat{},
	}
	msgs := &fakeMsgRepo{
		msgs:   map[string]*domain.Message{"m1": {ID: "m1", ChatID: "c1", Body: "Invitación cumple sábado"}},
		byWAHA: map[string]*domain.Message{},
	}
	rules := &memRuleRepo{items: map[string]*domain.Rule{}}
	events := &stubEvents{}
	llm := &stubLLM{
		provider: "gemini",
		model:    "gemini-3.5-flash-lite",
		proposal: &domain.DiscoveryProposal{
			GroupSummary:  "Grupo escolar",
			NoiseExamples: []string{"gracias", "ok"},
			Topics: []domain.DiscoveryTopic{
				{Name: "Cumpleaños", SuggestedAction: domain.AutonomyApproval, Keywords: []string{"cumple"}},
			},
		},
	}
	seq := 0
	newID := func() string { seq++; return "d-" + string(rune('a'+seq)) }

	svc := services.NewDiscoveryService(chats, msgs, rules, func() ports.LLMGateway { return llm }, events, newID)
	prop, err := svc.RunDiscovery(ctx, "c1")
	if err != nil {
		t.Fatalf("RunDiscovery error: %v", err)
	}
	if prop.GroupSummary != "Grupo escolar" || llm.discoverCalls != 1 {
		t.Fatalf("unexpected discovery result: %+v", prop)
	}
	if chats.byID["c1"].DiscoveryStatus != domain.DiscoveryStatusReady {
		t.Fatalf("status = %q, want ready", chats.byID["c1"].DiscoveryStatus)
	}
	if len(events.events) != 2 {
		t.Fatalf("expected analyzing + ready SSE events, got %d", len(events.events))
	}

	var in services.DiscoveryApplyInput
	in.CustomNoise = []string{"gracias", "buen día"}
	in.Topics = append(in.Topics, services.DiscoveryTopicInput{
		Name: "Cumpleaños", Action: domain.AutonomyApproval, Keywords: []string{"cumple"},
	})

	if err := svc.Apply(ctx, "c1", in); err != nil {
		t.Fatalf("Apply error: %v", err)
	}
	if len(rules.items) != 1 || len(chats.byID["c1"].CustomNoise) != 2 {
		t.Fatalf("expected 1 rule and 2 custom noise items, rules=%d noise=%v", len(rules.items), chats.byID["c1"].CustomNoise)
	}
	if chats.byID["c1"].DiscoveryStatus != domain.DiscoveryStatusIdle {
		t.Fatalf("expected status reset to idle after apply, got %q", chats.byID["c1"].DiscoveryStatus)
	}
	// Idempotency: re-applying same topic should not create duplicate rules.
	in.CustomNoise = nil
	if err := svc.Apply(ctx, "c1", in); err != nil {
		t.Fatalf("second Apply error: %v", err)
	}
	if len(rules.items) != 1 {
		t.Fatalf("expected idempotent rules count 1, got %d", len(rules.items))
	}
	if len(chats.byID["c1"].CustomNoise) != 0 {
		t.Fatalf("expected empty custom noise to be saved, got %v", chats.byID["c1"].CustomNoise)
	}
}

func TestHealthServiceOptionalComponents(t *testing.T) {
	ctx := context.Background()
	h := services.NewHealthService(nil, nil, nil, nil, "")
	rep := h.Report(ctx)
	if rep.WAHA.Status != domain.HealthDisconnected || rep.WAHA.Session != domain.DefaultWAHASession {
		t.Fatalf("unexpected waha health: %+v", rep.WAHA)
	}
	if rep.LLM.Status != domain.HealthUnconfigured {
		t.Fatalf("unexpected llm health: %+v", rep.LLM)
	}
	if rep.Calendar.Status != domain.HealthUnlinked || rep.Calendar.Warning == "" {
		t.Fatalf("unexpected calendar health: %+v", rep.Calendar)
	}
	if rep.FCM.Status != domain.HealthDisabled || rep.FCM.Warning == "" {
		t.Fatalf("unexpected fcm health: %+v", rep.FCM)
	}

	llm := &stubLLM{provider: "openai", model: "gpt-test"}
	h2 := services.NewHealthService(&stubWAHA{connected: true}, func() ports.LLMGateway { return llm }, &stubCal{configured: true, status: domain.HealthLinked}, &stubPush{enabled: true}, "work")
	rep2 := h2.Report(ctx)
	if rep2.WAHA.Status != domain.HealthConnected || rep2.WAHA.Session != "work" {
		t.Fatalf("unexpected waha connected health: %+v", rep2.WAHA)
	}
	if rep2.LLM.Status != domain.HealthOK || rep2.LLM.Provider != "openai" {
		t.Fatalf("unexpected llm ok health: %+v", rep2.LLM)
	}
	if rep2.Calendar.Status != domain.HealthLinked || rep2.FCM.Status != domain.HealthEnabled {
		t.Fatalf("unexpected cal/fcm health: %+v / %+v", rep2.Calendar, rep2.FCM)
	}
}

func TestBatchWorkerLevel1OCREmptyImageDiscarded(t *testing.T) {
	ctx := context.Background()
	chats := &fakeChatRepo{
		byID:   map[string]*domain.Chat{"c1": {ID: "c1", WAHAChatID: "g1@g.us"}},
		byWAHA: map[string]*domain.Chat{"g1@g.us": {ID: "c1", WAHAChatID: "g1@g.us"}},
	}
	batches := &fakeBatchRepo{batches: map[string]*domain.MessageBatch{}}
	msgs := &fakeMsgRepo{msgs: map[string]*domain.Message{}, byWAHA: map[string]*domain.Message{}}
	audits := &memAuditRepo{}
	queue := &fakeQueue{approvalJobs: map[string]string{}}
	seq := 0
	newID := func() string { seq++; return "o-" + string(rune('a'+seq)) }

	bw := services.NewBatchWorker(chats, batches, msgs, audits, queue, services.NewHeuristicFilter(), newID)
	bw.SetMediaOCR(&stubWAHA{mediaData: []byte("img"), mediaMIME: "image/jpeg"}, &stubOCR{text: ""})

	res, err := bw.Ingest(ctx, services.IncomingMessage{
		WAHAMessageID: "w1",
		WAHAChatID:    "g1@g.us",
		Body:          "",
		HasImage:      true,
		MediaURL:      "http://waha/media/1",
	})
	if err != nil {
		t.Fatalf("Ingest error: %v", err)
	}
	if !res.Noise || res.BatchID != "" {
		t.Fatalf("expected empty OCR image discarded as noise, got %+v", res)
	}
	if len(audits.items) != 1 || audits.items[0].PipelineLevel != domain.PipelineLevel1OCR {
		t.Fatalf("expected Level 1 audit discard, got %+v", audits.items)
	}

	bw.SetMediaOCR(&stubWAHA{mediaData: []byte("img"), mediaMIME: "image/jpeg"}, &stubOCR{text: "Reunión viernes 18hs"})
	res2, err := bw.Ingest(ctx, services.IncomingMessage{
		WAHAMessageID: "w2",
		WAHAChatID:    "g1@g.us",
		Body:          "",
		HasImage:      true,
		MediaURL:      "http://waha/media/2",
	})
	if err != nil {
		t.Fatalf("Ingest 2 error: %v", err)
	}
	if res2.Noise || res2.BatchID == "" {
		t.Fatalf("expected OCR image queued in batch, got %+v", res2)
	}
	if got := msgs.byWAHA["w2"].OCRText; got != "Reunión viernes 18hs" {
		t.Fatalf("OCRText = %q, want Reunión viernes 18hs", got)
	}
}
