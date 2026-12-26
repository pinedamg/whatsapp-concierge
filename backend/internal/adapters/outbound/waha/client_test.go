package waha

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
)

func TestSendTextHumanSequenceAndReplyTo(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	var lastSendBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.URL.Path)
		if r.URL.Path == "/api/sendText" {
			_ = json.NewDecoder(r.Body).Decode(&lastSendBody)
		}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "secret")
	c.sleepFn = func(context.Context, time.Duration) error { return nil }

	err := c.SendText(context.Background(), "default", "123@g.us", "Hola! Confirmo.", "true_123@g.us_ABC")
	if err != nil {
		t.Fatalf("SendText failed: %v", err)
	}

	want := []string{"/api/sendSeen", "/api/startTyping", "/api/stopTyping", "/api/sendText"}
	if !slices.Equal(calls, want) {
		t.Fatalf("sequence mismatch: got %v, want %v", calls, want)
	}
	if lastSendBody["reply_to"] != "true_123@g.us_ABC" {
		t.Fatalf("expected reply_to to be propagated, got %v", lastSendBody["reply_to"])
	}
}

func TestSendTextRateLimitPerChat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "secret")
	c.sleepFn = func(context.Context, time.Duration) error { return nil }

	base := time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC)
	current := base
	c.nowFn = func() time.Time { return current }

	// First send succeeds.
	if err := c.SendText(context.Background(), "default", "padel@g.us", "uno", ""); err != nil {
		t.Fatalf("first send failed: %v", err)
	}
	// Immediate second send fails due to min cooldown.
	if err := c.SendText(context.Background(), "default", "padel@g.us", "dos", ""); !errors.Is(err, domain.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited on immediate resend, got %v", err)
	}

	// Sends 2, 3, 4 succeed after cooldown.
	for i := 0; i < 3; i++ {
		current = current.Add(1 * time.Minute)
		if err := c.SendText(context.Background(), "default", "padel@g.us", "msg", ""); err != nil {
			t.Fatalf("send %d failed: %v", i+2, err)
		}
	}

	// 5th send within rolling hour fails.
	current = current.Add(1 * time.Minute)
	if err := c.SendText(context.Background(), "default", "padel@g.us", "cinco", ""); !errors.Is(err, domain.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited on 5th message in hour, got %v", err)
	}

	// After rolling hour expires, sending succeeds again.
	current = base.Add(61 * time.Minute)
	if err := c.SendText(context.Background(), "default", "padel@g.us", "despues", ""); err != nil {
		t.Fatalf("send after window expired failed: %v", err)
	}
}
