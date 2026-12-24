package services_test

import (
	"context"
	"strings"
	"testing"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/services"
)

type fakeClassifier struct{}

func (fakeClassifier) ScoreIntent(_ context.Context, text string, _ []string) (float64, error) {
	if strings.Contains(strings.ToLower(text), "cumple") {
		return 0.9, nil
	}
	return 0.1, nil
}

func (fakeClassifier) SameThread(_ context.Context, a, b string) (float64, error) {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if strings.Contains(la, "cumple") && strings.Contains(lb, "cumple") {
		return 0.91, nil
	}
	if strings.Contains(la, "padel") && strings.Contains(lb, "padel") {
		return 0.88, nil
	}
	return 0.12, nil
}

func TestDeterministicScorerWeights(t *testing.T) {
	scorer := services.NewDeterministicScorer(fakeClassifier{})
	rules := []domain.Rule{
		{
			ID:             "r1",
			Enabled:        true,
			Keywords:       []string{"cumple"},
			RegexPatterns:  []string{`(?i)s[aá]bado`},
			DetectDatetime: true,
		},
	}

	msg := domain.Message{
		ID:      "m1",
		Body:    "El cumple de Santi es el sábado 28 a las 16:00",
		OCRText: "Salón Estrella",
	}
	score := scorer.Score(context.Background(), msg, rules, true)
	if score.MatchedRuleID != "r1" {
		t.Fatalf("expected rule r1, got %q", score.MatchedRuleID)
	}
	if score.KeywordScore != domain.WeightKeyword {
		t.Errorf("KeywordScore = %v, want %v", score.KeywordScore, domain.WeightKeyword)
	}
	if score.RegexScore != domain.WeightRegex {
		t.Errorf("RegexScore = %v, want %v", score.RegexScore, domain.WeightRegex)
	}
	if score.DateTimeScore != domain.WeightDateTime {
		t.Errorf("DateTimeScore = %v, want %v", score.DateTimeScore, domain.WeightDateTime)
	}
	if score.OCRScore != domain.WeightOCR {
		t.Errorf("OCRScore = %v, want %v", score.OCRScore, domain.WeightOCR)
	}
	if score.Total != 1.0 {
		t.Errorf("Total capped = %v, want 1.0", score.Total)
	}
}

func TestDeterministicScorerSegmentsTwoThreads(t *testing.T) {
	scorer := services.NewDeterministicScorer(fakeClassifier{})
	msgs := []domain.Message{
		{ID: "1", Body: "Cumple de Santi el sábado"},
		{ID: "2", Body: "Partido de padel jueves 21hs"},
		{ID: "3", Body: "Alguien lleva regalo para el cumple?"},
		{ID: "4", Body: "Yo confirmo padel en cancha 3"},
	}

	threads := scorer.SegmentThreads(context.Background(), msgs)
	if len(threads) != 2 {
		t.Fatalf("expected 2 threads, got %d", len(threads))
	}
	if len(threads[0]) != 2 || threads[0][0].ID != "1" || threads[0][1].ID != "3" {
		t.Errorf("unexpected thread 0: %+v", threads[0])
	}
	if len(threads[1]) != 2 || threads[1][0].ID != "2" || threads[1][1].ID != "4" {
		t.Errorf("unexpected thread 1: %+v", threads[1])
	}
}
