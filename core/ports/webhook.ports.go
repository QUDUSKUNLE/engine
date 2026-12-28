package ports

import (
	"context"

	"github.com/google/uuid"
)

type WebhookService interface {
	SendMessage(phoneNumber, message string) error
	MetaVerification(token string) bool
	ReceiveMessage(payload []byte) (string, error)
	IntegrationHealth() error
	VerifyToken() string
	VerifySignature(payload []byte, signature string) bool
}

type WhatsAppInboundRepository interface {
	PersistInbound(ctx context.Context, payload []byte, providerMessageID string) (uuid.UUID, bool, error)
	ProcessInbound(ctx context.Context, inboxID uuid.UUID) error
}
