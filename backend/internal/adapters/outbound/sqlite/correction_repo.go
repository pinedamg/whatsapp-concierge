package sqlite

import (
	"context"
	"database/sql"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type CorrectionRepo struct{ db *DB }

var _ ports.CorrectionRepository = (*CorrectionRepo)(nil)

func NewCorrectionRepo(db *DB) *CorrectionRepo { return &CorrectionRepo{db: db} }

func (r *CorrectionRepo) Create(ctx context.Context, c *domain.CorrectionMemory) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO correction_memory (id, category_id, rule_id, kind, before_json, after_json, rejection_reason, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, nullString(c.CategoryID), nullString(c.RuleID), c.Kind, c.BeforeJSON,
		nullString(c.AfterJSON), nullString(c.RejectionReason), c.CreatedAt,
	)
	return err
}

func (r *CorrectionRepo) List(ctx context.Context, limit int) ([]domain.CorrectionMemory, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, category_id, rule_id, kind, before_json, after_json, rejection_reason, created_at
		 FROM correction_memory ORDER BY created_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectCorrections(rows)
}

func (r *CorrectionRepo) ListRecentByCategory(ctx context.Context, categoryID string, limit int) ([]domain.CorrectionMemory, error) {
	if limit <= 0 {
		limit = domain.FewShotExamplesLimit
	}
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, category_id, rule_id, kind, before_json, after_json, rejection_reason, created_at
		 FROM correction_memory WHERE category_id = ? ORDER BY created_at DESC LIMIT ?`, categoryID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectCorrections(rows)
}

func (r *CorrectionRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.Writer.ExecContext(ctx, `DELETE FROM correction_memory WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func collectCorrections(rows *sql.Rows) ([]domain.CorrectionMemory, error) {
	out := make([]domain.CorrectionMemory, 0)
	for rows.Next() {
		var c domain.CorrectionMemory
		var catID, ruleID, afterJSON, rejReason sql.NullString
		if err := rows.Scan(&c.ID, &catID, &ruleID, &c.Kind, &c.BeforeJSON, &afterJSON, &rejReason, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.CategoryID = stringPtr(catID)
		c.RuleID = stringPtr(ruleID)
		c.AfterJSON = stringPtr(afterJSON)
		c.RejectionReason = stringPtr(rejReason)
		out = append(out, c)
	}
	return out, rows.Err()
}
