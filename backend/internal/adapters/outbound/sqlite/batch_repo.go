package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type BatchRepo struct{ db *DB }

var _ ports.BatchRepository = (*BatchRepo)(nil)

func NewBatchRepo(db *DB) *BatchRepo { return &BatchRepo{db: db} }

func (r *BatchRepo) GetOpenByChat(ctx context.Context, chatID string) (*domain.MessageBatch, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, chat_id, status, is_history, is_reconnect_backlog, char_count, created_at, closed_at
		 FROM messages_batches WHERE chat_id = ? AND status = ? ORDER BY created_at DESC LIMIT 1`,
		chatID, domain.BatchStatusOpen,
	)
	return scanBatch(row)
}

func (r *BatchRepo) GetByID(ctx context.Context, id string) (*domain.MessageBatch, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, chat_id, status, is_history, is_reconnect_backlog, char_count, created_at, closed_at
		 FROM messages_batches WHERE id = ?`, id,
	)
	return scanBatch(row)
}

func (r *BatchRepo) Create(ctx context.Context, b *domain.MessageBatch) error {
	if b.CreatedAt.IsZero() {
		b.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO messages_batches (id, chat_id, status, is_history, is_reconnect_backlog, char_count, created_at, closed_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.ChatID, b.Status, boolToInt(b.IsHistory), boolToInt(b.IsReconnectBacklog), b.CharCount, b.CreatedAt, nullTime(b.ClosedAt),
	)
	return err
}

func (r *BatchRepo) Update(ctx context.Context, b *domain.MessageBatch) error {
	res, err := r.db.Writer.ExecContext(ctx,
		`UPDATE messages_batches SET status = ?, is_history = ?, is_reconnect_backlog = ?, char_count = ?, closed_at = ?
		 WHERE id = ?`,
		b.Status, boolToInt(b.IsHistory), boolToInt(b.IsReconnectBacklog), b.CharCount, nullTime(b.ClosedAt), b.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *BatchRepo) CloseAndQueue(ctx context.Context, batchID string, closedAt time.Time) error {
	res, err := r.db.Writer.ExecContext(ctx,
		`UPDATE messages_batches SET status = ?, closed_at = ? WHERE id = ? AND status = ?`,
		domain.BatchStatusQueued, closedAt.UTC(), batchID, domain.BatchStatusOpen,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanBatch(row rowScanner) (*domain.MessageBatch, error) {
	var b domain.MessageBatch
	var isHist, isBacklog int
	var closedAt sql.NullTime
	err := row.Scan(&b.ID, &b.ChatID, &b.Status, &isHist, &isBacklog, &b.CharCount, &b.CreatedAt, &closedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	b.IsHistory = isHist == 1
	b.IsReconnectBacklog = isBacklog == 1
	b.ClosedAt = timePtr(closedAt)
	return &b, nil
}
