package services_test

import (
	"testing"

	"whatsapp-concierge/backend/internal/core/services"
)

func TestHeuristicFilterIsNoise(t *testing.T) {
	f := services.NewHeuristicFilter()

	tests := []struct {
		name     string
		body     string
		hasImage bool
		custom   []string
		want     bool
	}{
		{"short ok", "ok", false, nil, true},
		{"short empty with image", "", true, nil, false},
		{"short text with image", "hi", true, nil, false},
		{"only emoji", "👍❤️", false, nil, true},
		{"greeting", "Buen día!", false, nil, true},
		{"thanks", "Muchas gracias!!", false, nil, true},
		{"custom noise", "Llegamos al cole", false, []string{"llegamos al cole"}, true},
		{"custom noise accent insensitive", "Llegamos al colé", false, []string{"llegamos al cole"}, true},
		{"substantive event", "El cumple de Santi es el sábado 28 a las 16hs", false, nil, false},
		{"min length boundary 3", "abc", false, nil, true},
		{"min length boundary 4", "abcd", false, nil, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := f.IsNoise(tc.body, tc.hasImage, tc.custom); got != tc.want {
				t.Errorf("IsNoise(%q, %v) = %v, want %v", tc.body, tc.hasImage, got, tc.want)
			}
		})
	}
}
