package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"whatsapp-concierge/backend/internal/adapters/inbound/http/webui"
	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

// ServerDeps holds dependencies wired into the HTTP server.
type ServerDeps struct {
	Logger             *slog.Logger
	AppAPIToken        string
	WAHAWebhookHMACKey string
	SessionName        string

	Categories  ports.CategoryRepository
	Chats       ports.ChatRepository
	Rules       ports.RuleRepository
	Threads     ports.ThreadRepository
	Messages    ports.MessageRepository
	Approvals   ports.ApprovalRepository
	Audits      ports.AuditRepository
	Corrections ports.CorrectionRepository
	Settings    ports.SettingsRepository
	FCMTokens   ports.FCMTokenRepository
	Queue       ports.JobQueue
	Box         ports.SecretBox

	WAHA     ports.WhatsAppGateway
	Calendar ports.CalendarGateway
	Push     ports.PushGateway
	Events   ports.EventPublisher
	SSE      http.Handler

	Health       *services.HealthService
	BatchWorker  *services.BatchWorker
	ApprovalSvc  *services.ApprovalService
	DiscoverySvc *services.DiscoveryService
	DryRunSvc    *services.DryRunService
	SandboxSvc   *services.SandboxService

	GetLLM         func() ports.LLMGateway
	GetLLMSettings func(ctx context.Context) domain.LLMSettings
	SaveLLMSettings func(ctx context.Context, cfg domain.LLMSettings) error
}

// Server exposes the REST API v1, WAHA webhook, SSE stream, and embedded Flutter Web UI.
type Server struct {
	d                 ServerDeps
	router            http.Handler
	wahaStateMu       sync.Mutex
	wahaDisconnected  bool
	wahaReconnectedAt time.Time
	lastWebhookAt     time.Time
}

func NewServer(d ServerDeps) *Server {
	if d.SessionName == "" {
		d.SessionName = domain.DefaultWAHASession
	}
	s := &Server{d: d}
	s.router = s.buildRouter()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) buildRouter() http.Handler {
	root := http.NewServeMux()
	api := http.NewServeMux()

	// Public endpoints
	root.HandleFunc("GET /healthz", s.handleHealthz)
	root.HandleFunc("POST /webhooks/waha", s.handleWAHAWebhook)
	root.HandleFunc("GET /api/v1/connections/calendar/callback", s.handleCalendarCallback)

	// Authenticated /api/v1/* endpoints
	api.HandleFunc("GET /api/v1/health", s.handleConsolidatedHealth)
	if s.d.SSE != nil {
		api.Handle("GET /api/v1/events", s.d.SSE)
	}

	api.HandleFunc("GET /api/v1/dash/pending", s.handleDashPending)
	api.HandleFunc("GET /api/v1/dash/categories/{id}/threads", s.handleCategoryThreads)

	api.HandleFunc("GET /api/v1/threads/{id}/messages", s.handleThreadMessages)
	api.HandleFunc("POST /api/v1/threads/{id}/reply", s.handleThreadReply)
	api.HandleFunc("POST /api/v1/threads/{id}/read", s.handleThreadRead)
	api.HandleFunc("POST /api/v1/threads/{id}/schedule", s.handleThreadSchedule)

	api.HandleFunc("POST /api/v1/approvals/{id}/approve", s.handleApprove)
	api.HandleFunc("POST /api/v1/approvals/{id}/undo", s.handleUndo)
	api.HandleFunc("PATCH /api/v1/approvals/{id}", s.handlePatchApproval)
	api.HandleFunc("POST /api/v1/approvals/{id}/reject", s.handleRejectApproval)

	api.HandleFunc("GET /api/v1/categories", s.handleListCategories)
	api.HandleFunc("POST /api/v1/categories", s.handleCreateCategory)
	api.HandleFunc("PATCH /api/v1/categories/{id}", s.handleUpdateCategory)
	api.HandleFunc("DELETE /api/v1/categories/{id}", s.handleDeleteCategory)

	api.HandleFunc("GET /api/v1/chats", s.handleListChats)
	api.HandleFunc("POST /api/v1/chats", s.handleCreateChat)
	api.HandleFunc("POST /api/v1/chats/batch", s.handleCreateChatsBatch)
	api.HandleFunc("PATCH /api/v1/chats/{id}", s.handleUpdateChat)
	api.HandleFunc("DELETE /api/v1/chats/{id}", s.handleDeleteChat)
	api.HandleFunc("POST /api/v1/chats/refresh", s.handleRefreshChats)
	api.HandleFunc("POST /api/v1/chats/{id}/discovery/apply", s.handleDiscoveryApply)
	api.HandleFunc("POST /api/v1/chats/{id}/discovery/retry", s.handleDiscoveryRetry)
	api.HandleFunc("POST /api/v1/chats/{id}/discovery/preview", s.handleDiscoveryPreview)
	api.HandleFunc("GET /api/v1/chats/{id}/messages", s.handleChatMessages)
	api.HandleFunc("POST /api/v1/chats/{id}/sandbox/simulate", s.handleChatSandboxSimulate)

	api.HandleFunc("GET /api/v1/rules", s.handleListRules)
	api.HandleFunc("POST /api/v1/rules", s.handleCreateRule)
	api.HandleFunc("PATCH /api/v1/rules/{id}", s.handleUpdateRule)
	api.HandleFunc("DELETE /api/v1/rules/{id}", s.handleDeleteRule)
	api.HandleFunc("POST /api/v1/rules/{id}/dry-run", s.handleRuleDryRun)

	api.HandleFunc("GET /api/v1/settings/llm", s.handleGetLLMSettings)
	api.HandleFunc("PUT /api/v1/settings/llm", s.handlePutLLMSettings)
	api.HandleFunc("POST /api/v1/settings/llm/test", s.handleTestLLM)
	api.HandleFunc("POST /api/v1/settings/llm/models", s.handleListLLMModels)

	api.HandleFunc("GET /api/v1/connections/waha/qr", s.handleWAHAQR)
	api.HandleFunc("GET /api/v1/connections/calendar/auth-url", s.handleCalendarAuthURL)
	api.HandleFunc("POST /api/v1/devices/fcm-token", s.handleRegisterFCMToken)

	api.HandleFunc("GET /api/v1/audit", s.handleListAudit)
	api.HandleFunc("GET /api/v1/corrections", s.handleListCorrections)
	api.HandleFunc("DELETE /api/v1/corrections/{id}", s.handleDeleteCorrection)

	root.Handle("/api/v1/", RequireBearerAuth(s.d.AppAPIToken, api))
	root.Handle("/", webui.Handler())

	return WithTraceAndLog(s.d.Logger, root)
}
