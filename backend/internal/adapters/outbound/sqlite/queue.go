package sqlite

import (
	"context"
	"time"

	"maragu.dev/goqite"

	"whatsapp-concierge/backend/internal/core/ports"
)

// QueueAdapter adapts goqite queues to ports.JobQueue.
type QueueAdapter struct {
	db *DB
}

var _ ports.JobQueue = (*QueueAdapter)(nil)

func NewQueueAdapter(db *DB) *QueueAdapter {
	return &QueueAdapter{db: db}
}

func (q *QueueAdapter) EnqueueBatch(ctx context.Context, batchID string, delay time.Duration) (string, error) {
	id, err := q.db.BatchQueue.SendAndGetID(ctx, goqite.Message{
		Body:  []byte(batchID),
		Delay: delay,
	})
	return string(id), err
}

func (q *QueueAdapter) EnqueueApprovalExecution(ctx context.Context, approvalID string, delay time.Duration) (string, error) {
	id, err := q.db.ApprovalQueue.SendAndGetID(ctx, goqite.Message{
		Body:  []byte(approvalID),
		Delay: delay,
	})
	return string(id), err
}

func (q *QueueAdapter) EnqueueDiscovery(ctx context.Context, chatID string) (string, error) {
	id, err := q.db.DiscoveryQueue.SendAndGetID(ctx, goqite.Message{
		Body: []byte(chatID),
	})
	return string(id), err
}

func (q *QueueAdapter) DeleteApprovalJob(ctx context.Context, jobID string) error {
	return q.db.ApprovalQueue.Delete(ctx, goqite.ID(jobID))
}

func (q *QueueAdapter) Extend(ctx context.Context, jobID string, duration time.Duration) error {
	if jobID == "" {
		return nil
	}
	return q.db.BatchQueue.Extend(ctx, goqite.ID(jobID), duration)
}
