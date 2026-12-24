package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

type CategoryRepo struct{ db *DB }

var _ ports.CategoryRepository = (*CategoryRepo)(nil)

func NewCategoryRepo(db *DB) *CategoryRepo { return &CategoryRepo{db: db} }

func (r *CategoryRepo) Create(ctx context.Context, c *domain.Category) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	_, err := r.db.Writer.ExecContext(ctx,
		`INSERT INTO categories (id, name, autonomy_mode, extra_instructions, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.ID, c.Name, c.AutonomyMode, c.ExtraInstructions, c.CreatedAt, c.UpdatedAt,
	)
	if isUniqueConstraintErr(err) {
		return domain.ErrDuplicate
	}
	return err
}

func (r *CategoryRepo) GetByID(ctx context.Context, id string) (*domain.Category, error) {
	var c domain.Category
	err := r.db.Reader.QueryRowContext(ctx,
		`SELECT id, name, autonomy_mode, extra_instructions, created_at, updated_at FROM categories WHERE id = ?`, id,
	).Scan(&c.ID, &c.Name, &c.AutonomyMode, &c.ExtraInstructions, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepo) List(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.db.Reader.QueryContext(ctx,
		`SELECT id, name, autonomy_mode, extra_instructions, created_at, updated_at FROM categories ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Category, 0)
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.AutonomyMode, &c.ExtraInstructions, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CategoryRepo) Update(ctx context.Context, c *domain.Category) error {
	c.UpdatedAt = time.Now().UTC()
	res, err := r.db.Writer.ExecContext(ctx,
		`UPDATE categories SET name = ?, autonomy_mode = ?, extra_instructions = ?, updated_at = ? WHERE id = ?`,
		c.Name, c.AutonomyMode, c.ExtraInstructions, c.UpdatedAt, c.ID,
	)
	if isUniqueConstraintErr(err) {
		return domain.ErrDuplicate
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CategoryRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.Writer.ExecContext(ctx, `DELETE FROM categories WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
