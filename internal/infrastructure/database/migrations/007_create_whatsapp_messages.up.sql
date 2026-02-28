CREATE TYPE wa_template_type AS ENUM ('verification_optin', 'result_notification', 'download_code');
CREATE TYPE wa_message_status AS ENUM ('queued', 'sent', 'delivered', 'read', 'failed');

CREATE TABLE whatsapp_messages (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    client_id     UUID NOT NULL REFERENCES clients(id),
    result_id     UUID REFERENCES results(id),
    message_sid   VARCHAR(64),
    template_type wa_template_type NOT NULL,
    status        wa_message_status NOT NULL DEFAULT 'queued',
    error_code    VARCHAR(20),
    error_message TEXT,
    sent_at       TIMESTAMPTZ,
    delivered_at  TIMESTAMPTZ,
    read_at       TIMESTAMPTZ,
    cost          DECIMAL(8,5),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wa_messages_client ON whatsapp_messages(client_id);
CREATE INDEX idx_wa_messages_result ON whatsapp_messages(result_id);
CREATE INDEX idx_wa_messages_sid ON whatsapp_messages(message_sid);
CREATE INDEX idx_wa_messages_status ON whatsapp_messages(status);
