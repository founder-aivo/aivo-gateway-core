-- Registered bank accounts for B2B off-ramp (fiat disbursement)

CREATE TABLE IF NOT EXISTS registered_bank_accounts (
    id               VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    organization_id  VARCHAR(36) NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    bank_code        VARCHAR(20) NOT NULL,
    account_number   VARCHAR(30) NOT NULL,
    account_name     VARCHAR(100) NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, bank_code, account_number)
);

CREATE INDEX IF NOT EXISTS idx_bank_accounts_org ON registered_bank_accounts(organization_id);
