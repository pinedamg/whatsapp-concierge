package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type SettingsRepo struct{ db *DB }

var _ ports.SettingsRepository = (*SettingsRepo)(nil)

func NewSettingsRepo(db *DB) *SettingsRepo { return &SettingsRepo{db: db} }

func (r *SettingsRepo) GetEncrypted(ctx context.Context, key string) (string, error) {
	var val string
	err := r.db.Reader.QueryRowContext(ctx, `SELECT value_encrypted FROM app_settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return val, err
}

func (r *SettingsRepo) SetEncrypted(ctx context.Context, key, encryptedValue string) error {
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO app_settings (key, value_encrypted, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value_encrypted = excluded.value_encrypted, updated_at = excluded.updated_at`,
		key, encryptedValue, time.Now().UTC(),
	)
	return err
}

func (r *SettingsRepo) Delete(ctx context.Context, key string) error {
	_, err := r.db.Writer.ExecContext(ctx, `DELETE FROM app_settings WHERE key = ?`, key)
	return err
}
