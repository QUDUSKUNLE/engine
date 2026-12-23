-- name: PersistWhatsAppInbound :one
INSERT INTO whatsapp_inbound_inbox (provider, provider_message_id, payload)
VALUES ('meta', sqlc.narg('provider_message_id'), sqlc.arg('payload')::jsonb)
ON CONFLICT (provider_message_id) WHERE provider_message_id IS NOT NULL
DO NOTHING
RETURNING id;

-- name: MarkWhatsAppInboundProcessing :exec
UPDATE whatsapp_inbound_inbox
SET status = 'processing', error = NULL
WHERE id = sqlc.arg('id');

-- name: GetWhatsAppInboundPayload :one
SELECT payload::text
FROM whatsapp_inbound_inbox
WHERE id = sqlc.arg('id');

-- name: GetWhatsAppUserIDByPhone :one
SELECT id
FROM users
WHERE phone_number = sqlc.arg('phone_number')
LIMIT 1;

-- name: UpsertWhatsAppConversation :one
INSERT INTO whatsapp_conversations (user_id, channel, external_conversation_id)
VALUES (sqlc.narg('user_id'), 'whatsapp', sqlc.arg('external_conversation_id'))
ON CONFLICT (channel, external_conversation_id)
DO UPDATE SET
    user_id = COALESCE(EXCLUDED.user_id, whatsapp_conversations.user_id),
    updated_at = NOW()
RETURNING id;

-- name: CreateWhatsAppInboundMessage :exec
INSERT INTO whatsapp_messages (
    conversation_id, user_id, direction, provider_message_id,
    message_type, text, payload, status
)
VALUES (
    sqlc.arg('conversation_id'), sqlc.narg('user_id'), 'inbound',
    sqlc.arg('provider_message_id'), sqlc.arg('message_type'),
    sqlc.narg('text'), sqlc.arg('payload')::jsonb, 'received'
)
ON CONFLICT (provider_message_id) WHERE provider_message_id IS NOT NULL
DO NOTHING;

-- name: MarkWhatsAppInboundProcessed :exec
UPDATE whatsapp_inbound_inbox
SET status = 'processed', processed_at = NOW(), error = NULL
WHERE id = sqlc.arg('id');

-- name: MarkWhatsAppInboundFailed :exec
UPDATE whatsapp_inbound_inbox
SET status = 'failed', error = sqlc.narg('error')
WHERE id = sqlc.arg('id');