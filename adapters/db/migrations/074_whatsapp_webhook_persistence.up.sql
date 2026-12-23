CREATE TABLE IF NOT EXISTS whatsapp_inbound_inbox (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider VARCHAR(32) NOT NULL DEFAULT 'meta',
    provider_message_id TEXT,
    payload JSONB NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'received'
        CHECK (status IN ('received', 'processing', 'processed', 'failed')),
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    error TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_whatsapp_inbound_inbox_provider_message_id
    ON whatsapp_inbound_inbox (provider_message_id)
    WHERE provider_message_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS whatsapp_conversations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    channel VARCHAR(32) NOT NULL DEFAULT 'whatsapp',
    external_conversation_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (channel, external_conversation_id)
);

CREATE INDEX IF NOT EXISTS idx_whatsapp_conversations_user_id
    ON whatsapp_conversations (user_id);

CREATE TABLE IF NOT EXISTS whatsapp_messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    conversation_id UUID NOT NULL REFERENCES whatsapp_conversations(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    direction VARCHAR(16) NOT NULL CHECK (direction IN ('inbound', 'outbound')),
    provider_message_id TEXT,
    message_type VARCHAR(32) NOT NULL DEFAULT 'text',
    text TEXT,
    payload JSONB,
    status VARCHAR(32) NOT NULL DEFAULT 'received',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_whatsapp_messages_provider_message_id
    ON whatsapp_messages (provider_message_id)
    WHERE provider_message_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_whatsapp_messages_conversation_id
    ON whatsapp_messages (conversation_id);
