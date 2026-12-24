package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// IncomingMessage carries a normalized webhook message into BatchWorker.
type IncomingMessage struct {
	ID                 string
	WAHAMessageID      string
	WAHAChatID         string
	SenderID           string
	SenderName         string
	Body               string
	HasImage           bool
	MediaURL           string
	IsFromMe           bool
	IsHistory          bool
	IsReconnectBacklog bool
	Timestamp          time.Time
	TraceID            string
}

// BatchIngestResult reports what happened to an incoming message.
type BatchIngestResult struct {
	Accepted bool
	Noise    bool
	Queued   bool
	BatchID  string
}

// BatchWorker groups incoming non-noise messages per chat and enqueues goqite jobs.
type BatchWorker struct {
	chats    ports.ChatRepository
	batches  ports.BatchRepository
	messages ports.MessageRepository
	audits   ports.AuditRepository
	queue    ports.JobQueue
	filter   *HeuristicFilter
	waha     ports.WhatsAppGateway
	ocr      ports.OCRGateway
	newID    func() string
	now      func() time.Time
}

// SetMediaOCR configures optional Level 1 OCR extraction for incoming images.
func (w *BatchWorker) SetMediaOCR(waha ports.WhatsAppGateway, ocr ports.OCRGateway) {
	w.waha = waha
	w.ocr = ocr
}

