package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/platform/trace"
)

type batchChatItem struct {
	WAHAChatID string `json:"waha_chat_id"`
	Name       string `json:"name"`
}

func (s *Server) handleCreateChatsBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CategoryID       string          `json:"category_id"`
		Chats            []batchChatItem `json:"chats"`
		HistoryDays      *int            `json:"history_days"`
		AutonomyOverride *string         `json:"autonomy_override"`
		AutoDiscover     *bool           `json:"auto_discover"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	categoryID := strings.TrimSpace(req.CategoryID)
	if categoryID == "" || len(req.Chats) == 0 || len(req.Chats) > 100 {
		writeError(w, r, http.StatusBadRequest, "validation_error", "category_id and 1..100 chats are required")
		return
	}
	days := domain.HistoryDefaultDays
	if req.HistoryDays != nil {
		if *req.HistoryDays < 0 || *req.HistoryDays > domain.HistoryMaxDays {
			writeError(w, r, http.StatusBadRequest, "validation_error", "history_days must be between 0 and 30")
			return
		}
		days = *req.HistoryDays
	}
	if _, err := s.d.Categories.GetByID(r.Context(), categoryID); err != nil {
		writeDomainError(w, r, err)
		return
	}
	autoDiscover := len(req.Chats) <= 3
	if req.AutoDiscover != nil {
		autoDiscover = *req.AutoDiscover
	}

	seen := make(map[string]struct{}, len(req.Chats))
	created := make([]domain.Chat, 0, len(req.Chats))
	skipped := make([]string, 0)
	discoveryEnqueued := 0

	for _, item := range req.Chats {
		wahaChatID := strings.TrimSpace(item.WAHAChatID)
		if wahaChatID == "" {
			continue
		}
		if _, dup := seen[wahaChatID]; dup {
			continue
		}
		seen[wahaChatID] = struct{}{}

		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = wahaChatID
		}
		chat := &domain.Chat{
			ID:               trace.NewID(),
			WAHAChatID:       wahaChatID,
			CategoryID:       categoryID,
			Name:             name,
			HistoryDays:      days,
			AutonomyOverride: req.AutonomyOverride,
			DiscoveryStatus:  domain.DiscoveryStatusIdle,
			CustomNoise:      []string{},
		}
		if err := s.d.Chats.Create(r.Context(), chat); err != nil {
			if errors.Is(err, domain.ErrDuplicate) {
				skipped = append(skipped, wahaChatID)
				continue
			}
			writeDomainError(w, r, err)
			return
		}
		created = append(created, *chat)
		if autoDiscover && chat.HistoryDays > 0 && s.d.DiscoverySvc != nil && s.d.GetLLM != nil && s.d.GetLLM() != nil {
			s.enqueueDiscovery(r.Context(), chat.ID)
			discoveryEnqueued++
		}
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"created":            created,
		"skipped":            skipped,
		"discovery_enqueued": discoveryEnqueued,
	})
}
