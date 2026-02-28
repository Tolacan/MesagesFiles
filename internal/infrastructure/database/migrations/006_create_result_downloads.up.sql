CREATE TABLE result_downloads (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    result_id               UUID NOT NULL REFERENCES results(id),
    client_id               UUID NOT NULL REFERENCES clients(id),
    download_token          UUID NOT NULL UNIQUE DEFAULT uuid_generate_v4(),
    verification_code_hash  VARCHAR(64),
    code_expires_at         TIMESTAMPTZ,
    attempts                SMALLINT NOT NULL DEFAULT 0,
    max_attempts            SMALLINT NOT NULL DEFAULT 3,
    expires_at              TIMESTAMPTZ NOT NULL,
    downloaded_at           TIMESTAMPTZ,
    ip_address              INET,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_downloads_token ON result_downloads(download_token);
CREATE INDEX idx_downloads_result ON result_downloads(result_id);
CREATE INDEX idx_downloads_expires ON result_downloads(expires_at);
