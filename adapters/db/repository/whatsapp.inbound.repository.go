package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/diagnoxix/adapters/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type whatsappWebhookPayload struct {
	Entry []struct {
		Changes []struct {
			Value struct {
				Messages []whatsappWebhookMessage `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type whatsappWebhookMessage struct {
	ID   string `json:"id"`
	From string `json:"from"`
	Type string `json:"type"`
	Text struct {
		Body string `json:"body"`
	} `json:"text"`
}

func pgUUID(value uuid.UUID) pgtype.UUID {
	if value == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: [16]byte(value), Valid: true}
}

func textValue(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func (repo *Repository) PersistInbound(ctx context.Context, payload []byte, providerMessageID string) (uuid.UUID, bool, error) {
	id, err := repo.database.PersistWhatsAppInbound(ctx, db.PersistWhatsAppInboundParams{
		ProviderMessageID: textValue(providerMessageID),
		Payload:           payload,
	})
	if err == nil {
		parsed, parseErr := uuid.Parse(id)
		return parsed, false, parseErr
	}
	if err == pgx.ErrNoRows {
		return uuid.Nil, true, nil
	}
	return uuid.Nil, false, err
}

func (repo *Repository) ProcessInbound(ctx context.Context, inboxID uuid.UUID) error {
	if err := repo.database.MarkWhatsAppInboundProcessing(ctx, inboxID.String()); err != nil {
		return err
	}

	payloadText, err := repo.database.GetWhatsAppInboundPayload(ctx, inboxID.String())
	if err != nil {
		return repo.failInbound(ctx, inboxID, err)
	}
	payload := []byte(payloadText)

	var webhook whatsappWebhookPayload
	if err := json.Unmarshal(payload, &webhook); err != nil {
		return repo.failInbound(ctx, inboxID, err)
	}

	for _, entry := range webhook.Entry {
		for _, change := range entry.Changes {
			for _, message := range change.Value.Messages {
				if err := repo.processInboundMessage(ctx, inboxID, payload, message); err != nil {
					return err
				}
			}
		}
	}

	if err := repo.database.MarkWhatsAppInboundProcessed(ctx, inboxID.String()); err != nil {
		return err
	}
	return nil
}

func (repo *Repository) processInboundMessage(
	ctx context.Context,
	inboxID uuid.UUID,
	payload []byte,
	message whatsappWebhookMessage,
) error {
	if message.ID == "" || message.From == "" {
		return nil
	}

	messageType := message.Type
	if messageType == "" {
		messageType = "text"
	}

	var userID pgtype.UUID
	userIDString, err := repo.database.GetWhatsAppUserIDByPhone(ctx, textValue(message.From))
	if err == nil {
		parsed, parseErr := uuid.Parse(userIDString)
		if parseErr != nil {
			return repo.failInbound(ctx, inboxID, parseErr)
		}
		userID = pgUUID(parsed)
	} else if err != pgx.ErrNoRows {
		return repo.failInbound(ctx, inboxID, err)
	}

	conversationID, err := repo.database.UpsertWhatsAppConversation(ctx, db.UpsertWhatsAppConversationParams{
		UserID:                 userID,
		ExternalConversationID: message.From,
	})
	if err != nil {
		return repo.failInbound(ctx, inboxID, err)
	}

	if err := repo.database.CreateWhatsAppInboundMessage(ctx, db.CreateWhatsAppInboundMessageParams{
		ConversationID:    conversationID,
		UserID:            userID,
		ProviderMessageID: textValue(message.ID),
		MessageType:       messageType,
		Text:              textValue(message.Text.Body),
		Payload:           payload,
	}); err != nil {
		return repo.failInbound(ctx, inboxID, err)
	}

	return nil
}

func (repo *Repository) failInbound(ctx context.Context, inboxID uuid.UUID, processErr error) error {
	_ = repo.database.MarkWhatsAppInboundFailed(ctx, db.MarkWhatsAppInboundFailedParams{
		ID:    inboxID.String(),
		Error: pgtype.Text{String: fmt.Sprintf("%v", processErr), Valid: true},
	})
	return processErr
}
