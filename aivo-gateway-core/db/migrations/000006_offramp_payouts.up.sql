-- Off-ramp fiat payout ledger (crypto confirmed → Xendit disbursement)

CREATE TABLE IF NOT EXISTS offramp_payouts (
    id                  VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    organization_id     VARCHAR(36) NOT NULL REFERENCES organizations(id),
    bank_account_id     VARCHAR(36) NOT NULL REFERENCES registered_bank_accounts(id),
    aivo_payout_id      VARCHAR(50) NOT NULL UNIQUE,
    xendit_disburse_id  VARCHAR(100),
    source_tx_hash      VARCHAR(100) NOT NULL,
    source_chain        VARCHAR(20) NOT NULL,
    source_token        VARCHAR(10) NOT NULL,
    gross_amount_idr    DECIMAL(20,2) NOT NULL,
    aivo_fee_idr        DECIMAL(20,2) NOT NULL,
    net_amount_idr      DECIMAL(20,2) NOT NULL,
    status              VARCHAR(30) NOT NULL DEFAULT 'PENDING_DISBURSE'
        CHECK (status IN ('PENDING_DISBURSE', 'DISBURSING', 'COMPLETED', 'FAILED')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_offramp_org ON offramp_payouts(organization_id);
CREATE INDEX IF NOT EXISTS idx_offramp_status ON offramp_payouts(status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_offramp_source_tx ON offramp_payouts(source_tx_hash);
