package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/services"
	"whatsapp-concierge/backend/internal/platform/trace"
)

func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Categories.List(r.Context())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req domain.Category
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "name and autonomy_mode are required")
		return
	}
	if req.AutonomyMode == "" {
		req.AutonomyMode = domain.AutonomyApproval
	}
	req.ID = trace.NewID()
	if err := s.d.Categories.Create(r.Context(), &req); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (s *Server) handleUpdateCategory(w http.ResponseWriter, r *http.Request) {
	c, err := s.d.Categories.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	var req struct {
		Name              *string `json:"name"`
		AutonomyMode      *string `json:"autonomy_mode"`
		ExtraInstructions *string `json:"extra_instructions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	if req.Name != nil {
		c.Name = *req.Name
	}
	if req.AutonomyMode != nil {
		c.AutonomyMode = *req.AutonomyMode
	}
	if req.ExtraInstructions != nil {
		c.ExtraInstructions = *req.ExtraInstructions
	}
	if err := s.d.Categories.Update(r.Context(), c); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Categories.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListChats(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Chats.List(r.Context())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WAHAChatID       string  `json:"waha_chat_id"`
		CategoryID       string  `json:"category_id"`
		Name             string  `json:"name"`
		HistoryDays      *int    `json:"history_days"`
		AutonomyOverride *string `json:"autonomy_override"`
		AutoDiscover     *bool   `json:"auto_discover"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.WAHAChatID == "" || req.CategoryID == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "waha_chat_id and category_id are required")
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
	autoDiscover := true
	if req.AutoDiscover != nil {
		autoDiscover = *req.AutoDiscover
	}
	chat := &domain.Chat{
		ID:               trace.NewID(),
		WAHAChatID:       req.WAHAChatID,
		CategoryID:       req.CategoryID,
		Name:             req.Name,
		HistoryDays:      days,
		AutonomyOverride: req.AutonomyOverride,
		DiscoveryStatus:  domain.DiscoveryStatusIdle,
		CustomNoise:      []string{},
	}
	if err := s.d.Chats.Create(r.Context(), chat); err != nil {
		writeDomainError(w, r, err)
		return
	}
	if autoDiscover && chat.HistoryDays > 0 && s.d.DiscoverySvc != nil && s.d.GetLLM != nil && s.d.GetLLM() != nil {
		s.enqueueDiscovery(r.Context(), chat.ID)
	}
	writeJSON(w, http.StatusCreated, chat)
}

func (s *Server) handleUpdateChat(w http.ResponseWriter, r *http.Request) {
	c, err := s.d.Chats.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	var req struct {
		CategoryID       *string  `json:"category_id"`
		Name             *string  `json:"name"`
		HistoryDays      *int     `json:"history_days"`
		AutonomyOverride *string  `json:"autonomy_override"`
		CustomNoise      []string `json:"custom_noise"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	if req.CategoryID != nil {
		c.CategoryID = *req.CategoryID
	}
	if req.Name != nil {
		c.Name = *req.Name
	}
	if req.HistoryDays != nil {
		if *req.HistoryDays < 0 || *req.HistoryDays > domain.HistoryMaxDays {
			writeError(w, r, http.StatusBadRequest, "validation_error", "history_days must be between 0 and 30")
			return
		}
		c.HistoryDays = *req.HistoryDays
	}
	if req.AutonomyOverride != nil {
		c.AutonomyOverride = req.AutonomyOverride
	}
	if req.CustomNoise != nil {
		c.CustomNoise = req.CustomNoise
	}
	if err := s.d.Chats.Update(r.Context(), c); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleDeleteChat(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Chats.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRefreshChats(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.WAHA.ListChats(r.Context(), s.d.SessionName)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleDiscoveryApply(w http.ResponseWriter, r *http.Request) {
	var in services.DiscoveryApplyInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	if err := s.d.DiscoverySvc.Apply(r.Context(), r.PathValue("id"), in); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "applied"})
}

func (s *Server) enqueueDiscovery(ctx context.Context, chatID string) {
	if s.d.Queue != nil {
		if _, err := s.d.Queue.EnqueueDiscovery(ctx, chatID); err == nil {
			return
		} else if s.d.Logger != nil {
			s.d.Logger.Warn("discovery queue enqueue failed, falling back to goroutine", "chat_id", chatID, "err", err)
		}
	}
	go func() {
		if _, err := s.d.DiscoverySvc.RunDiscovery(context.Background(), chatID); err != nil && s.d.Logger != nil {
			s.d.Logger.Error("discovery failed", "chat_id", chatID, "err", err)
		}
	}()
}

func (s *Server) handleDiscoveryRetry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.d.Chats.GetByID(r.Context(), id); err != nil {
		writeDomainError(w, r, err)
		return
	}
	if s.d.DiscoverySvc != nil {
		s.enqueueDiscovery(r.Context(), id)
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": domain.DiscoveryStatusAnalyzing})
}

func (s *Server) handleDiscoveryPreview(w http.ResponseWriter, r *http.Request) {
	var in services.DiscoveryApplyInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	res, err := s.d.DiscoverySvc.Preview(r.Context(), r.PathValue("id"), in)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListRules(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Rules.List(r.Context())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateRule(w http.ResponseWriter, r *http.Request) {
	var req domain.Rule
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.CategoryID == "" || req.Name == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "category_id and name are required")
		return
	}
	req.ID = trace.NewID()
	if req.Action == "" {
		req.Action = domain.AutonomyApproval
	}
	if req.ConfidenceThreshold <= 0 {
		req.ConfidenceThreshold = domain.DefaultConfidenceThreshold
	}
	if err := s.d.Rules.Create(r.Context(), &req); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (s *Server) handleUpdateRule(w http.ResponseWriter, r *http.Request) {
	rule, err := s.d.Rules.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	var req domain.Rule
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	if req.Name != "" {
		rule.Name = req.Name
	}
	rule.Enabled = req.Enabled
	if req.Keywords != nil {
		rule.Keywords = req.Keywords
	}
	if req.RegexPatterns != nil {
		rule.RegexPatterns = req.RegexPatterns
	}
	rule.DetectDatetime = req.DetectDatetime
	if req.Action != "" {
		rule.Action = req.Action
	}
	if req.RequiredFields != nil {
		rule.RequiredFields = req.RequiredFields
	}
	if req.ConfidenceThreshold > 0 {
		rule.ConfidenceThreshold = req.ConfidenceThreshold
	}
	rule.ExtraInstructions = req.ExtraInstructions
	if err := s.d.Rules.Update(r.Context(), rule); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

func (s *Server) handleDeleteRule(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Rules.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRuleDryRun(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChatID string `json:"chat_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ChatID == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "chat_id is required")
		return
	}
	res, err := s.d.DryRunSvc.Run(r.Context(), r.PathValue("id"), req.ChatID, 200)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
