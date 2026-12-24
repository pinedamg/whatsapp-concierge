package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type AuditRepo struct{ db *DB }

var _ ports.AuditRepository = (*AuditRepo)(nil)

func NewAuditRepo(db *DB) *AuditRepo { return &AuditRepo{db: db} }

func (r *AuditRepo) Create(ctx context.Context, a *domain.AuditLog) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO audit_logs (id, trace_id, chat_id, batch_id, rule_id, pipeline_level, status, payload_json, ocr_text, weights_json, confidence, llm_output_json, action_taken, error_message, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.TraceID, nullString(a.ChatID), nullString(a.BatchID), nullString(a.RuleID),
		a.PipelineLevel, a.Status, a.PayloadJSON, nullString(a.OCRText), nullString(a.WeightsJSON),
		nullFloat(a.Confidence), nullString(a.LLMOutputJSON), nullString(a.ActionTaken),
		nullString(a.ErrorMessage), a.CreatedAt,
	)
	return err
}

func (r *AuditRepo) List(ctx context.Context, filter ports.AuditFilter) ([]domain.AuditLog, error) {
	var where []string
	var args []any
	if !filter.IncludeNoise {
		where = append(where, "pipeline_level > 0")
	}
	if filter.ChatID != "" {
		where = append(where, "chat_id = ?")
		args = append(args, filter.ChatID)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	query := `SELECT id, trace_id, chat_id, batch_id, rule_id, pipeline_level, status, payload_json, ocr_text, weights_json, confidence, llm_output_json, action_taken, error_message, created_at FROM audit_logs`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 200
	}
	query += " ORDER BY created_at DESC LIMIT ?"
	args = append(args, limit)

	rows, err := r.db.Reader.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.AuditLog, 0)
	for rows.Next() {
		var a domain.AuditLog
		var chatID, batchID, ruleID, ocr, weights, llmOut, action, errMsg sql.NullString
		var conf sql.NullFloat64
		if err := rows.Scan(
			&a.ID, &a.TraceID, &chatID, &batchID, &ruleID, &a.PipelineLevel, &a.Status,
			&a.PayloadJSON, &ocr, &weights, &conf, &llmOut, &action, &errMsg, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		a.ChatID = stringPtr(chatID)
		a.BatchID = stringPtr(batchID)
		a.RuleID = stringPtr(ruleID)
		a.OCRText = stringPtr(ocr)
		a.WeightsJSON = stringPtr(weights)
		a.Confidence = floatPtr(conf)
		a.LLMOutputJSON = stringPtr(llmOut)
		a.ActionTaken = stringPtr(action)
		a.ErrorMessage = stringPtr(errMsg)
		out = append(out, a)
	}
	return out, rows.Err()
}
