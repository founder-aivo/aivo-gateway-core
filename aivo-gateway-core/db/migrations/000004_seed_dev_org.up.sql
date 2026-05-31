-- Dev/test organization + API key (hash of pk_aivo_test_devlocal00000000000001)
-- Generate: echo -n 'pk_aivo_test_devlocal00000000000001' | sha256sum

INSERT INTO organizations (id, name, tier, kyc_status, account_type)
VALUES (
    'org_dev_local',
    'AIVO Dev Local',
    'PERSONAL',
    'APPROVED',
    'PERSONAL'
) ON CONFLICT (id) DO UPDATE SET
    kyc_status = EXCLUDED.kyc_status,
    account_type = EXCLUDED.account_type;

INSERT INTO developer_api_keys (id, organization_id, key_hash, key_prefix, key_type, status)
VALUES (
    'key_dev_local',
    'org_dev_local',
    'bb75560251314d7a3129d25efe8f98b5d59b427be197574e33aec5be0b3a826d',
    'pk_aivo_test_dev',
    'PUBLIC',
    'ACTIVE'
) ON CONFLICT (key_hash) DO NOTHING;
