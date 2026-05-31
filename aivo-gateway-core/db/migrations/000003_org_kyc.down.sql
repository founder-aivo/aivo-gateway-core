ALTER TABLE organizations
    DROP COLUMN IF EXISTS account_type,
    DROP COLUMN IF EXISTS kyc_status;
