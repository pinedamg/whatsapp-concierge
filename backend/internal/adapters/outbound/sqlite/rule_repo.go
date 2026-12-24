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

type RuleRepo struct{ db *DB }

var _ ports.RuleRepository = (*RuleRepo)(nil)

func NewRuleRepo(db *DB) *RuleRepo { return &RuleRepo{db: db} }

func (r *RuleRepo) Create(ctx context.Context, rule *domain.Rule) error {
	now := time.Now().UTC()
	if rule.CreatedAt.IsZero() {
		rule.CreatedAt = now
	}
	rule.UpdatedAt = now
	kw, _ := json.Marshal(nonNilSlice(rule.Keywords))
	rx, _ := json.Marshal(nonNilSlice(rule.RegexPatterns))
	req, _ := json.Marshal(nonNilSlice(rule.RequiredFields))
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO rules (id, category_id, name, enabled, keywords_json, regex_patterns_json, detect_datetime, action, required_fields_json, confidence_threshold, extra_instructions, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rule.ID, rule.CategoryID, rule.Name, boolToInt(rule.Enabled), string(kw), string(rx),
		boolToInt(rule.DetectDatetime), rule.Action, string(req), rule.ConfidenceThreshold,
		rule.ExtraInstructions, rule.CreatedAt, rule.UpdatedAt,
	)
	return err
}

func (r *RuleRepo) GetByID(ctx context.Context, id string) (*domain.Rule, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, category_id, name, enabled, keywords_json, regex_patterns_json, detect_datetime, action, required_fields_json, confidence_threshold, extra_instructions, created_at, updated_at
		 FROM rules WHERE id = ?`, id,
	)
	return scanRule(row)
}

func (r *RuleRepo) List(ctx context.Context) ([]domain.Rule, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, category_id, name, enabled, keywords_json, regex_patterns_json, detect_datetime, action, required_fields_json, confidence_threshold, extra_instructions, created_at, updated_at
		 FROM rules ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectRules(rows)
}

func (r *RuleRepo) ListByCategory(ctx context.Context, categoryID string) ([]domain.Rule, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, category_id, name, enabled, keywords_json, regex_patterns_json, detect_datetime, action, required_fields_json, confidence_threshold, extra_instructions, created_at, updated_at
		 FROM rules WHERE category_id = ? ORDER BY name ASC`, categoryID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectRules(rows)
}

func (r *RuleRepo) Update(ctx context.Context, rule *domain.Rule) error {
	rule.UpdatedAt = time.Now().UTC()
	kw, _ := json.Marshal(nonNilSlice(rule.Keywords))
	rx, _ := json.Marshal(nonNilSlice(rule.RegexPatterns))
	req, _ := json.Marshal(nonNilSlice(rule.RequiredFields))
	res, err := r.db.Writer.ExecContext(ctx,
		`UPDATE rules SET name = ?, enabled = ?, keywords_json = ?, regex_patterns_json = ?, detect_datetime = ?, action = ?, required_fields_json = ?, confidence_threshold = ?, extra_instructions = ?, updated_at = ?
		 WHERE id = ?`,
		rule.Name, boolToInt(rule.Enabled), string(kw), string(rx), boolToInt(rule.DetectDatetime),
		rule.Action, string(req), rule.ConfidenceThreshold, rule.ExtraInstructions, rule.UpdatedAt, rule.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *RuleRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.Writer.ExecContext(ctx, `DELETE FROM rules WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanRule(row rowScanner) (*domain.Rule, error) {
	var rule domain.Rule
	var enabled, detectDT int
	var kw, rx, req string
	err := row.Scan(
		&rule.ID, &rule.CategoryID, &rule.Name, &enabled, &kw, &rx, &detectDT,
		&rule.Action, &req, &rule.ConfidenceThreshold, &rule.ExtraInstructions,
		&rule.CreatedAt, &rule.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rule.Enabled = enabled == 1
	rule.DetectDatetime = detectDT == 1
	rule.Keywords = make([]string, 0)
	rule.RegexPatterns = make([]string, 0)
	rule.RequiredFields = make([]string, 0)
	_ = json.Unmarshal([]byte(kw), &rule.Keywords)
	_ = json.Unmarshal([]byte(rx), &rule.RegexPatterns)
	_ = json.Unmarshal([]byte(req), &rule.RequiredFields)
	return &rule, nil
}

func collectRules(rows *sql.Rows) ([]domain.Rule, error) {
	out := make([]domain.Rule, 0)
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rule)
	}
	return out, rows.Err()
}
