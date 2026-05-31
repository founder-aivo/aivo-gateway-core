-- Organization KYC fields (blueprint-aligned fee tiers)

ALTER TABLE organizations
    ADD COLUMN IF NOT EXISTS kyc_status VARCHAR(20) NOT NULL DEFAULT 'UNVERIFIED'
        CHECK (kyc_status IN ('UNVERIFIED', 'PENDING_REVIEW', 'APPROVED', 'REJECTED')),
    ADD COLUMN IF NOT EXISTS account_type VARCHAR(20) NOT NULL DEFAULT 'PERSONAL'
        CHECK (account_type IN ('PERSONAL', 'INSTITUTION'));

CREATE INDEX IF NOT EXISTS idx_organizations_kyc ON organizations(kyc_status);
