package ports

import (
	"context"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
)

// WhatsAppGateway abstracts WAHA interactions.
// Every session-scoped method accepts sessionName (default "default").
type WhatsAppGateway interface {
	CheckConnection(ctx context.Context, sessionName string) (bool, error)
	GetQR(ctx context.Context, sessionName string) (qrBase64 string, status string, err error)
	ListChats(ctx context.Context, sessionName string) ([]domain.WAHAChatSummary, error)
	ListMessages(ctx context.Context, sessionName, chatID string, limit int) ([]domain.WAHAHistoryMessage, error)
	SendSeen(ctx context.Context, sessionName, chatID string) error
	SendText(ctx context.Context, sessionName, chatID, text, replyToMessageID string) error
	DownloadMedia(ctx context.Context, mediaURL string) (data []byte, mimeType string, err error)
}

// OCRGateway extracts text from raw image bytes.
type OCRGateway interface {
	ExtractText(ctx context.Context, imageBytes []byte, mimeType string) (string, error)
}

// ClassifierGateway provides local ML intent scoring and thread similarity.
type ClassifierGateway interface {
	ScoreIntent(ctx context.Context, text string, ruleKeywords []string) (float64, error)
	SameThread(ctx context.Context, textA, textB string) (float64, error)
}

// LLMAnalyzeRequest contains structured inputs for Level 3 analysis.
type LLMAnalyzeRequest struct {
	CategoryName      string
	ChatName          string
	RuleName          string
	ExtraInstructions string
	MessagesText      string
	RecentContext     []string
	FewShotExamples   []domain.CorrectionMemory
}

// LLMGateway abstracts structured LLM inference providers.
type LLMGateway interface {
	Provider() string
	Model() string
	Analyze(ctx context.Context, req LLMAnalyzeRequest) (*domain.LLMAnalysis, string, error)
	Discover(ctx context.Context, groupName, categoryAutonomy, sampleMessages string) (*domain.DiscoveryProposal, string, error)
	Ping(ctx context.Context) (time.Duration, error)
}

// CalendarEventInput holds event creation parameters.
type CalendarEventInput struct {
	Title       string
	Description string
	Date        string // YYYY-MM-DD
	Time        string // HH:MM
	Location    string
	CalendarID  string // optional; defaults to "primary"
}

// CalendarGateway abstracts Google Calendar integration.
type CalendarGateway interface {
	IsConfigured() bool
	AuthURL(state string) (string, error)
	ExchangeCode(ctx context.Context, code string) error
	Status(ctx context.Context) string
	CreateEvent(ctx context.Context, in CalendarEventInput) (string, error)
}

// PushMessage represents an FCM notification payload.
type PushMessage struct {
	Title string
	Body  string
	Data  map[string]string
}

// PushGateway abstracts Firebase Cloud Messaging delivery.
type PushGateway interface {
	IsEnabled() bool
	SendToAll(ctx context.Context, msg PushMessage) error
}

// EventPublisher broadcasts SSE updates to connected clients.
type EventPublisher interface {
	Publish(event domain.SSEEvent)
}

// JobQueue abstracts delayed and persistent background jobs (goqite).
type JobQueue interface {
	EnqueueBatch(ctx context.Context, batchID string, delay time.Duration) (string, error)
	EnqueueApprovalExecution(ctx context.Context, approvalID string, delay time.Duration) (string, error)
	EnqueueDiscovery(ctx context.Context, chatID string) (string, error)
	DeleteApprovalJob(ctx context.Context, jobID string) error
	Extend(ctx context.Context, jobID string, duration time.Duration) error
}

// SecretBox encrypts and decrypts secrets at rest.
type SecretBox interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(encoded string) (string, error)
}

// TranscriberGateway is reserved for future whisper.cpp integration (post-v1).
type TranscriberGateway interface {
	Transcribe(ctx context.Context, audioBytes []byte, mimeType string) (string, error)
}

// ChatMetadataResolver resolves human sender names, chat avatars, and cheap inline thumbnails.
type ChatMetadataResolver interface {
	ResolveGroupSenders(ctx context.Context, sessionName, chatID string) (senderNames map[string]string, chatAvatarURL string)
	GetMessageThumbnails(ctx context.Context, sessionName, chatID string, limit int) map[string]string
}
