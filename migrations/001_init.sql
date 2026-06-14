CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS order_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    marketplace TEXT NOT NULL,
    external_order_id TEXT NOT NULL,
    crm_order_id TEXT NOT NULL,
    status TEXT NOT NULL,
    actor TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (marketplace, external_order_id)
);

CREATE TABLE IF NOT EXISTS sync_states (
    marketplace TEXT NOT NULL,
    external_order_id TEXT NOT NULL,
    crm_order_id TEXT,
    status TEXT NOT NULL,
    normalized_error_code TEXT,
    normalized_error_message TEXT,
    raw_error TEXT,
    actor TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (marketplace, external_order_id)
);

CREATE INDEX IF NOT EXISTS sync_states_status_idx ON sync_states (status);
