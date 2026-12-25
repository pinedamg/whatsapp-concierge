package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"whatsapp-concierge/backend/internal/adapters/outbound/llm"
	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/platform/crypto"
)

func (s *Server) handleGetLLMSettings(w http.ResponseWriter, r *http.Request) {
	cfg := s.d.GetLLMSettings(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":       cfg.Provider,
		"model":          cfg.Model,
		"base_url":       cfg.BaseURL,
		"configured":     cfg.Provider != "",
		"api_key_masked": crypto.MaskSecret(cfg.APIKey),
	})
}

func (s *Server) handlePutLLMSettings(w http.ResponseWriter, r *http.Request) {
	var req domain.LLMSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}
	if err := s.d.SaveLLMSettings(r.Context(), req); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "saved"})
}

func (s *Server) handleTestLLM(w http.ResponseWriter, r *http.Request) {
	gw := s.d.GetLLM()
	lat, err := gw.Ping(r.Context())
	if err != nil {
		writeError(w, r, http.StatusBadGateway, "llm_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "latency_ms": lat.Milliseconds()})
}

func (s *Server) handleListLLMModels(w http.ResponseWriter, r *http.Request) {
	var req domain.LLMSettings
	_ = json.NewDecoder(r.Body).Decode(&req)
	if s.d.GetLLMSettings != nil {
		stored := s.d.GetLLMSettings(r.Context())
		if strings.TrimSpace(req.Provider) == "" {
			req.Provider = stored.Provider
		}
		if strings.TrimSpace(req.APIKey) == "" && strings.EqualFold(req.Provider, stored.Provider) {
			req.APIKey = stored.APIKey
		}
		if strings.TrimSpace(req.BaseURL) == "" && strings.EqualFold(req.Provider, stored.Provider) {
			req.BaseURL = stored.BaseURL
		}
	}
	items, err := llm.ListModels(r.Context(), req)
	if err != nil {
		writeError(w, r, http.StatusBadGateway, "llm_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleWAHAQR(w http.ResponseWriter, r *http.Request) {
	qr, status, err := s.d.WAHA.GetQR(r.Context(), s.d.SessionName)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"qr_base64": qr, "status": status})
}

func (s *Server) handleCalendarAuthURL(w http.ResponseWriter, r *http.Request) {
	var stateBytes [16]byte
	_, _ = rand.Read(stateBytes[:])
	state := hex.EncodeToString(stateBytes[:])
	enc, err := s.d.Box.Encrypt(state)
	if err == nil {
		_ = s.d.Settings.SetEncrypted(r.Context(), domain.SettingGoogleOAuthCSRF, enc)
	}
	url, err := s.d.Calendar.AuthURL(state)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func (s *Server) handleCalendarCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "missing code or state")
		return
	}
	enc, err := s.d.Settings.GetEncrypted(r.Context(), domain.SettingGoogleOAuthCSRF)
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "invalid_state", "oauth state not found")
		return
	}
	expected, err := s.d.Box.Decrypt(enc)
	if err != nil || expected != state {
		writeError(w, r, http.StatusBadRequest, "invalid_state", "oauth state mismatch")
		return
	}
	_ = s.d.Settings.Delete(r.Context(), domain.SettingGoogleOAuthCSRF)
	if err := s.d.Calendar.ExchangeCode(r.Context(), code); err != nil {
		writeDomainError(w, r, err)
		return
	}
	http.Redirect(w, r, "/?calendar=linked", http.StatusFound)
}

func (s *Server) handleRegisterFCMToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Token == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "token and platform are required")
		return
	}
	if req.Platform != domain.PlatformAndroid && req.Platform != domain.PlatformWeb {
		writeError(w, r, http.StatusBadRequest, "validation_error", "platform must be android or web")
		return
	}
	if err := s.d.FCMTokens.Upsert(r.Context(), &domain.FCMToken{Token: req.Token, Platform: req.Platform}); err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	filter := ports.AuditFilter{
		IncludeNoise: r.URL.Query().Get("include_noise") == "true",
		ChatID:       r.URL.Query().Get("chat_id"),
		Status:       r.URL.Query().Get("status"),
	}
	items, err := s.d.Audits.List(r.Context(), filter)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleListCorrections(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Corrections.List(r.Context(), 100)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleDeleteCorrection(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Corrections.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
