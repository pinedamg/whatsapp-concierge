package services

import (
	"context"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// HealthService aggregates component health while reporting warnings for optional services.
type HealthService struct {
	waha        ports.WhatsAppGateway
	llm         func() ports.LLMGateway
	calendar    ports.CalendarGateway
	push        ports.PushGateway
	sessionName string
}

func NewHealthService(
	waha ports.WhatsAppGateway,
	llm func() ports.LLMGateway,
	calendar ports.CalendarGateway,
	push ports.PushGateway,
	sessionName string,
) *HealthService {
	if sessionName == "" {
		sessionName = domain.DefaultWAHASession
	}
	return &HealthService{
		waha:        waha,
		llm:         llm,
		calendar:    calendar,
		push:        push,
		sessionName: sessionName,
	}
}

func (h *HealthService) Report(ctx context.Context) domain.HealthReport {
	report := domain.HealthReport{
		WAHA:     domain.ComponentHealth{Status: domain.HealthDisconnected, Session: h.sessionName},
		LLM:      domain.ComponentHealth{Status: domain.HealthUnconfigured},
		Calendar: domain.ComponentHealth{Status: domain.HealthUnlinked},
		FCM:      domain.ComponentHealth{Status: domain.HealthDisabled},
	}

	if h.waha != nil {
		if ok, err := h.waha.CheckConnection(ctx, h.sessionName); err == nil && ok {
			report.WAHA.Status = domain.HealthConnected
		}
	}

	if h.llm != nil {
		if gw := h.llm(); gw != nil && gw.Provider() != "" {
			report.LLM.Status = domain.HealthOK
			report.LLM.Provider = gw.Provider()
			report.LLM.Model = gw.Model()
		}
	}

	if h.calendar == nil || !h.calendar.IsConfigured() {
		report.Calendar.Status = domain.HealthUnlinked
		report.Calendar.Warning = "google calendar credentials not configured"
	} else {
		report.Calendar.Status = h.calendar.Status(ctx)
	}

	if h.push == nil || !h.push.IsEnabled() {
		report.FCM.Status = domain.HealthDisabled
		report.FCM.Warning = "fcm credentials not configured"
	} else {
		report.FCM.Status = domain.HealthEnabled
	}

	return report
}
