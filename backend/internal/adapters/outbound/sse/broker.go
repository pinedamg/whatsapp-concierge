package sse

import (
	"context"
	"net/http"
	"time"

	gosse "github.com/tmaxmax/go-sse"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

const defaultChannel = "events"

// Broker wraps tmaxmax/go-sse (sse.Joe) with replay support and a 25s heartbeat comment.
type Broker struct {
	server    *gosse.Server
	heartbeat time.Duration
	stopCh    chan struct{}
}

var _ ports.EventPublisher = (*Broker)(nil)

func NewBroker() *Broker {
	replayer, _ := gosse.NewValidReplayer(10*time.Minute, true)
	srv := &gosse.Server{
		OnSession: func(_ http.ResponseWriter, _ *http.Request) ([]string, bool) {
			return []string{defaultChannel}, true
		},
		Provider: &gosse.Joe{
			Replayer: replayer,
		},
	}
	b := &Broker{
		server:    srv,
		heartbeat: domain.SSEHeartbeat,
		stopCh:    make(chan struct{}),
	}
	go b.heartbeatLoop()
	return b
}

func (b *Broker) heartbeatLoop() {
	ticker := time.NewTicker(b.heartbeat)
	defer ticker.Stop()
	for {
		select {
		case <-b.stopCh:
			return
		case <-ticker.C:
			msg := &gosse.Message{}
			msg.AppendComment("keepalive")
			_ = b.server.Publish(msg, defaultChannel)
		}
	}
}

// Publish broadcasts a typed SSEEvent to all subscribers.
func (b *Broker) Publish(event domain.SSEEvent) {
	msg := &gosse.Message{
		ID:   gosse.ID(event.ID),
		Type: gosse.Type(event.Type),
	}
	msg.AppendData(event.Data)
	_ = b.server.Publish(msg, defaultChannel)
}

// ServeHTTP serves GET /api/v1/events with proxy-safe SSE headers (X-Accel-Buffering: no).
func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("Cache-Control", "no-cache")
	b.server.ServeHTTP(w, r)
}

// Shutdown cleanly stops the heartbeat loop and SSE provider.
func (b *Broker) Shutdown(ctx context.Context) error {
	select {
	case <-b.stopCh:
	default:
		close(b.stopCh)
	}
	return b.server.Shutdown(ctx)
}
