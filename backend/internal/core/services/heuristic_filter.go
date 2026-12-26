package services

import (
	"strings"
	"unicode"

	"whatsapp-concierge/backend/internal/core/domain"
)

var defaultNoisePhrases = map[string]struct{}{
	"ok": {}, "okay": {}, "okey": {}, "dale": {}, "listo": {}, "genial": {},
	"gracias": {}, "muchas gracias": {}, "mil gracias": {}, "de nada": {},
	"hola": {}, "buen dia": {}, "buenos dias": {}, "buenas tardes": {},
	"buenas noches": {}, "chau": {}, "adios": {}, "nos vemos": {},
	"besos": {}, "beso": {}, "abrazo": {}, "abrazos": {}, "saludos": {},
	"si": {}, "no": {}, "joya": {}, "perfecto": {}, "bien": {}, "excelente": {},
	"jaja": {}, "jajaja": {}, "jajajaja": {}, "je": {}, "jeje": {},
	"bueno": {}, "buenisimo": {}, "me alegro": {}, "felicitaciones": {},
}

// HeuristicFilter implements Level 0 pure-Go noise filtering.
type HeuristicFilter struct {
	minLen int
}

func NewHeuristicFilter() *HeuristicFilter {
	return &HeuristicFilter{minLen: domain.MinMessageLength}
}

// IsNoise returns true if a message should be discarded at Level 0.
// Messages with images are never discarded at Level 0.
func (f *HeuristicFilter) IsNoise(body string, hasImage bool, customNoise []string) bool {
	isNoise, _ := f.ClassifyNoiseReason(body, hasImage, customNoise)
	return isNoise
}

// ClassifyNoiseReason evaluates Level 0 noise filtering and returns the discard reason.
func (f *HeuristicFilter) ClassifyNoiseReason(body string, hasImage bool, customNoise []string) (bool, string) {
	if hasImage {
		return false, ""
	}
	trimmed := strings.TrimSpace(body)
	if len([]rune(trimmed)) < f.minLen {
		return true, "short_or_empty"
	}
	norm := normalizeText(trimmed)
	if norm == "" {
		return true, "short_or_empty"
	}
	if _, ok := defaultNoisePhrases[norm]; ok {
		return true, "default_noise"
	}
	for _, phrase := range customNoise {
		if n := normalizeText(phrase); n != "" && norm == n {
			return true, "custom_noise"
		}
	}
	return false, ""
}

func normalizeText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		r = foldSpanishAccent(r)
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			prevSpace = false
		} else if unicode.IsSpace(r) && !prevSpace {
			b.WriteRune(' ')
			prevSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func foldSpanishAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	default:
		return r
	}
}
