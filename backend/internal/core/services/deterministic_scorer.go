package services

import (
	"context"
	"regexp"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

var spanishDateTimeRegex = regexp.MustCompile(
	`(?i)\b(\d{1,2}[/-]\d{1,2}([/-]\d{2,4})?|\d{1,2}:\d{2}|\d{1,2}\s*(hs|h|hrs)|lunes|martes|mi[eé]rcoles|jueves|viernes|s[aá]bado|domingo|ma[ñn]ana|pasado ma[ñn]ana|enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|octubre|noviembre|diciembre)\b`,
)

// DeterministicScorer implements Level 2 scoring and thread segmentation.
type DeterministicScorer struct {
	classifier ports.ClassifierGateway
}

func NewDeterministicScorer(classifier ports.ClassifierGateway) *DeterministicScorer {
	return &DeterministicScorer{classifier: classifier}
}

// Score evaluates a message against rules using keywords, regex, Spanish date/time, OCR, and optional ML intent.
func (s *DeterministicScorer) Score(ctx context.Context, msg domain.Message, rules []domain.Rule, useML bool) domain.ScoreBreakdown {
	combined := strings.TrimSpace(msg.Body + " " + msg.OCRText)
	norm := normalizeText(combined)

	best := domain.ScoreBreakdown{}
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		var b domain.ScoreBreakdown
		b.MatchedRuleID = rule.ID

		for _, kw := range rule.Keywords {
			if nkw := normalizeText(kw); nkw != "" && strings.Contains(norm, nkw) {
				b.KeywordScore = domain.WeightKeyword
				break
			}
		}

		for _, pat := range rule.RegexPatterns {
			re, err := regexp.Compile(pat)
			if err != nil {
				continue
			}
			if re.MatchString(combined) {
				b.RegexScore = domain.WeightRegex
				break
			}
		}

		if rule.DetectDatetime && spanishDateTimeRegex.MatchString(combined) {
			b.DateTimeScore = domain.WeightDateTime
		}

		if strings.TrimSpace(msg.OCRText) != "" {
			b.OCRScore = domain.WeightOCR
		}

		if useML && s.classifier != nil && combined != "" {
			if intent, err := s.classifier.ScoreIntent(ctx, combined, rule.Keywords); err == nil && intent > 0 {
				if intent > 1 {
					intent = 1
				}
				b.MLIntentScore = intent * domain.WeightMLIntent
			}
		}

		b.Total = b.KeywordScore + b.RegexScore + b.DateTimeScore + b.OCRScore + b.MLIntentScore
		if b.Total > 1.0 {
			b.Total = 1.0
		}
		if b.Total > best.Total {
			best = b
		}
	}

	// Even if no rule matched, detect OCR/datetime baseline if no enabled rules exist.
	if best.MatchedRuleID == "" && strings.TrimSpace(msg.OCRText) != "" {
		best.OCRScore = domain.WeightOCR
		best.Total = domain.WeightOCR
	}
	return best
}

// SegmentThreads groups messages into independent threads using SameThread similarity >= ThreadSimilarityThreshold.
func (s *DeterministicScorer) SegmentThreads(ctx context.Context, msgs []domain.Message) [][]domain.Message {
	if len(msgs) == 0 {
		return nil
	}
	var groups [][]domain.Message
	for _, msg := range msgs {
		text := strings.TrimSpace(msg.Body + " " + msg.OCRText)
		placed := false
		for i := range groups {
			anchor := groups[i][0]
			anchorText := strings.TrimSpace(anchor.Body + " " + anchor.OCRText)
			sim := s.similarity(ctx, anchorText, text)
			if sim >= domain.ThreadSimilarityThreshold {
				groups[i] = append(groups[i], msg)
				placed = true
				break
			}
		}
		if !placed {
			groups = append(groups, []domain.Message{msg})
		}
	}
	return groups
}

func (s *DeterministicScorer) similarity(ctx context.Context, a, b string) float64 {
	if s.classifier != nil {
		if sim, err := s.classifier.SameThread(ctx, a, b); err == nil {
			return sim
		}
	}
	// Deterministic Jaccard token fallback when ML model is absent.
	return jaccardSimilarity(a, b)
}

func jaccardSimilarity(a, b string) float64 {
	toksA := tokenSet(normalizeText(a))
	toksB := tokenSet(normalizeText(b))
	if len(toksA) == 0 || len(toksB) == 0 {
		return 0
	}
	inter := 0
	for t := range toksA {
		if _, ok := toksB[t]; ok {
			inter++
		}
	}
	union := len(toksA) + len(toksB) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func tokenSet(norm string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, tok := range strings.Fields(norm) {
		if len([]rune(tok)) >= 3 {
			set[tok] = struct{}{}
		}
	}
	return set
}
