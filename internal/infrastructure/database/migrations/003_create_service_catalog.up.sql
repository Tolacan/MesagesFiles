CREATE TABLE service_catalog (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name             VARCHAR(200) NOT NULL,
    description      TEXT,
    category         VARCHAR(100) NOT NULL,
    sample_type      VARCHAR(100) NOT NULL,
    turnaround_hours INTEGER NOT NULL DEFAULT 24,
    price            DECIMAL(10,2) NOT NULL,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_catalog_category ON service_catalog(category);
CREATE INDEX idx_catalog_active ON service_catalog(is_active);
