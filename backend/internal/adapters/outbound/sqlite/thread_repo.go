package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type ThreadRepo struct{ db *DB }

var _ ports.ThreadRepository = (*ThreadRepo)(nil)

func NewThreadRepo(db *DB) *ThreadRepo { return &ThreadRepo{db: db} }

func (r *ThreadRepo) Create(ctx context.Context, t *domain.Thread) error {
	now := time.Now().UTC()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO threads (id, chat_id, category_id, title, summary, status, execution_badge, is_read, event_date, event_time, event_location, calendar_event_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.ChatID, t.CategoryID, t.Title, t.Summary, t.Status, nullString(t.ExecutionBadge),
		boolToInt(t.IsRead), nullString(t.EventDate), nullString(t.EventTime), nullString(t.EventLocation),
		nullString(t.CalendarEventID), t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *ThreadRepo) GetByID(ctx context.Context, id string) (*domain.Thread, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, chat_id, category_id, title, summary, status, execution_badge, is_read, event_date, event_time, event_location, calendar_event_id, created_at, updated_at
		 FROM threads WHERE id = ?`, id,
	)
	return scanThread(row)
}

func (r *ThreadRepo) ListByCategory(ctx context.Context, categoryID string, unreadOnly bool) ([]domain.Thread, error) {
	query := `SELECT id, chat_id, category_id, title, summary, status, execution_badge, is_read, event_date, event_time, event_location, calendar_event_id, created_at, updated_at
	          FROM threads WHERE category_id = ?`
	args := []any{categoryID}
	if unreadOnly {
		query += ` AND is_read = 0`
	}
	query += ` ORDER BY created_at DESC`
	rows, err := r.db.Reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectThreads(rows)
}

func (r *ThreadRepo) ListRecentByChat(ctx context.Context, chatID string, limit int) ([]domain.Thread, error) {
	if limit <= 0 {
		limit = domain.RecentContextLimit
	}
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, chat_id, category_id, title, summary, status, execution_badge, is_read, event_date, event_time, event_location, calendar_event_id, created_at, updated_at
		 FROM threads WHERE chat_id = ? ORDER BY created_at DESC LIMIT ?`, chatID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectThreads(rows)
}

func (r *ThreadRepo) Update(ctx context.Context, t *domain.Thread) error {
	t.UpdatedAt = time.Now().UTC()
	res, err := r.db.Writer.ExecContext(ctx,
		`UPDATE threads SET title = ?, summary = ?, status = ?, execution_badge = ?, is_read = ?, event_date = ?, event_time = ?, event_location = ?, calendar_event_id = ?, updated_at = ?
		 WHERE id = ?`,
		t.Title, t.Summary, t.Status, nullString(t.ExecutionBadge), boolToInt(t.IsRead),
		nullString(t.EventDate), nullString(t.EventTime), nullString(t.EventLocation),
		nullString(t.CalendarEventID), t.UpdatedAt, t.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ThreadRepo) MarkRead(ctx context.Context, id string) error {
	res, err := r.db.Writer.ExecContext(ctx, `UPDATE threads SET is_read = 1, updated_at = ? WHERE id = ?`, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ThreadRepo) LinkMessage(ctx context.Context, tm *domain.ThreadMessage) error {
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT OR REPLACE INTO thread_messages (thread_id, message_id, weight, is_key_message) VALUES (?, ?, ?, ?)`,
		tm.ThreadID, tm.MessageID, tm.Weight, boolToInt(tm.IsKeyMessage),
	)
	return err
}

func (r *ThreadRepo) ListMessages(ctx context.Context, threadID string) ([]domain.Message, map[string]domain.ThreadMessage, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT m.id, m.waha_message_id, m.chat_id, m.batch_id, m.sender_id, m.sender_name, m.body, m.has_image, m.ocr_text, m.is_from_me, m.is_history, m.weight, m.timestamp, m.created_at,
		        tm.weight, tm.is_key_message
		 FROM thread_messages tm
		 JOIN messages m ON m.id = tm.message_id
		 WHERE tm.thread_id = ?
		 ORDER BY m.timestamp ASC`, threadID,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	msgs := make([]domain.Message, 0)
	meta := make(map[string]domain.ThreadMessage)
	for rows.Next() {
		var m domain.Message
		var batchID sql.NullString
		var hasImg, fromMe, isHist, isKey int
		var tmWeight float64
		if err := rows.Scan(
			&m.ID, &m.WAHAMessageID, &m.ChatID, &batchID, &m.SenderID, &m.SenderName,
			&m.Body, &hasImg, &m.OCRText, &fromMe, &isHist, &m.Weight, &m.Timestamp, &m.CreatedAt,
			&tmWeight, &isKey,
		); err != nil {
			return nil, nil, err
		}
		m.BatchID = stringPtr(batchID)
		m.HasImage = hasImg == 1
		m.IsFromMe = fromMe == 1
		m.IsHistory = isHist == 1
		msgs = append(msgs, m)
		meta[m.ID] = domain.ThreadMessage{
			ThreadID:     threadID,
			MessageID:    m.ID,
			Weight:       tmWeight,
			IsKeyMessage: isKey == 1,
		}
	}
	return msgs, meta, rows.Err()
}

func scanThread(row rowScanner) (*domain.Thread, error) {
	var t domain.Thread
	var badge, evDate, evTime, evLoc, calID sql.NullString
	var isRead int
	err := row.Scan(
		&t.ID, &t.ChatID, &t.CategoryID, &t.Title, &t.Summary, &t.Status, &badge,
		&isRead, &evDate, &evTime, &evLoc, &calID, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.ExecutionBadge = stringPtr(badge)
	t.IsRead = isRead == 1
	t.EventDate = stringPtr(evDate)
	t.EventTime = stringPtr(evTime)
	t.EventLocation = stringPtr(evLoc)
	t.CalendarEventID = stringPtr(calID)
	return &t, nil
}

func collectThreads(rows *sql.Rows) ([]domain.Thread, error) {
	out := make([]domain.Thread, 0)
	for rows.Next() {
		t, err := scanThread(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}