func NewBatchWorker(
	chats ports.ChatRepository,
	batches ports.BatchRepository,
	messages ports.MessageRepository,
	audits ports.AuditRepository,
	queue ports.JobQueue,
	filter *HeuristicFilter,
	newID func() string,
) *BatchWorker {
	return &BatchWorker{
		chats:    chats,
		batches:  batches,
		messages: messages,
		audits:   audits,
		queue:    queue,
		filter:   filter,
		newID:    newID,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// Ingest processes an incoming WhatsApp message through Level 0 and attaches it to an open batch.
func (w *BatchWorker) Ingest(ctx context.Context, in IncomingMessage) (BatchIngestResult, error) {
	chat, err := w.chats.GetByWAHAChatID(ctx, in.WAHAChatID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return BatchIngestResult{Accepted: false}, nil
		}
		return BatchIngestResult{}, err
	}

	// Idempotency check before creating batch or noise audit.
	if _, err := w.messages.GetByWAHAMessageID(ctx, in.WAHAMessageID); err == nil {
		return BatchIngestResult{Accepted: false}, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return BatchIngestResult{}, err
	}

	if w.filter.IsNoise(in.Body, in.HasImage, chat.CustomNoise) {
		payload, _ := json.Marshal(map[string]any{
			"waha_message_id": in.WAHAMessageID,
			"body":            in.Body,
			"has_image":       in.HasImage,
		})
		msgID := in.ID
		if msgID == "" {
			msgID = w.newID()
		}
		_ = w.audits.Create(ctx, &domain.AuditLog{
			ID:            w.newID(),
			TraceID:       in.TraceID,
			ChatID:        &chat.ID,
			PipelineLevel: domain.PipelineLevel0Heuristic,
			Status:        domain.AuditStatusDiscarded,
			PayloadJSON:   string(payload),
			CreatedAt:     w.now(),
		})
		// Persist message without batch so duplicates are still ignored cleanly.
		_ = w.messages.Create(ctx, &domain.Message{
			ID:            msgID,
			WAHAMessageID: in.WAHAMessageID,
			ChatID:        chat.ID,
			SenderID:      in.SenderID,
			SenderName:    in.SenderName,
			Body:          in.Body,
			HasImage:      in.HasImage,
			IsFromMe:      in.IsFromMe,
			IsHistory:     in.IsHistory,
			Timestamp:     nonZeroTime(in.Timestamp, w.now()),
			CreatedAt:     w.now(),
		})
		return BatchIngestResult{Accepted: true, Noise: true}, nil
	}

	// Level 1 OCR: extract text from attached images before Level 2/3.
	ocrText := ""
	if in.HasImage && in.MediaURL != "" && w.waha != nil && w.ocr != nil {
		if data, mime, dlErr := w.waha.DownloadMedia(ctx, in.MediaURL); dlErr == nil && len(data) > 0 {
			if extracted, ocrErr := w.ocr.ExtractText(ctx, data, mime); ocrErr == nil {
				ocrText = strings.TrimSpace(extracted)
			}
		}
		if ocrText == "" && strings.TrimSpace(in.Body) == "" {
			payload, _ := json.Marshal(map[string]any{
				"waha_message_id": in.WAHAMessageID,
				"has_image":       true,
				"reason":          "ocr_empty",
			})
			msgID := in.ID
			if msgID == "" {
				msgID = w.newID()
			}
			_ = w.audits.Create(ctx, &domain.AuditLog{
				ID:            w.newID(),
				TraceID:       in.TraceID,
				ChatID:        &chat.ID,
				PipelineLevel: domain.PipelineLevel1OCR,
				Status:        domain.AuditStatusDiscarded,
				PayloadJSON:   string(payload),
				CreatedAt:     w.now(),
			})
			_ = w.messages.Create(ctx, &domain.Message{
				ID:            msgID,
				WAHAMessageID: in.WAHAMessageID,
				ChatID:        chat.ID,
				SenderID:      in.SenderID,
				SenderName:    in.SenderName,
				Body:          in.Body,
				HasImage:      in.HasImage,
				IsFromMe:      in.IsFromMe,
				IsHistory:     in.IsHistory,
				Timestamp:     nonZeroTime(in.Timestamp, w.now()),
				CreatedAt:     w.now(),
			})
			return BatchIngestResult{Accepted: true, Noise: true}, nil
		}
	}

	batch, err := w.batches.GetOpenByChat(ctx, chat.ID)
	createdBatch := false
	if errors.Is(err, domain.ErrNotFound) {
		batch = &domain.MessageBatch{
			ID:                 w.newID(),
			ChatID:             chat.ID,
			Status:             domain.BatchStatusOpen,
			IsHistory:          in.IsHistory,
			IsReconnectBacklog: in.IsReconnectBacklog,
			CharCount:          0,
			CreatedAt:          w.now(),
		}
		if err := w.batches.Create(ctx, batch); err != nil {
			return BatchIngestResult{}, err
		}
		createdBatch = true
	} else if err != nil {
		return BatchIngestResult{}, err
	}

	if in.IsHistory {
		batch.IsHistory = true
	}
	if in.IsReconnectBacklog {
		batch.IsReconnectBacklog = true
	}

	msgID := in.ID
	if msgID == "" {
		msgID = w.newID()
	}
	msg := &domain.Message{
		ID:            msgID,
		WAHAMessageID: in.WAHAMessageID,
		ChatID:        chat.ID,
		BatchID:       &batch.ID,
		SenderID:      in.SenderID,
		SenderName:    in.SenderName,
		Body:          in.Body,
		HasImage:      in.HasImage,
		OCRText:       ocrText,
		IsFromMe:      in.IsFromMe,
		IsHistory:     in.IsHistory,
		Timestamp:     nonZeroTime(in.Timestamp, w.now()),
		CreatedAt:     w.now(),
	}
	if err := w.messages.Create(ctx, msg); err != nil {
		if errors.Is(err, domain.ErrDuplicate) {
			return BatchIngestResult{Accepted: false}, nil
		}
		return BatchIngestResult{}, err
	}

	batch.CharCount += len([]rune(in.Body))
	if err := w.batches.Update(ctx, batch); err != nil {
		return BatchIngestResult{}, err
	}

	msgs, err := w.messages.ListByBatch(ctx, batch.ID)
	if err != nil {
		return BatchIngestResult{}, err
	}

	shouldFlushNow := batch.CharCount >= domain.BatchMaxChars || len(msgs) >= domain.BatchMaxMessages
	if shouldFlushNow {
		if err := w.batches.CloseAndQueue(ctx, batch.ID, w.now()); err != nil {
			return BatchIngestResult{}, err
		}
		if _, err := w.queue.EnqueueBatch(ctx, batch.ID, 0); err != nil {
			return BatchIngestResult{}, err
		}
		return BatchIngestResult{Accepted: true, Queued: true, BatchID: batch.ID}, nil
	}

	if createdBatch {
		if _, err := w.queue.EnqueueBatch(ctx, batch.ID, domain.BatchInactivityWindow); err != nil {
			return BatchIngestResult{}, err
		}
	}
	return BatchIngestResult{Accepted: true, Queued: false, BatchID: batch.ID}, nil
}

func nonZeroTime(t, fallback time.Time) time.Time {
	if t.IsZero() {
		return fallback
	}
	return t.UTC()
}
