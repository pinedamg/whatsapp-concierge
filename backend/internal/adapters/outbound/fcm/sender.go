package fcm

import (
	"context"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"

	"whatsapp-concierge/backend/internal/core/ports"
)

// NoOpSender is used when FCM credentials are not configured (100% optional at startup).
type NoOpSender struct{}

var _ ports.PushGateway = (*NoOpSender)(nil)

func (NoOpSender) IsEnabled() bool                                  { return false }
func (NoOpSender) SendToAll(_ context.Context, _ ports.PushMessage) error { return nil }

// Sender delivers push notifications via Firebase Cloud Messaging and purges invalid tokens.
type Sender struct {
	client *messaging.Client
	tokens ports.FCMTokenRepository
}

var _ ports.PushGateway = (*Sender)(nil)

func NewSender(ctx context.Context, credentialsFile, projectID string, tokens ports.FCMTokenRepository) (ports.PushGateway, error) {
	if credentialsFile == "" {
		return NoOpSender{}, nil
	}
	var cfg *firebase.Config
	if projectID != "" {
		cfg = &firebase.Config{ProjectID: projectID}
	}
	app, err := firebase.NewApp(ctx, cfg, option.WithCredentialsFile(credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("firebase app init: %w", err)
	}
	client, err := app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("firebase messaging init: %w", err)
	}
	return &Sender{client: client, tokens: tokens}, nil
}

func (s *Sender) IsEnabled() bool { return s.client != nil }

func (s *Sender) SendToAll(ctx context.Context, msg ports.PushMessage) error {
	tokens, err := s.tokens.ListAll(ctx)
	if err != nil || len(tokens) == 0 {
		return err
	}
	for _, t := range tokens {
		_, sendErr := s.client.Send(ctx, &messaging.Message{
			Token: t.Token,
			Notification: &messaging.Notification{
				Title: msg.Title,
				Body:  msg.Body,
			},
			Data: msg.Data,
		})
		if sendErr != nil && (messaging.IsUnregistered(sendErr) || messaging.IsInvalidArgument(sendErr)) {
			_ = s.tokens.Delete(ctx, t.Token)
		}
	}
	return nil
}
