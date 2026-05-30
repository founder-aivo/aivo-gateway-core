-- AIVO Core Schema: Phase 1 Foundation
-- Organizations table (multi-tenant support, Phase 3)

CREATE TABLE organizations (
    id            VARCHAR(36)  PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name          VARCHAR(255) NOT NULL,
    tier          VARCHAR(20)  NOT NULL DEFAULT 'PERSONAL'
                              CHECK (tier IN ('PERSONAL', 'CORPORATE')),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Developer API keys table (Phase 3 API key management)

CREATE TABLE developer_api_keys (
    id              VARCHAR(36)  PRIMARY KEY DEFAULT gen_random_uuid()::text,
    organization_id VARCHAR(36)  REFERENCES organizations(id),
    key_hash        VARCHAR(64)  NOT NULL UNIQUE,
    key_prefix      VARCHAR(20)  NOT NULL,
    key_type        VARCHAR(10)  NOT NULL
                              CHECK (key_type IN ('PUBLIC', 'SECRET')),
    status          VARCHAR(20)  NOT NULL DEFAULT 'ACTIVE'
                              CHECK (status IN ('ACTIVE', 'REVOKED')),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    revoked_at      TIMESTAMPTZ
);

-- Global topups table (primary transaction ledger)

CREATE TABLE global_topups (
    id                  VARCHAR(36)   PRIMARY KEY DEFAULT gen_random_uuid()::text,
    aivo_tx_id          VARCHAR(50)   NOT NULL UNIQUE,
    external_id         VARCHAR(100)  NOT NULL,
    organization_id     VARCHAR(36)   REFERENCES organizations(id),
    gross_amount_idr    DECIMAL(20,2) NOT NULL,
    aivo_fee_idr        DECIMAL(20,2) NOT NULL,
    net_amount_idr      DECIMAL(20,2) NOT NULL,
    route_type          VARCHAR(10)   NOT NULL
                                   CHECK (route_type IN ('B2C_SWAP', 'B2B_WIDGET')),
    destination_wallet  VARCHAR(50)   NOT NULL,
    chain               VARCHAR(20)   NOT NULL,
    token               VARCHAR(10)   NOT NULL,
    payment_method      VARCHAR(20)   NOT NULL,
    xendit_invoice_id   VARCHAR(100),
    xendit_qr_string    TEXT,
    xendit_va_number    VARCHAR(50),
    xendit_expiry       TIMESTAMPTZ,
    status              VARCHAR(30)   NOT NULL DEFAULT 'PENDING_PAYMENT'
                                   CHECK (status IN ('PENDING_PAYMENT', 'PAID', 'FAILED',
                                                     'ON_CHAIN_EMITTED', 'EXPIRED', 'CANCELLED')),
    dbos_workflow_id    VARCHAR(100),
    tx_hash             VARCHAR(100),
    emitted_amount      DECIMAL(30,12),
    created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    paid_at             TIMESTAMPTZ,
    emitted_at          TIMESTAMPTZ
);

-- Indexes

CREATE INDEX idx_organizations_tier ON organizations(tier);
CREATE INDEX idx_api_key_hash       ON developer_api_keys(key_hash);
CREATE INDEX idx_api_key_org        ON developer_api_keys(organization_id);
CREATE INDEX idx_topups_external_id ON global_topups(external_id);
CREATE INDEX idx_topups_status      ON global_topups(status);
CREATE INDEX idx_topups_created     ON global_topups(created_at DESC);
CREATE INDEX idx_topups_org         ON global_topups(organization_id);
