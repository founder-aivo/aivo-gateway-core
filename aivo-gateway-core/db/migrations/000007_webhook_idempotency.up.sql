-- Idempotent Xendit webhook processing

CREATE TABLE IF NOT EXISTS processed_webhooks (
    id              VARCHAR(100) PRIMARY KEY,
    external_id     VARCHAR(100) NOT NULL,
    event_status    VARCHAR(30) NOT NULL,
    processed_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_webhooks_external ON processed_webhooks(external_id);
