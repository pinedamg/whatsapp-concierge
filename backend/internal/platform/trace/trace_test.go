package trace_test

import (
	"context"
	"testing"

	"whatsapp-concierge/backend/internal/platform/trace"
)

func TestEnsureTraceID(t *testing.T) {
	ctx, id1 := trace.Ensure(context.Background())
	if id1 == "" {
		t.Fatal("expected generated trace id")
	}
	_, id2 := trace.Ensure(ctx)
	if id1 != id2 {
		t.Fatalf("expected preserved trace id: %q != %q", id1, id2)
	}
}
