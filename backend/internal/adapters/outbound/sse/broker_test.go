package sse_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ssebroker "whatsapp-concierge/backend/internal/adapters/outbound/sse"
	"whatsapp-concierge/backend/internal/core/domain"
)

func TestBrokerDeliversPublishedEvents(t *testing.T) {
	broker := ssebroker.NewBroker()
	ts := httptest.NewServer(broker)
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Accept", "text/event-stream")

	go func() {
		time.Sleep(50 * time.Millisecond)
		broker.Publish(domain.SSEEvent{
			ID:   "evt-1",
			Type: domain.SSEEventApprovalCreated,
			Data: `{"approval_id":"a1","pending_count":1}`,
		})
	}()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connect sse: %v", err)
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("X-Accel-Buffering"); got != "no" {
		t.Fatalf("X-Accel-Buffering = %q, want no", got)
	}

	lineCh := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			lineCh <- scanner.Text()
		}
		close(lineCh)
	}()

	var gotEvent, gotData bool
	for {
		select {
		case <-ctx.Done():
			t.Fatalf("timed out waiting for SSE event (gotEvent=%v gotData=%v)", gotEvent, gotData)
		case line, ok := <-lineCh:
			if !ok {
				t.Fatalf("SSE stream closed early (gotEvent=%v gotData=%v)", gotEvent, gotData)
			}
			if line == "event: "+domain.SSEEventApprovalCreated {
				gotEvent = true
			}
			if strings.Contains(line, `"approval_id":"a1"`) {
				gotData = true
			}
			if gotEvent && gotData {
				cancel()
				_ = broker.Shutdown(context.Background())
				return
			}
		}
	}
}
