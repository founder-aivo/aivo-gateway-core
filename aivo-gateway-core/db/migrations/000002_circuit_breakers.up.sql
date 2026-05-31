-- Circuit breakers per chain (admin emergency halt)

CREATE TABLE IF NOT EXISTS circuit_breakers (
    id          VARCHAR(36)  PRIMARY KEY,
    chain       VARCHAR(20)  NOT NULL UNIQUE,
    halt_state  BOOLEAN      NOT NULL DEFAULT FALSE,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

INSERT INTO circuit_breakers (id, chain, halt_state) VALUES
    ('cb-base',    'base',    FALSE),
    ('cb-solana',  'solana',  FALSE),
    ('cb-polygon', 'polygon', FALSE)
ON CONFLICT (chain) DO NOTHING;
