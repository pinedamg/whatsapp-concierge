package services_test

import (
	"context"
	"testing"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

func TestSandboxServiceInspectAndSimulate(t *testing.T) {
	ctx := context.Background()
	cats := &memCatRepo{items: map[string]*domain.Category{
		"cat1": {ID: "cat1", Name: "Padel", AutonomyMode: domain.AutonomySummaryOnly},
	}}
	chats := &fakeChatRepo{
		byID: map[string]*domain.Chat{
			"c1": {ID: "c1", CategoryID: "cat1", Name: "Padel San Ramon", CustomNoise: []string{"abu"}},
		},
		byWAHA: map[string]*domain.Chat{},
	}
	rules := &memRuleRepo{items: map[string]*domain.Rule{
		"r1": {
			ID:             "r1",
			CategoryID:     "cat1",
			Name:           "Partidos",
			Enabled:        true,
			Keywords:       []string{"cancha", "remeros"},
			DetectDatetime: true,
			Action:         domain.AutonomySummaryOnly,
		},
	}}
	msgs := &fakeMsgRepo{
		msgs: map[string]*domain.Message{
			"m1": {ID: "m1", ChatID: "c1", Body: "ok", Timestamp: time.Now().UTC().Add(-2 * time.Minute)},
			"m2": {ID: "m2", ChatID: "c1", Body: "abu", Timestamp: time.Now().UTC().Add(-1 * time.Minute)},
			"m3": {ID: "m3", ChatID: "c1", Body: "Mañana 21hs cancha 4 Remeros", Timestamp: time.Now().UTC()},
		},
		byWAHA: map[string]*domain.Message{},
	}
	llm := &stubLLM{
		analysis: &domain.LLMAnalysis{
			Title:          "Partido Remeros",
			Summary:        "Juegan mañana 21hs en cancha 4.",
			IsEvent:        true,
			Date:           "2026-12-26",
			Time:           "21:00",
			Location:       "Remeros Cancha 4",
			SuggestedReply: "",
			Confidence:     0.9,
			Reasoning:      "Fecha y lugar claros",
		},
	}

	svc := services.NewSandboxService(chats, cats, rules, msgs, services.NewHeuristicFilter(), services.NewDeterministicScorer(nil), func() ports.LLMGateway { return llm })

	inspected, err := svc.InspectHistory(ctx, "c1", 50)
	if err != nil {
		t.Fatalf("InspectHistory failed: %v", err)
	}
	if inspected.Total != 3 || inspected.NoiseCount != 2 || inspected.MatchedCount != 1 {
		t.Fatalf("unexpected inspect counts: %+v", inspected)
	}

	// What-If $0 (no LLM call)
	sim0, err := svc.Simulate(ctx, "c1", services.SandboxSimulateInput{
		MessageText: "Viernes 20hs cancha 2",
		UseLLM:      false,
	})
	if err != nil {
		t.Fatalf("Simulate $0 failed: %v", err)
	}
	if sim0.IsNoise || !sim0.WouldTriggerLLM || sim0.MatchedRuleName != "Partidos" {
		t.Fatalf("unexpected sim0 result: %+v", sim0)
	}
	if sim0.PreviewCard != nil {
		t.Fatalf("expected nil PreviewCard when UseLLM=false")
	}

	// Sandbox AI preview (read-only)
	simAI, err := svc.Simulate(ctx, "c1", services.SandboxSimulateInput{
		MessageText: "Mañana 21hs cancha 4 Remeros",
		UseLLM:      true,
	})
	if err != nil {
		t.Fatalf("Simulate AI failed: %v", err)
	}
	if simAI.PreviewCard == nil || simAI.PreviewCard.Title != "Partido Remeros" {
		t.Fatalf("unexpected AI preview card: %+v", simAI.PreviewCard)
	}
}
