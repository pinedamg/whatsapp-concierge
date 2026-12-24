package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
	"whatsapp-concierge/backend/internal/platform/trace"
)

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleConsolidatedHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.d.Health.Report(r.Context()))
}

func (s *Server) handleWAHAWebhook(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, domain.MaxWebhookBodyBytes))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "bad_request", "failed to read body")
		return
	}
	if !VerifyWAHAHMAC(s.d.WAHAWebhookHMACKey, raw, r.Header.Get("X-Webhook-Hmac")) {
		writeError(w, r, http.StatusUnauthorized, "invalid_hmac", "invalid webhook hmac signature")
		return
	}

	var env struct {
		Event   string `json:"event"`
		Payload struct {
			ID         string `json:"id"`
			From       string `json:"from"`
			Participant string `json:"participant"`
			Body       string `json:"body"`
			FromMe     bool   `json:"fromMe"`
			HasMedia   bool   `json:"hasMedia"`
			Timestamp  int64  `json:"timestamp"`
			Media      *struct {
				URL      string `json:"url"`
				Mimetype string `json:"mimetype"`
			} `json:"media"`
			Data *struct {
				NotifyName string `json:"notifyName"`
			} `json:"_data"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(raw, &env); err == nil && env.Payload.ID != "" && env.Payload.From != "" {
		ts := time.Now().UTC()
		if env.Payload.Timestamp > 0 {
			ts = time.Unix(env.Payload.Timestamp, 0).UTC()
		}
		sender := env.Payload.Participant
		if sender == "" {
			sender = env.Payload.From
		}
		senderName := ""
		if env.Payload.Data != nil {
			senderName = env.Payload.Data.NotifyName
		}
		mediaURL := ""
		hasImage := false
		if env.Payload.HasMedia && env.Payload.Media != nil {
			if env.Payload.Media.Mimetype == "" || env.Payload.Media.Mimetype == "image/jpeg" || env.Payload.Media.Mimetype == "image/png" || env.Payload.Media.Mimetype == "image/webp" {
				hasImage = true
				mediaURL = env.Payload.Media.URL
			}
		}
		_, _ = s.d.BatchWorker.Ingest(r.Context(), services.IncomingMessage{
			WAHAMessageID: env.Payload.ID,
			WAHAChatID:    env.Payload.From,
			SenderID:      sender,
			SenderName:    senderName,
			Body:          env.Payload.Body,
			HasImage:      hasImage,
			MediaURL:      mediaURL,
			IsFromMe:      env.Payload.FromMe,
			Timestamp:     ts,
			TraceID:       trace.FromContext(r.Context()),
		})
	}

	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (s *Server) handleDashPending(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Approvals.ListPending(r.Context())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) handleCategoryThreads(w http.ResponseWriter, r *http.Request) {
	catID := r.PathValue("id")
	unreadOnly := r.URL.Query().Get("unread_only") == "true"
	items, err := s.d.Threads.ListByCategory(r.Context(), catID, unreadOnly)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleThreadMessages(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("id")
	msgs, meta, err := s.d.Threads.ListMessages(r.Context(), threadID)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	type msgDTO struct {
		domain.Message
		IsKeyMessage bool `json:"is_key_message"`
	}
	out := make([]msgDTO, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, msgDTO{
			Message:      m,
			IsKeyMessage: meta[m.ID].IsKeyMessage,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "rule_name": ""})
}

func (s *Server) handleThreadReply(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("id")
	var req struct {
		Text             string `json:"text"`
		ReplyToMessageID string `json:"reply_to_message_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Text == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "text is required")
		return
	}
	thread, err := s.d.Threads.GetByID(r.Context(), threadID)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	chat, err := s.d.Chats.GetByID(r.Context(), thread.ChatID)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	if err := s.d.WAHA.SendText(r.Context(), s.d.SessionName, chat.WAHAChatID, req.Text, req.ReplyToMessageID); err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}

func (s *Server) handleThreadRead(w http.ResponseWriter, r *http.Request) {
	if err := s.d.Threads.MarkRead(r.Context(), r.PathValue("id")); err != nil {
		writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleThreadSchedule(w http.ResponseWriter, r *http.Request) {
	threadID := r.PathValue("id")
	var req struct {
		Date     string `json:"date"`
		Time     string `json:"time"`
		Location string `json:"location"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Date == "" {
		writeError(w, r, http.StatusBadRequest, "validation_error", "date is required")
		return
	}
	thread, err := s.d.Threads.GetByID(r.Context(), threadID)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	evID, err := s.d.Calendar.CreateEvent(r.Context(), ports.CalendarEventInput{
		Title:       thread.Title,
		Description: thread.Summary,
		Date:        req.Date,
		Time:        req.Time,
		Location:    req.Location,
	})
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	thread.CalendarEventID = &evID
	_ = s.d.Threads.Update(r.Context(), thread)
	writeJSON(w, http.StatusOK, map[string]string{"calendar_event_id": evID})
}

func (s *Server) handleApprove(w http.ResponseWriter, r *http.Request) {
	a, deadline, err := s.d.ApprovalSvc.Approve(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"id":            a.ID,
		"status":        a.Status,
		"undo_deadline": deadline.UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleUndo(w http.ResponseWriter, r *http.Request) {
	a, err := s.d.ApprovalSvc.Undo(r.Context(), r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": a.ID, "status": a.Status})
}

func (s *Server) handlePatchApproval(w http.ResponseWriter, r *http.Request) {
	var payload domain.ProposedPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, r, http.StatusBadRequest, "validation_error", "invalid json payload")
		return
	}
	a, err := s.d.ApprovalSvc.EditAndExecute(r.Context(), r.PathValue("id"), payload)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": a.ID, "status": a.Status})
}

func (s *Server) handleRejectApproval(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	a, err := s.d.ApprovalSvc.Reject(r.Context(), r.PathValue("id"), req.Reason)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": a.ID, "status": a.Status})
}
