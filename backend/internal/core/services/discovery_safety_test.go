package services_test

import (
	"context"
	"testing"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

func TestDiscoveryClampsAutonomousAndStripsNoiseCollisions(t *testing.T) {
	ctx := context.Background()
	cats := &memCatRepo{items: map[string]*domain.Category{
		"cat1": {ID: "cat1", Name: "Padel", AutonomyMode: domain.AutonomySummaryOnly},
	}}
	chats := &fakeChatRepo{
		byID:   map[string]*domain.Chat{"c1": {ID: "c1", CategoryID: "cat1", Name: "Padel San Ramon"}},
		byWAHA: map[string]*domain.Chat{},
	}
	msgs := &fakeMsgRepo{
		msgs:   map[string]*domain.Message{"m1": {ID: "m1", ChatID: "c1", Body: "Cancha 4 reservada miércoles 21hs"}},
		byWAHA: map[string]*domain.Message{},
	}
	rules := &memRuleRepo{items: map[string]*domain.Rule{}}
	llm := &stubLLM{
		proposal: &domain.DiscoveryProposal{
			GroupSummary: "Padel",
			Topics: []domain.DiscoveryTopic{
				{Name: "Pagos", SuggestedAction: domain.AutonomyAutonomous, Keywords: []string{"alias", "enviado"}},
			},
			NoiseExamples: []string{"Enviado", "jaja", "hola"},
		},
	}

	svc := services.NewDiscoveryService(chats, msgs, rules, func() ports.LLMGateway { return llm }, nil, func() string { return "id1" })
	svc.SetCategoryRepo(cats)

	prop, err := svc.RunDiscovery(ctx, "c1")
	if err != nil {
		t.Fatalf("RunDiscovery failed: %v", err)
	}
	if prop.Topics[0].SuggestedAction != domain.AutonomySummaryOnly {
		t.Fatalf("expected autonomous clamped to summary_only, got %q", prop.Topics[0].SuggestedAction)
	}
	for _, n := range prop.NoiseExamples {
		if n == "Enviado" {
			t.Fatalf("expected conflicting noise example 'Enviado' to be stripped, got %v", prop.NoiseExamples)
		}
	}

	prev, err := svc.Preview(ctx, "c1", services.DiscoveryApplyInput{
		Topics: []services.DiscoveryTopicInput{
			{Name: "Partidos", Keywords: []string{"cancha", "enviado"}},
		},
		CustomNoise: []string{"enviado"},
	})
	if err != nil {
		t.Fatalf("Preview failed: %v", err)
	}
	if prev.TotalMessages != 1 || prev.Topics[0].MatchedCount != 1 {
		t.Fatalf("unexpected preview: %+v", prev)
	}
	if len(prev.Topics[0].Conflicts) != 1 || prev.Topics[0].Conflicts[0] != "enviado" {
		t.Fatalf("expected conflict 'enviado', got %+v", prev.Topics[0].Conflicts)
	}
}

type memCatRepo struct{ items map[string]*domain.Category }

func (m *memCatRepo) Create(_ context.Context, c *domain.Category) error { m.items[c.ID] = c; return nil }
func (m *memCatRepo) GetByID(_ context.Context, id string) (*domain.Category, error) {
	if c, ok := m.items[id]; ok {
		return c, nil
	}
	return nil, domain.ErrNotFound
}
func (m *memCatRepo) List(_ context.Context) ([]domain.Category, error) { return nil, nil }
func (m *memCatRepo) Update(_ context.Context, c *domain.Category) error { m.items[c.ID] = c; return nil }
func (m *memCatRepo) Delete(_ context.Context, id string) error          { delete(m.items, id); return nil }
