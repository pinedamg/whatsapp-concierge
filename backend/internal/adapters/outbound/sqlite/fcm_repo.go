package sqlite

import (
	"context"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type FCMTokenRepo struct{ db *DB }

var _ ports.FCMTokenRepository = (*FCMTokenRepo)(nil)

func NewFCMTokenRepo(db *DB) *FCMTokenRepo { return &FCMTokenRepo{db: db} }

func (r *FCMTokenRepo) Upsert(ctx context.Context, token *domain.FCMToken) error {
	now := time.Now().UTC()
	if token.CreatedAt.IsZero() {
		token.CreatedAt = now
	}
	token.LastUsedAt = now
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO fcm_tokens (token, platform, created_at, last_used_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(token) DO UPDATE SET platform = excluded.platform, last_used_at = excluded.last_used_at`,
		token.Token, token.Platform, token.CreatedAt, token.LastUsedAt,
	)
	return err
}

func (r *FCMTokenRepo) ListAll(ctx context.Context) ([]domain.FCMToken, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT token, platform, created_at, last_used_at FROM fcm_tokens ORDER BY last_used_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.FCMToken, 0)
	for rows.Next() {
		var t domain.FCMToken
		if err := rows.Scan(&t.Token, &t.Platform, &t.CreatedAt, &t.LastUsedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *FCMTokenRepo) Delete(ctx context.Context, token string) error {
	_, err := r.db.Writer.ExecContext(ctx, `DELETE FROM fcm_tokens WHERE token = ?`, token)
	return err
}
