package ports

import (
	"context"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
)

type CategoryRepository interface {
	Create(ctx context.Context, c *domain.Category) error
	GetByID(ctx context.Context, id string) (*domain.Category, error)
	List(ctx context.Context) ([]domain.Category, error)
	Update(ctx context.Context, c *domain.Category) error
	Delete(ctx context.Context, id string) error
}

type ChatRepository interface {
	Create(ctx context.Context, c *domain.Chat) error
	GetByID(ctx context.Context, id string) (*domain.Chat, error)
	GetByWAHAChatID(ctx context.Context, wahaChatID string) (*domain.Chat, error)
	List(ctx context.Context) ([]domain.Chat, error)
	Update(ctx context.Context, c *domain.Chat) error
	Delete(ctx context.Context, id string) error
}

type RuleRepository interface {
	Create(ctx context.Context, r *domain.Rule) error
	GetByID(ctx context.Context, id string) (*domain.Rule, error)
	List(ctx context.Context) ([]domain.Rule, error)
	ListByCategory(ctx context.Context, categoryID string) ([]domain.Rule, error)
	Update(ctx context.Context, r *domain.Rule) error
	Delete(ctx context.Context, id string) error
}

type BatchRepository interface {
	GetOpenByChat(ctx context.Context, chatID string) (*domain.MessageBatch, error)
	GetByID(ctx context.Context, id string) (*domain.MessageBatch, error)
	Create(ctx context.Context, b *domain.MessageBatch) error
	Update(ctx context.Context, b *domain.MessageBatch) error
	CloseAndQueue(ctx context.Context, batchID string, closedAt time.Time) error
}

type MessageRepository interface {
	Create(ctx context.Context, m *domain.Message) error
	GetByID(ctx context.Context, id string) (*domain.Message, error)
	GetByWAHAMessageID(ctx context.Context, wahaMsgID string) (*domain.Message, error)
	ListByBatch(ctx context.Context, batchID string) ([]domain.Message, error)
	ListRecentByChat(ctx context.Context, chatID string, limit int) ([]domain.Message, error)
	UpdateOCRAndWeight(ctx context.Context, id, ocrText string, weight float64) error
}

type ThreadRepository interface {
	Create(ctx context.Context, t *domain.Thread) error
	GetByID(ctx context.Context, id string) (*domain.Thread, error)
	ListByCategory(ctx context.Context, categoryID string, unreadOnly bool) ([]domain.Thread, error)
	ListRecentByChat(ctx context.Context, chatID string, limit int) ([]domain.Thread, error)
	Update(ctx context.Context, t *domain.Thread) error
	MarkRead(ctx context.Context, id string) error
	LinkMessage(ctx context.Context, tm *domain.ThreadMessage) error
	ListMessages(ctx context.Context, threadID string) ([]domain.Message, map[string]domain.ThreadMessage, error)
}

type ApprovalRepository interface {
	Create(ctx context.Context, a *domain.ApprovalRequest) error
	GetByID(ctx context.Context, id string) (*domain.ApprovalRequest, error)
	ListPending(ctx context.Context) ([]domain.ApprovalRequest, error)
	CountPending(ctx context.Context) (int, error)
	CountConsecutiveUneditedByRule(ctx context.Context, ruleID string) (int, error)
	Update(ctx context.Context, a *domain.ApprovalRequest) error
}

type AuditFilter struct {
	IncludeNoise bool
	ChatID       string
	Status       string
	Limit        int
}

type AuditRepository interface {
	Create(ctx context.Context, a *domain.AuditLog) error
	List(ctx context.Context, filter AuditFilter) ([]domain.AuditLog, error)
}

type CorrectionRepository interface {
	Create(ctx context.Context, c *domain.CorrectionMemory) error
	List(ctx context.Context, limit int) ([]domain.CorrectionMemory, error)
	ListRecentByCategory(ctx context.Context, categoryID string, limit int) ([]domain.CorrectionMemory, error)
	Delete(ctx context.Context, id string) error
}

type SettingsRepository interface {
	GetEncrypted(ctx context.Context, key string) (string, error)
	SetEncrypted(ctx context.Context, key, encryptedValue string) error
	Delete(ctx context.Context, key string) error
}

type FCMTokenRepository interface {
	Upsert(ctx context.Context, token *domain.FCMToken) error
	ListAll(ctx context.Context) ([]domain.FCMToken, error)
	Delete(ctx context.Context, token string) error
}
