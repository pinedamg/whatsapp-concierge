package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	"maragu.dev/goqite"
	_ "modernc.org/sqlite"

	"whatsapp-concierge/backend/internal/core/domain"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// DB wraps separate writer and reader SQLite connection pools plus goqite queues.
type DB struct {
	Writer *sql.DB
	Reader *sql.DB

	BatchQueue     *goqite.Queue
	ApprovalQueue  *goqite.Queue
	DiscoveryQueue *goqite.Queue
}

// Open initializes writer (MaxOpenConns=1) and reader (mode=ro) SQLite pools,
// runs embedded goose migrations, and sets up goqite tables.
func Open(ctx context.Context, dbPath string) (*DB, error) {
	if dbPath == "" {
		return nil, errors.New("sqlite db path is required")
	}
	if !strings.HasPrefix(dbPath, ":memory:") && !strings.Contains(dbPath, "mode=memory") {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	writerDSN := buildDSN(dbPath, false)
	readerDSN := buildDSN(dbPath, true)

	writer, err := sql.Open("sqlite", writerDSN)
	if err != nil {
		return nil, fmt.Errorf("open writer db: %w", err)
	}
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)

	if err := writer.PingContext(ctx); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("ping writer db: %w", err)
	}

	if err := runMigrations(ctx, writer); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	if err := setupGoqite(ctx, writer); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("goqite setup: %w", err)
	}

	reader, err := sql.Open("sqlite", readerDSN)
	if err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("open reader db: %w", err)
	}
	reader.SetMaxOpenConns(4)
	reader.SetMaxIdleConns(4)

	if err := reader.PingContext(ctx); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		return nil, fmt.Errorf("ping reader db: %w", err)
	}

	return &DB{
		Writer:         writer,
		Reader:         reader,
		BatchQueue:     goqite.New(goqite.NewOpts{DB: writer, Name: domain.GoqiteBatchQueueName}),
		ApprovalQueue:  goqite.New(goqite.NewOpts{DB: writer, Name: domain.GoqiteApprovalQueueName}),
		DiscoveryQueue: goqite.New(goqite.NewOpts{DB: writer, Name: domain.GoqiteDiscoveryQueue}),
	}, nil
}

// Close closes both reader and writer pools.
func (d *DB) Close() error {
	var errs []error
	if d.Reader != nil {
		errs = append(errs, d.Reader.Close())
	}
	if d.Writer != nil {
		errs = append(errs, d.Writer.Close())
	}
	return errors.Join(errs...)
}

// WithImmediateTx executes fn inside a BEGIN IMMEDIATE SQLite write transaction.
func (d *DB) WithImmediateTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	conn, err := d.Writer.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	tx, err := conn.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "ROLLBACK"); err == nil {
		// Use explicit BEGIN IMMEDIATE directly on the dedicated writer connection.
		if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
			return err
		}
		if err := fn(nil); err != nil {
			_, _ = conn.ExecContext(ctx, "ROLLBACK")
			return err
		}
		_, err = conn.ExecContext(ctx, "COMMIT")
		return err
	}
	_ = tx.Rollback()
	return errors.New("failed to acquire immediate transaction")
}

// BeginImmediateTx starts a standard *sql.Tx with _txlock=immediate semantics via writer pool.
// Since writer pool DSN sets _txlock=immediate and MaxOpenConns(1), BeginTx acquires IMMEDIATE lock.
func (d *DB) BeginImmediateTx(ctx context.Context) (*sql.Tx, error) {
	return d.Writer.BeginTx(ctx, nil)
}

func buildDSN(dbPath string, readOnly bool) string {
	pragmas := "_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)"
	if readOnly {
		return fmt.Sprintf("file:%s?mode=ro&%s", dbPath, pragmas)
	}
	return fmt.Sprintf("file:%s?_txlock=immediate&%s", dbPath, pragmas)
}

func runMigrations(ctx context.Context, db *sql.DB) error {
	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("sqlite3"); err != nil {
		return err
	}
	return goose.UpContext(ctx, db, "migrations")
}

// setupGoqite creates the goqite v0.4.0 SQLite table, trigger, and index idempotently.
func setupGoqite(ctx context.Context, db *sql.DB) error {
	const ddl = `
create table if not exists goqite (
  id text primary key default ('m_' || lower(hex(randomblob(16)))),
  created text not null default (strftime('%Y-%m-%dT%H:%M:%fZ')),
  updated text not null default (strftime('%Y-%m-%dT%H:%M:%fZ')),
  queue text not null,
  body blob not null,
  timeout text not null default (strftime('%Y-%m-%dT%H:%M:%fZ')),
  received integer not null default 0,
  priority integer not null default 0
) strict;

create trigger if not exists goqite_updated_timestamp after update on goqite begin
  update goqite set updated = strftime('%Y-%m-%dT%H:%M:%fZ') where id = old.id;
end;

create index if not exists goqite_queue_priority_created_idx on goqite (queue, priority desc, created);
`
	_, err := db.ExecContext(ctx, ddl)
	return err
}

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "constraint failed: unique")
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullString(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func stringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullFloat(f *float64) sql.NullFloat64 {
	if f == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *f, Valid: true}
}

func floatPtr(nf sql.NullFloat64) *float64 {
	if !nf.Valid {
		return nil
	}
	v := nf.Float64
	return &v
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

func timePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	v := nt.Time.UTC()
	return &v
}
