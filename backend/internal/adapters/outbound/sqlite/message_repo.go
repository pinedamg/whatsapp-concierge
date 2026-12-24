package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type MessageRepo struct{ db *DB }

var _ ports.MessageRepository = (*MessageRepo)(nil)

func NewMessageRepo(db *DB) *MessageRepo { return &MessageRepo{db: db} }

func (r *MessageRepo) Create(ctx context.Context, m *domain.Message) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	if m.Timestamp.IsZero() {
		m.Timestamp = m.CreatedAt
	}
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO messages (id, waha_message_id, chat_id, batch_id, sender_id, sender_name, body, has_image, ocr_text, is_from_me, is_history, weight, timestamp, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.WAHAMessageID, m.ChatID, nullString(m.BatchID), m.SenderID, m.SenderName,
		m.Body, boolToInt(m.HasImage), m.OCRText, boolToInt(m.IsFromMe), boolToInt(m.IsHistory),
		m.Weight, m.Timestamp.UTC(), m.CreatedAt,
	)
	if isUniqueConstraintErr(err) {
		return domain.ErrDuplicate
	}
	return err
}

func (r *MessageRepo) GetByID(ctx context.Context, id string) (*domain.Message, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, waha_message_id, chat_id, batch_id, sender_id, sender_name, body, has_image, ocr_text, is_from_me, is_history, weight, timestamp, created_at
		 FROM messages WHERE id = ?`, id,
	)
	return scanMessage(row)
}

func (r *MessageRepo) GetByWAHAMessageID(ctx context.Context, wahaMsgID string) (*domain.Message, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, waha_message_id, chat_id, batch_id, sender_id, sender_name, body, has_image, ocr_text, is_from_me, is_history, weight, timestamp, created_at
		 FROM messages WHERE waha_message_id = ?`, wahaMsgID,
	)
	return scanMessage(row)
}

func (r *MessageRepo) ListByBatch(ctx context.Context, batchID string) ([]domain.Message, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, waha_message_id, chat_id, batch_id, sender_id, sender_name, body, has_image, ocr_text, is_from_me, is_history, weight, timestamp, created_at
		 FROM messages WHERE batch_id = ? ORDER BY timestamp ASC`, batchID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectMessages(rows)
}

func (r *MessageRepo) ListRecentByChat(ctx context.Context, chatID string, limit int) ([]domain.Message, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, waha_message_id, chat_id, batch_id, sender_id, sender_name, body, has_image, ocr_text, is_from_me, is_history, weight, timestamp, created_at
		 FROM messages WHERE chat_id = ? ORDER BY timestamp DESC LIMIT ?`, chatID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectMessages(rows)
}

func (r *MessageRepo) UpdateOCRAndWeight(ctx context.Context, id, ocrText string, weight float64) error {
	_, err := r.db.Writer.ExecContext(ctx,
		`UPDATE messages SET ocr_text = ?, weight = ? WHERE id = ?`, ocrText, weight, id,
	)
	return err
}

func scanMessage(row rowScanner) (*domain.Message, error) {
	var m domain.Message
	var batchID sql.NullString
	var hasImg, fromMe, isHist int
	err := row.Scan(
		&m.ID, &m.WAHAMessageID, &m.ChatID, &batchID, &m.SenderID, &m.SenderName,
		&m.Body, &hasImg, &m.OCRText, &fromMe, &isHist, &m.Weight, &m.Timestamp, &m.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	m.BatchID = stringPtr(batchID)
	m.HasImage = hasImg == 1
	m.IsFromMe = fromMe == 1
	m.IsHistory = isHist == 1
	return &m, nil
}

func collectMessages(rows *sql.Rows) ([]domain.Message, error) {
	out := make([]domain.Message, 0)
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}
