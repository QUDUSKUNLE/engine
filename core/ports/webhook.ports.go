package ports

import (
	"context"

	"github.com/google/uuid"
)

type WebhookService interface {
	SendMessage(phoneNumber, message string) error
	SendInteractiveReply(phoneNumber string, reply WhatsAppInteractiveReply) error
	MetaVerification(token string) bool
	ReceiveMessage(payload []byte) (string, error)
	IntegrationHealth() error
	VerifyToken() string
	VerifySignature(payload []byte, signature string) bool
}

type WhatsAppInteractiveButton struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type WhatsAppInteractiveReply struct {
	Header  string                      `json:"header,omitempty"`
	Body    string                      `json:"body"`
	Footer  string                      `json:"footer,omitempty"`
	Buttons []WhatsAppInteractiveButton `json:"buttons"`
}

type WhatsAppInboundRepository interface {
	PersistInbound(ctx context.Context, payload []byte, providerMessageID string) (uuid.UUID, bool, error)
	ProcessInbound(ctx context.Context, inboxID uuid.UUID) error
}
