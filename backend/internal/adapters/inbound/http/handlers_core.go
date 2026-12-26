package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
	"whatsapp-concierge/backend/internal/platform/trace"
)

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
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
			ID          string `json:"id"`
			From        string `json:"from"`
			Participant string `json:"participant"`
			Body        string `json:"body"`
			FromMe      bool   `json:"fromMe"`
			HasMedia    bool   `json:"hasMedia"`
			Timestamp   int64  `json:"timestamp"`
			Status      string `json:"status"`
			Media       *struct {
				URL      string `json:"url"`
				Mimetype string `json:"mimetype"`
			} `json:"media"`
			Data *struct {
				NotifyName string `json:"notifyName"`
			} `json:"_data"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(raw, &env); err == nil {
		if env.Event == "session.status" {
			if env.Payload.Status == "STOPPED" || env.Payload.Status == "FAILED" {
				s.wahaStateMu.Lock()
				s.wahaDisconnected = true
				s.wahaStateMu.Unlock()
				if s.d.Events != nil {
					data, _ := json.Marshal(map[string]string{
						"component": "waha",
						"status":    domain.HealthDisconnected,
					})
					s.d.Events.Publish(domain.SSEEvent{
						ID:   trace.NewID(),
						Type: domain.SSEEventHealthChanged,
						Data: string(data),
					})
				}
				if s.d.Push != nil && s.d.Push.IsEnabled() {
					_ = s.d.Push.SendToAll(r.Context(), ports.PushMessage{
						Title: "WhatsApp desconectado",
						Body:  "Reconectá la sesión desde Ajustes → Conexiones.",
						Data:  map[string]string{"type": "waha_disconnected"},
					})
				}
			} else if env.Payload.Status == "WORKING" {
				s.wahaStateMu.Lock()
				s.wahaDisconnected = false
				s.wahaReconnectedAt = time.Now().UTC()
				s.wahaStateMu.Unlock()
				if s.d.Events != nil {
					data, _ := json.Marshal(map[string]string{
						"component": "waha",
						"status":    domain.HealthConnected,
					})
					s.d.Events.Publish(domain.SSEEvent{
						ID:   trace.NewID(),
						Type: domain.SSEEventHealthChanged,
						Data: string(data),
					})
				}
			}
			writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
			return
		}

		isMessageEvent := env.Event == "" || env.Event == "message" || env.Event == "message.any"
		if isMessageEvent && s.d.BatchWorker != nil && env.Payload.ID != "" && env.Payload.From != "" {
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
			s.wahaStateMu.Lock()
			s.lastWebhookAt = time.Now().UTC()
			isBacklog := s.wahaDisconnected || (!s.wahaReconnectedAt.IsZero() && ts.Before(s.wahaReconnectedAt.Add(15*time.Second)))
			s.wahaStateMu.Unlock()
			_, _ = s.d.BatchWorker.Ingest(r.Context(), services.IncomingMessage{
				WAHAMessageID:      env.Payload.ID,
				WAHAChatID:         env.Payload.From,
				SenderID:           sender,
				SenderName:         senderName,
				Body:               env.Payload.Body,
				HasImage:           hasImage,
				MediaURL:           mediaURL,
				IsFromMe:           env.Payload.FromMe,
				IsReconnectBacklog: isBacklog,
				Timestamp:          ts,
				TraceID:            trace.FromContext(r.Context()),
			})
		}
	}

	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (s *Server) handleDashPending(w http.ResponseWriter, r *http.Request) {
	items, err := s.d.Approvals.ListPending(r.Context())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	type approvalCardDTO struct {
		domain.ApprovalRequest
		RuleName     string `json:"rule_name"`
		ChatName     string `json:"chat_name"`
		CategoryName string `json:"category_name"`
		Title        string `json:"title"`
		Summary      string `json:"summary"`
	}
	out := make([]approvalCardDTO, 0, len(items))
	for _, a := range items {
		dto := approvalCardDTO{ApprovalRequest: a}
		if s.d.Threads != nil {
			if t, err := s.d.Threads.GetByID(r.Context(), a.ThreadID); err == nil {
				dto.Title = t.Title
				dto.Summary = t.Summary
				if s.d.Chats != nil {
					if c, err := s.d.Chats.GetByID(r.Context(), t.ChatID); err == nil {
						dto.ChatName = c.Name
					}
				}
				if s.d.Categories != nil {
					if cat, err := s.d.Categories.GetByID(r.Context(), t.CategoryID); err == nil {
						dto.CategoryName = cat.Name
					}
				}
			}
		}
		if a.RuleID != nil && *a.RuleID != "" && s.d.Rules != nil {
			if rule, err := s.d.Rules.GetByID(r.Context(), *a.RuleID); err == nil {
				dto.RuleName = rule.Name
			}
		}
		out = append(out, dto)
	}
	type promotionSuggestionDTO struct {
		RuleID               string `json:"rule_id"`
		RuleName             string `json:"rule_name"`
		ConsecutiveApprovals int    `json:"consecutive_approvals"`
	}
	promotions := make([]promotionSuggestionDTO, 0)
	if s.d.Rules != nil && s.d.Approvals != nil {
		if allRules, err := s.d.Rules.List(r.Context()); err == nil {
			for _, rule := range allRules {
				if rule.Action != domain.AutonomyApproval || !rule.Enabled {
					continue
				}
				if cnt, err := s.d.Approvals.CountConsecutiveUneditedByRule(r.Context(), rule.ID); err == nil && cnt >= 5 {
					promotions = append(promotions, promotionSuggestionDTO{
						RuleID:               rule.ID,
						RuleName:             rule.Name,
						ConsecutiveApprovals: cnt,
					})
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":                 out,
		"count":                 len(out),
		"promotion_suggestions": promotions,
	})
}

func (s *Server) handleCategoryThreads(w http.ResponseWriter, r *http.Request) {
	catID := r.PathValue("id")
	unreadOnly := r.URL.Query().Get("unread_only") == "true"
	items, err := s.d.Threads.ListByCategory(r.Context(), catID, unreadOnly)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	type threadCardDTO struct {
		domain.Thread
		ChatName string `json:"chat_name"`
	}
	out := make([]threadCardDTO, 0, len(items))
	chatNames := make(map[string]string)
	for _, t := range items {
		name := chatNames[t.ChatID]
		if name == "" && s.d.Chats != nil {
			if c, err := s.d.Chats.GetByID(r.Context(), t.ChatID); err == nil {
				name = c.Name
				chatNames[t.ChatID] = name
			}
		}
		out = append(out, threadCardDTO{Thread: t, ChatName: name})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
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
	ruleName := ""
	if s.d.Approvals != nil && s.d.Rules != nil {
		if pending, err := s.d.Approvals.ListPending(r.Context()); err == nil {
			for _, a := range pending {
				if a.ThreadID == threadID && a.RuleID != nil && *a.RuleID != "" {
					if rule, err := s.d.Rules.GetByID(r.Context(), *a.RuleID); err == nil {
						ruleName = rule.Name
					}
					break
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "rule_name": ruleName})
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
	replyToID := strings.TrimSpace(req.ReplyToMessageID)
	if replyToID != "" && !strings.Contains(replyToID, "@") && !strings.HasPrefix(replyToID, "true_") && !strings.HasPrefix(replyToID, "false_") && s.d.Messages != nil {
		if m, err := s.d.Messages.GetByID(r.Context(), replyToID); err == nil && m.WAHAMessageID != "" {
			replyToID = m.WAHAMessageID
		}
	}
	if err := s.d.WAHA.SendText(r.Context(), s.d.SessionName, chat.WAHAChatID, req.Text, replyToID); err != nil {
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
