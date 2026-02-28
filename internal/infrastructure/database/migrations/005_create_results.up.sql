CREATE TYPE result_status AS ENUM ('draft', 'verified', 'published', 'delivered');

CREATE TABLE results (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id      UUID NOT NULL REFERENCES orders(id),
    client_id     UUID NOT NULL REFERENCES clients(id),
    uploaded_by   UUID NOT NULL REFERENCES admin_users(id),
    file_path     VARCHAR(500) NOT NULL,
    file_checksum VARCHAR(64) NOT NULL,
    verified_by   UUID REFERENCES admin_users(id),
    status        result_status NOT NULL DEFAULT 'draft',
    uploaded_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    verified_at   TIMESTAMPTZ,
    published_at  TIMESTAMPTZ,
    delivered_at  TIMESTAMPTZ
);

CREATE INDEX idx_results_order ON results(order_id);
CREATE INDEX idx_results_client ON results(client_id);
CREATE INDEX idx_results_status ON results(status);
CREATE INDEX idx_results_uploaded_at ON results(uploaded_at DESC);
CREATE UNIQUE INDEX idx_results_checksum ON results(file_checksum);
