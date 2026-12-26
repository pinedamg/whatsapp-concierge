package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"whatsapp-concierge/backend/internal/core/services"
)

func (s *Server) handleConsolidatedHealth(w http.ResponseWriter, r *http.Request) {
	rep := s.d.Health.Report(r.Context())
	s.wahaStateMu.Lock()
	last := s.lastWebhookAt
	s.wahaStateMu.Unlock()
	if !last.IsZero() {
		rep.WAHA.LastWebhookAt = &last
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleChatMessages(w http.ResponseWriter, r *http.Request) {
	if s.d.SandboxSvc == nil {
		writeError(w, r, http.StatusServiceUnavailable, "unavailable", "sandbox service not configured")
		return
	}
	limit := 100
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	res, err := s.d.SandboxSvc.InspectHistory(r.Context(), r.PathValue("id"), limit)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleChatSandboxSimulate(w http.ResponseWriter, r *http.Request) {
	if s.d.SandboxSvc == nil {
		writeError(w, r, http.StatusServiceUnavailable, "unavailable", "sandbox service not configured")
		return
	}
	var in services.SandboxSimulateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	res, err := s.d.SandboxSvc.Simulate(r.Context(), r.PathValue("id"), in)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
