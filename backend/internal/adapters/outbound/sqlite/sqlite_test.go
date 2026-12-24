package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"whatsapp-concierge/backend/internal/adapters/outbound/sqlite"
	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

func openTestDB(t *testing.T) *sqlite.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := sqlite.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestMigrationsAndTables(t *testing.T) {
	db := openTestDB(t)
	expectedTables := []string{
		"categories", "chats", "rules", "messages_batches", "messages",
		"threads", "thread_messages", "approval_requests", "audit_logs",
		"correction_memory", "app_settings", "fcm_tokens", "goqite",
	}
	for _, tbl := range expectedTables {
		var name string
		err := db.Reader.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, tbl).Scan(&name)
		if err != nil {
			t.Errorf("expected table %s to exist: %v", tbl, err)
		}
	}
}

func TestMessageIdempotency(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)

	catRepo := sqlite.NewCategoryRepo(db)
	chatRepo := sqlite.NewChatRepo(db)
	msgRepo := sqlite.NewMessageRepo(db)

	if err := catRepo.Create(ctx, &domain.Category{ID: "cat-1", Name: "Colegio", AutonomyMode: domain.AutonomyApproval}); err != nil {
		t.Fatalf("create category: %v", err)
	}
	if err := chatRepo.Create(ctx, &domain.Chat{ID: "chat-1", WAHAChatID: "123@g.us", CategoryID: "cat-1", Name: "3ro A", HistoryDays: 7}); err != nil {
		t.Fatalf("create chat: %v", err)
	}

	m := &domain.Message{
		ID:            "msg-1",
		WAHAMessageID: "waha-dup-1",
		ChatID:        "chat-1",
		SenderID:      "sender-1",
		Body:          "Hola mundo",
		Timestamp:     time.Now().UTC(),
	}
	if err := msgRepo.Create(ctx, m); err != nil {
		t.Fatalf("first Create: %v", err)
	}

	m2 := *m
	m2.ID = "msg-2"
	err := msgRepo.Create(ctx, &m2)
	if !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("expected ErrDuplicate, got %v", err)
	}
}

func TestAuditHidesNoiseByDefault(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	auditRepo := sqlite.NewAuditRepo(db)

	if err := auditRepo.Create(ctx, &domain.AuditLog{
		ID: "a-0", TraceID: "t-0", PipelineLevel: domain.PipelineLevel0Heuristic,
		Status: domain.AuditStatusDiscarded, PayloadJSON: `{"body":"ok"}`,
	}); err != nil {
		t.Fatalf("create level 0 audit: %v", err)
	}
	if err := auditRepo.Create(ctx, &domain.AuditLog{
		ID: "a-3", TraceID: "t-3", PipelineLevel: domain.PipelineLevel3LLM,
		Status: domain.AuditStatusPending, PayloadJSON: `{"body":"cumple"}`,
	}); err != nil {
		t.Fatalf("create level 3 audit: %v", err)
	}

	logs, err := auditRepo.List(ctx, ports.AuditFilter{IncludeNoise: false})
	if err != nil {
		t.Fatalf("List default: %v", err)
	}
	if len(logs) != 1 || logs[0].ID != "a-3" {
		t.Fatalf("expected only level 3 log, got %+v", logs)
	}

	allLogs, err := auditRepo.List(ctx, ports.AuditFilter{IncludeNoise: true})
	if err != nil {
		t.Fatalf("List include_noise: %v", err)
	}
	if len(allLogs) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(allLogs))
	}
}
