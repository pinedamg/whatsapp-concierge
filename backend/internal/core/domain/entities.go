package domain

import "time"

// Category groups chats and defines default autonomy.
type Category struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	AutonomyMode      string    `json:"autonomy_mode"`
	ExtraInstructions string    `json:"extra_instructions"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Chat represents a monitored WhatsApp chat or group.
type Chat struct {
	ID                    string    `json:"id"`
	WAHAChatID            string    `json:"waha_chat_id"`
	CategoryID            string    `json:"category_id"`
	Name                  string    `json:"name"`
	AutonomyOverride      *string   `json:"autonomy_override"`
	HistoryDays           int       `json:"history_days"`
	DiscoveryStatus       string    `json:"discovery_status"`
	DiscoveryProposalJSON *string   `json:"discovery_proposal_json"`
	CustomNoise           []string  `json:"custom_noise"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// Rule defines deterministic triggers and fall-safe constraints.
type Rule struct {
	ID                  string    `json:"id"`
	CategoryID          string    `json:"category_id"`
	Name                string    `json:"name"`
	Enabled             bool      `json:"enabled"`
	Keywords            []string  `json:"keywords"`
	RegexPatterns       []string  `json:"regex_patterns"`
	DetectDatetime      bool      `json:"detect_datetime"`
	Action              string    `json:"action"`
	RequiredFields      []string  `json:"required_fields"`
	ConfidenceThreshold float64   `json:"confidence_threshold"`
	ExtraInstructions   string    `json:"extra_instructions"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// MessageBatch groups a burst of messages from a chat.
type MessageBatch struct {
	ID                 string     `json:"id"`
	ChatID             string     `json:"chat_id"`
	Status             string     `json:"status"`
	IsHistory          bool       `json:"is_history"`
	IsReconnectBacklog bool       `json:"is_reconnect_backlog"`
	CharCount          int        `json:"char_count"`
	CreatedAt          time.Time  `json:"created_at"`
	ClosedAt           *time.Time `json:"closed_at"`
}

// Message is a single WhatsApp message stored locally.
type Message struct {
	ID            string    `json:"id"`
	WAHAMessageID string    `json:"waha_message_id"`
	ChatID        string    `json:"chat_id"`
	BatchID       *string   `json:"batch_id"`
	SenderID      string    `json:"sender_id"`
	SenderName    string    `json:"sender_name"`
	Body          string    `json:"body"`
	HasImage      bool      `json:"has_image"`
	OCRText       string    `json:"ocr_text"`
	IsFromMe      bool      `json:"is_from_me"`
	IsHistory     bool      `json:"is_history"`
	Weight        float64   `json:"weight"`
	Timestamp     time.Time `json:"timestamp"`
	CreatedAt     time.Time `json:"created_at"`
}

// Thread groups related messages and their synthesized result.
type Thread struct {
	ID              string    `json:"id"`
	ChatID          string    `json:"chat_id"`
	CategoryID      string    `json:"category_id"`
	Title           string    `json:"title"`
	Summary         string    `json:"summary"`
	Status          string    `json:"status"`
	ExecutionBadge  *string   `json:"execution_badge"`
	IsRead          bool      `json:"is_read"`
	EventDate       *string   `json:"event_date"`
	EventTime       *string   `json:"event_time"`
	EventLocation   *string   `json:"event_location"`
	CalendarEventID *string   `json:"calendar_event_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ThreadMessage links a Message to a Thread with scoring metadata.
type ThreadMessage struct {
	ThreadID     string  `json:"thread_id"`
	MessageID    string  `json:"message_id"`
	Weight       float64 `json:"weight"`
	IsKeyMessage bool    `json:"is_key_message"`
}

// ProposedPayload holds the editable action payload of an ApprovalRequest.
type ProposedPayload struct {
	Date            string `json:"date"`
	Time            string `json:"time"`
	Location        string `json:"location"`
	ReplyText       string `json:"reply_text"`
	CalendarEnabled bool   `json:"calendar_enabled"`
}

// ApprovalRequest represents a pending or resolved human approval card.
type ApprovalRequest struct {
	ID              string          `json:"id"`
	ThreadID        string          `json:"thread_id"`
	RuleID          *string         `json:"rule_id"`
	Status          string          `json:"status"`
	FallSafeReason  *string         `json:"fall_safe_reason"`
	ProposedAction  string          `json:"proposed_action"`
	ProposedPayload ProposedPayload `json:"proposed_payload"`
	Confidence      float64         `json:"confidence"`
	UndoJobID       *string         `json:"undo_job_id"`
	RejectionReason *string         `json:"rejection_reason"`
	CreatedAt       time.Time       `json:"created_at"`
	ResolvedAt      *time.Time      `json:"resolved_at"`
}

// AuditLog records pipeline decisions and traces.
type AuditLog struct {
	ID            string    `json:"id"`
	TraceID       string    `json:"trace_id"`
	ChatID        *string   `json:"chat_id"`
	BatchID       *string   `json:"batch_id"`
	RuleID        *string   `json:"rule_id"`
	PipelineLevel int       `json:"pipeline_level"`
	Status        string    `json:"status"`
	PayloadJSON   string    `json:"payload_json"`
	OCRText       *string   `json:"ocr_text"`
	WeightsJSON   *string   `json:"weights_json"`
	Confidence    *float64  `json:"confidence"`
	LLMOutputJSON *string   `json:"llm_output_json"`
	ActionTaken   *string   `json:"action_taken"`
	ErrorMessage  *string   `json:"error_message"`
	CreatedAt     time.Time `json:"created_at"`
}

// CorrectionMemory stores few-shot edits and rejections.
type CorrectionMemory struct {
	ID              string    `json:"id"`
	CategoryID      *string   `json:"category_id"`
	RuleID          *string   `json:"rule_id"`
	Kind            string    `json:"kind"`
	BeforeJSON      string    `json:"before_json"`
	AfterJSON       *string   `json:"after_json"`
	RejectionReason *string   `json:"rejection_reason"`
	CreatedAt       time.Time `json:"created_at"`
}

// FCMToken represents a registered push device token.
type FCMToken struct {
	Token      string    `json:"token"`
	Platform   string    `json:"platform"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
}

// LLMSettings represents stored LLM provider configuration (without exposing plaintext APIKey in DTOs).
type LLMSettings struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	APIKey   string `json:"api_key"`
	BaseURL  string `json:"base_url"`
}

// LLMAnalysis is the strict structured JSON output from Level 3 LLM.
// No omitempty tags allowed (required by OpenAI/Anthropic strict JSON schemas).
type LLMAnalysis struct {
	Title          string  `json:"title" jsonschema:"required,description=Short title for the thread or event"`
	Summary        string  `json:"summary" jsonschema:"required,description=Brief summary in Spanish"`
	IsEvent        bool    `json:"is_event" jsonschema:"required,description=Whether messages describe an actionable event"`
	Date           string  `json:"date" jsonschema:"required,description=ISO date YYYY-MM-DD or empty string"`
	Time           string  `json:"time" jsonschema:"required,description=24h time HH:MM or empty string"`
	Location       string  `json:"location" jsonschema:"required,description=Event location or empty string"`
	SuggestedReply string  `json:"suggested_reply" jsonschema:"required,description=Suggested WhatsApp reply in Spanish or empty string"`
	Confidence     float64 `json:"confidence" jsonschema:"required,description=Confidence score from 0.0 to 1.0"`
	Reasoning      string  `json:"reasoning" jsonschema:"required,description=Brief reasoning explaining confidence or missing data"`
}

// DiscoveryTopic is a suggested rule topic generated during chat discovery.
// No omitempty tags allowed.
type DiscoveryTopic struct {
	Name              string   `json:"name" jsonschema:"required,description=Topic name"`
	SuggestedAction   string   `json:"suggested_action" jsonschema:"required,description=One of autonomous, approval, summary_only"`
	Keywords          []string `json:"keywords" jsonschema:"required,description=Relevant trigger keywords"`
	ExtraInstructions string   `json:"extra_instructions" jsonschema:"required,description=Instructions for the LLM"`
}

// DiscoveryProposal is the strict structured JSON output for initial group discovery.
// No omitempty tags allowed.
type DiscoveryProposal struct {
	GroupSummary  string           `json:"group_summary" jsonschema:"required,description=Summary of the group purpose"`
	Topics        []DiscoveryTopic `json:"topics" jsonschema:"required,description=Suggested rules and topics"`
	NoiseExamples []string         `json:"noise_examples" jsonschema:"required,description=Examples of repetitive noise phrases"`
}

// WAHAChatSummary is a chat discovered from WAHA.
type WAHAChatSummary struct {
	WAHAChatID         string     `json:"waha_chat_id"`
	Name               string     `json:"name"`
	IsGroup            bool       `json:"is_group"`
	AvatarURL          string     `json:"avatar_url"`
	LastMessageAt      *time.Time `json:"last_message_at,omitempty"`
	LastMessagePreview string     `json:"last_message_preview,omitempty"`
}

// WAHAHistoryMessage is a historical message fetched from WAHA for discovery/dry-run.
type WAHAHistoryMessage struct {
	WAHAMessageID string
	SenderID      string
	SenderName    string
	Body          string
	HasImage      bool
	IsFromMe      bool
	Timestamp     time.Time
}

// ScoreBreakdown holds Level 2 deterministic scoring weights.
type ScoreBreakdown struct {
	KeywordScore  float64 `json:"keyword_score"`
	RegexScore    float64 `json:"regex_score"`
	DateTimeScore float64 `json:"date_time_score"`
	OCRScore      float64 `json:"ocr_score"`
	MLIntentScore float64 `json:"ml_intent_score"`
	Total         float64 `json:"total"`
	MatchedRuleID string  `json:"matched_rule_id"`
}

// DryRunFunnel summarizes the dry-run evaluation funnel.
type DryRunFunnel struct {
	Total   int `json:"total"`
	Noise   int `json:"noise"`
	Passed  int `json:"passed"`
	Matched int `json:"matched"`
}

// DryRunMatch describes a single message matched during rule dry-run.
type DryRunMatch struct {
	MessageID string  `json:"message_id"`
	Body      string  `json:"body"`
	Weight    float64 `json:"weight"`
}

// DryRunResult is the output of POST /api/v1/rules/{id}/dry-run.
type DryRunResult struct {
	Funnel  DryRunFunnel  `json:"funnel"`
	Matches []DryRunMatch `json:"matches"`
}

// ComponentHealth describes a subsystem's health status.
type ComponentHealth struct {
	Status        string     `json:"status"`
	Session       string     `json:"session,omitempty"`
	Provider      string     `json:"provider,omitempty"`
	Model         string     `json:"model,omitempty"`
	Warning       string     `json:"warning,omitempty"`
	LastWebhookAt *time.Time `json:"last_webhook_at,omitempty"`
}

// HealthReport is returned by GET /api/v1/health.
type HealthReport struct {
	WAHA     ComponentHealth `json:"waha"`
	LLM      ComponentHealth `json:"llm"`
	Calendar ComponentHealth `json:"calendar"`
	FCM      ComponentHealth `json:"fcm"`
}

// SSEEvent represents an outbound Server-Sent Event.
type SSEEvent struct {
	ID   string
	Type string
	Data string
}
