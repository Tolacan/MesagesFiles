CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE client_status AS ENUM ('pending', 'verified', 'suspended');

CREATE TABLE clients (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name               VARCHAR(200) NOT NULL,
    phone_number_encrypted  BYTEA NOT NULL,
    phone_number_hash       VARCHAR(64) NOT NULL UNIQUE,
    date_of_birth           DATE NOT NULL,
    government_id_encrypted BYTEA,
    email                   VARCHAR(254),
    whatsapp_verified       BOOLEAN NOT NULL DEFAULT FALSE,
    whatsapp_opted_in_at    TIMESTAMPTZ,
    status                  client_status NOT NULL DEFAULT 'pending',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_clients_phone_hash ON clients(phone_number_hash);
CREATE INDEX idx_clients_status ON clients(status);
CREATE INDEX idx_clients_created_at ON clients(created_at DESC);
