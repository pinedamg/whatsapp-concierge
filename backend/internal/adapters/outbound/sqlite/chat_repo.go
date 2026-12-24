package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type ChatRepo struct{ db *DB }

var _ ports.ChatRepository = (*ChatRepo)(nil)

func NewChatRepo(db *DB) *ChatRepo { return &ChatRepo{db: db} }

func (r *ChatRepo) Create(ctx context.Context, c *domain.Chat) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if c.DiscoveryStatus == "" {
		c.DiscoveryStatus = domain.DiscoveryStatusIdle
	}
	noiseBytes, err := json.Marshal(nonNilSlice(c.CustomNoise))
	if err != nil {
		return err
	}
	_, err = r.db.Writer.ExecContext(ctx,
		`INSERT INTO chats (id, waha_chat_id, category_id, name, autonomy_override, history_days, discovery_status, discovery_proposal_json, custom_noise_json, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.WAHAChatID, c.CategoryID, c.Name, nullString(c.AutonomyOverride), c.HistoryDays,
		c.DiscoveryStatus, nullString(c.DiscoveryProposalJSON), string(noiseBytes), c.CreatedAt, c.UpdatedAt,
	)
	if isUniqueConstraintErr(err) {
		return domain.ErrDuplicate
	}
	return err
}

func (r *ChatRepo) GetByID(ctx context.Context, id string) (*domain.Chat, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, waha_chat_id, category_id, name, autonomy_override, history_days, discovery_status, discovery_proposal_json, custom_noise_json, created_at, updated_at
		 FROM chats WHERE id = ?`, id,
	)
	return scanChat(row)
}

func (r *ChatRepo) GetByWAHAChatID(ctx context.Context, wahaChatID string) (*domain.Chat, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, waha_chat_id, category_id, name, autonomy_override, history_days, discovery_status, discovery_proposal_json, custom_noise_json, created_at, updated_at
		 FROM chats WHERE waha_chat_id = ?`, wahaChatID,
	)
	return scanChat(row)
}

func (r *ChatRepo) List(ctx context.Context) ([]domain.Chat, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, waha_chat_id, category_id, name, autonomy_override, history_days, discovery_status, discovery_proposal_json, custom_noise_json, created_at, updated_at
		 FROM chats ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Chat, 0)
	for rows.Next() {
		c, err := scanChat(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (r *ChatRepo) Update(ctx context.Context, c *domain.Chat) error {
	c.UpdatedAt = time.Now().UTC()
	noiseBytes, err := json.Marshal(nonNilSlice(c.CustomNoise))
	if err != nil {
		return err
	}
	res, err := r.db.Writer.ExecContext(ctx,
		`UPDATE chats SET category_id = ?, name = ?, autonomy_override = ?, history_days = ?, discovery_status = ?, discovery_proposal_json = ?, custom_noise_json = ?, updated_at = ?
		 WHERE id = ?`,
		c.CategoryID, c.Name, nullString(c.AutonomyOverride), c.HistoryDays,
		c.DiscoveryStatus, nullString(c.DiscoveryProposalJSON), string(noiseBytes), c.UpdatedAt, c.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ChatRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.Writer.ExecContext(ctx, `DELETE FROM chats WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanChat(row rowScanner) (*domain.Chat, error) {
	var c domain.Chat
	var override, proposal sql.NullString
	var noiseJSON string
	err := row.Scan(
		&c.ID, &c.WAHAChatID, &c.CategoryID, &c.Name, &override, &c.HistoryDays,
		&c.DiscoveryStatus, &proposal, &noiseJSON, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.AutonomyOverride = stringPtr(override)
	c.DiscoveryProposalJSON = stringPtr(proposal)
	c.CustomNoise = make([]string, 0)
	_ = json.Unmarshal([]byte(noiseJSON), &c.CustomNoise)
	return &c, nil
}

func nonNilSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
