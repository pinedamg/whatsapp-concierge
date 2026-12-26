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

type ApprovalRepo struct{ db *DB }

var _ ports.ApprovalRepository = (*ApprovalRepo)(nil)

func NewApprovalRepo(db *DB) *ApprovalRepo { return &ApprovalRepo{db: db} }

func (r *ApprovalRepo) Create(ctx context.Context, a *domain.ApprovalRequest) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	payload, err := json.Marshal(a.ProposedPayload)
	if err != nil {
		return err
	}
	_, err = r.db.Writer.ExecContext(ctx,
		`INSERT INTO approval_requests (id, thread_id, rule_id, status, fall_safe_reason, proposed_action, proposed_payload_json, confidence, undo_job_id, rejection_reason, created_at, resolved_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.ThreadID, nullString(a.RuleID), a.Status, nullString(a.FallSafeReason),
		a.ProposedAction, string(payload), a.Confidence, nullString(a.UndoJobID),
		nullString(a.RejectionReason), a.CreatedAt, nullTime(a.ResolvedAt),
	)
	return err
}

func (r *ApprovalRepo) GetByID(ctx context.Context, id string) (*domain.ApprovalRequest, error) {
	row := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, thread_id, rule_id, status, fall_safe_reason, proposed_action, proposed_payload_json, confidence, undo_job_id, rejection_reason, created_at, resolved_at
		 FROM approval_requests WHERE id = ?`, id,
	)
	return scanApproval(row)
}

func (r *ApprovalRepo) ListPending(ctx context.Context) ([]domain.ApprovalRequest, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, thread_id, rule_id, status, fall_safe_reason, proposed_action, proposed_payload_json, confidence, undo_job_id, rejection_reason, created_at, resolved_at
		 FROM approval_requests WHERE status IN (?, ?) ORDER BY created_at DESC`,
		domain.ApprovalStatusPending, domain.ApprovalStatusUndoPending,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.ApprovalRequest, 0)
	for rows.Next() {
		a, err := scanApproval(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (r *ApprovalRepo) CountPending(ctx context.Context) (int, error) {
	var count int
	err := r.db.Reader.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM approval_requests WHERE status IN (?, ?)`,
		domain.ApprovalStatusPending, domain.ApprovalStatusUndoPending,
	).Scan(&count)
	return count, err
}

func (r *ApprovalRepo) CountConsecutiveUneditedByRule(ctx context.Context, ruleID string) (int, error) {
	var count int
	err := r.db.Reader.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM approval_requests
		 WHERE rule_id = ? AND status = ? AND COALESCE(resolved_at, created_at) > COALESCE(
		   (SELECT MAX(created_at) FROM correction_memory WHERE rule_id = ?),
		   '1970-01-01T00:00:00Z'
		 )`,
		ruleID, domain.ApprovalStatusExecuted, ruleID,
	).Scan(&count)
	return count, err
}

func (r *ApprovalRepo) Update(ctx context.Context, a *domain.ApprovalRequest) error {
	payload, err := json.Marshal(a.ProposedPayload)
	if err != nil {
		return err
	}
	res, err := r.db.Writer.ExecContext(ctx,
		`UPDATE approval_requests SET rule_id = ?, status = ?, fall_safe_reason = ?, proposed_action = ?, proposed_payload_json = ?, confidence = ?, undo_job_id = ?, rejection_reason = ?, resolved_at = ?
		 WHERE id = ?`,
		nullString(a.RuleID), a.Status, nullString(a.FallSafeReason), a.ProposedAction,
		string(payload), a.Confidence, nullString(a.UndoJobID), nullString(a.RejectionReason),
		nullTime(a.ResolvedAt), a.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanApproval(row rowScanner) (*domain.ApprovalRequest, error) {
	var a domain.ApprovalRequest
	var ruleID, fallSafe, undoJobID, rejReason sql.NullString
	var payloadJSON string
	var resolvedAt sql.NullTime
	err := row.Scan(
		&a.ID, &a.ThreadID, &ruleID, &a.Status, &fallSafe, &a.ProposedAction,
		&payloadJSON, &a.Confidence, &undoJobID, &rejReason, &a.CreatedAt, &resolvedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.RuleID = stringPtr(ruleID)
	a.FallSafeReason = stringPtr(fallSafe)
	a.UndoJobID = stringPtr(undoJobID)
	a.RejectionReason = stringPtr(rejReason)
	a.ResolvedAt = timePtr(resolvedAt)
	_ = json.Unmarshal([]byte(payloadJSON), &a.ProposedPayload)
	return &a, nil
}
