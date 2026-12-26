package domain

import "time"

// Default tunable constants from 00-spec.md.
const (
	// History limits
	HistoryDefaultDays = 7
	HistoryWarningDays = 7
	HistoryMaxDays     = 30

	// Level 0 Heuristic
	MinMessageLength = 4

	// Batching
	BatchInactivityWindow = 20 * time.Second
	BatchMaxChars         = 4000
	BatchMaxMessages      = 30

	// Level 2 Scoring & Threading
	WeightKeyword             = 0.35
	WeightRegex               = 0.40
	WeightDateTime            = 0.25
	WeightOCR                 = 0.20
	WeightMLIntent            = 0.50
	ThreadSimilarityThreshold = 0.72
	MinScoreForLLM            = 0.45

	// Level 3 LLM & Memory
	DefaultConfidenceThreshold = 0.75
	RecentContextLimit         = 10
	FewShotExamplesLimit       = 5
	LLMTimeout                 = 90 * time.Second
	LLMMaxOutputTokens         = 8192

	// OCR
	OCRTimeout        = 25 * time.Second
	OCRMaxConcurrency = 2

	// Undo & SSE
	UndoWindowDelay = 5 * time.Second
	SSEHeartbeat    = 25 * time.Second

	// WAHA Anti-ban & human emulation
	DefaultWAHASession       = "default"
	WAHAReadMinDelay         = 800 * time.Millisecond
	WAHAReadMaxDelay         = 1800 * time.Millisecond
	WAHATypingMsPerChar      = 55
	WAHATypingMinDelay       = 1500 * time.Millisecond
	WAHATypingMaxDelay       = 7500 * time.Millisecond
	WAHAMinReplyDelay        = 1500 * time.Millisecond
	WAHAMaxReplyDelay        = 3500 * time.Millisecond
	WAHAMaxMsgsPerChatPerHour = 4
	WAHAMinSendInterval      = 15 * time.Second

	// HTTP & Crypto
	EncryptionKeyHexLen = 64
	EncryptionKeyBytes  = 32
	SecretMaskVisible   = 4
	MaxWebhookBodyBytes = 10 << 20 // 10 MiB

	// Queue defaults
	GoqiteBatchQueueName    = "batches"
	GoqiteApprovalQueueName = "approvals"
	GoqiteDiscoveryQueue    = "discovery"
	GoqiteJobExtendDuration = 60 * time.Second
)

// Autonomy modes.
const (
	AutonomyAutonomous  = "autonomous"
	AutonomyApproval    = "approval"
	AutonomySummaryOnly = "summary_only"
)

// Batch statuses.
const (
	BatchStatusOpen       = "open"
	BatchStatusQueued     = "queued"
	BatchStatusProcessing = "processing"
	BatchStatusDone       = "done"
	BatchStatusFailed     = "failed"
)

// Thread statuses.
const (
	ThreadStatusPending  = "pending"
	ThreadStatusSummary  = "summary"
	ThreadStatusExecuted = "executed"
	ThreadStatusRejected = "rejected"
)

// Execution badges.
const (
	ExecutionBadgeScheduled           = "scheduled"
	ExecutionBadgeReplied             = "replied"
	ExecutionBadgeScheduledAndReplied = "scheduled_and_replied"
)

// Discovery statuses.
const (
	DiscoveryStatusIdle      = "idle"
	DiscoveryStatusAnalyzing = "analyzing"
	DiscoveryStatusReady     = "ready"
	DiscoveryStatusFailed    = "failed"
)

// Approval statuses.
const (
	ApprovalStatusPending     = "pending"
	ApprovalStatusUndoPending = "undo_pending"
	ApprovalStatusRejected    = "rejected"
	ApprovalStatusExecuted    = "executed"
	ApprovalStatusFailed      = "failed"
)

// Proposed actions.
const (
	ProposedActionCalendar = "calendar"
	ProposedActionReply    = "reply"
	ProposedActionBoth     = "both"
	ProposedActionNone     = "none"
)

// Rejection reasons.
const (
	RejectionNotAnEvent = "not_an_event"
	RejectionDuplicate  = "duplicate"
	RejectionNoise      = "noise"
)

// Fall-safe reasons.
const (
	FallSafeLowConfidence       = "low_confidence"
	FallSafeMissingRequired     = "missing_required_field"
	FallSafeLLMRefusal          = "llm_refusal"
	FallSafeLLMTruncated        = "llm_truncated"
	FallSafeLLMError            = "llm_error"
	FallSafeLLMNotConfigured    = "llm_not_configured"
	FallSafeRuleDiscrepancy     = "rule_discrepancy"
	FallSafeHistoryImport       = "history_import"
	FallSafeReconnectBacklog    = "reconnect_backlog"
	FallSafeApprovalMode        = "approval_mode"
	FallSafeCalendarUnavailable = "calendar_unavailable"
)

// Audit statuses.
const (
	AuditStatusDiscarded = "discarded"
	AuditStatusExecuted  = "executed"
	AuditStatusPending   = "pending"
	AuditStatusRejected  = "rejected"
	AuditStatusError     = "error"
)

// Correction memory kinds.
const (
	CorrectionKindEdit      = "edit"
	CorrectionKindRejection = "rejection"
)

// Pipeline levels.
const (
	PipelineLevel0Heuristic = 0
	PipelineLevel1OCR       = 1
	PipelineLevel2Scoring   = 2
	PipelineLevel3LLM       = 3
)

// Health statuses.
const (
	HealthConnected    = "connected"
	HealthDisconnected = "disconnected"
	HealthOK           = "ok"
	HealthUnconfigured = "unconfigured"
	HealthError        = "error"
	HealthLinked       = "linked"
	HealthUnlinked     = "unlinked"
	HealthExpired      = "expired"
	HealthEnabled      = "enabled"
	HealthDisabled     = "disabled"
)

// LLM providers.
const (
	LLMProviderGemini    = "gemini"
	LLMProviderOpenAI    = "openai"
	LLMProviderAnthropic = "anthropic"
	LLMProviderOllama    = "ollama"
)

// App settings keys (stored AES-256-GCM encrypted in app_settings).
const (
	SettingLLMConfig       = "llm_config"
	SettingGoogleToken     = "google_oauth_token"
	SettingGoogleOAuthCSRF = "google_oauth_state"
)

// SSE event types.
const (
	SSEEventApprovalCreated = "approval.created"
	SSEEventApprovalUpdated = "approval.updated"
	SSEEventThreadCreated   = "thread.created"
	SSEEventDiscoveryStatus = "discovery.status"
	SSEEventHealthChanged   = "health.changed"
)

// FCM platforms.
const (
	PlatformAndroid = "android"
	PlatformWeb     = "web"
)

// Required field identifiers.
const (
	RequiredFieldDate     = "date"
	RequiredFieldTime     = "time"
	RequiredFieldLocation = "location"
)
