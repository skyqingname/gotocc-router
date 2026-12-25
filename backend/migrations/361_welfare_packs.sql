CREATE TABLE welfare_packs (
    id BIGSERIAL PRIMARY KEY,
    issue_no BIGINT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    total_count INTEGER NOT NULL CHECK (total_count > 0),
    double_chance INTEGER NOT NULL CHECK (double_chance BETWEEN 0 AND 100),
    require_recharge BOOLEAN NOT NULL DEFAULT TRUE,
    opens_at TIMESTAMPTZ NOT NULL,
    closes_at TIMESTAMPTZ NOT NULL CHECK (closes_at > opens_at),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    EXCLUDE USING gist (tstzrange(opens_at, closes_at, '[)') WITH &&)
);

CREATE TABLE welfare_claims (
    id BIGSERIAL PRIMARY KEY,
    pack_id BIGINT NOT NULL REFERENCES welfare_packs(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    doubled BOOLEAN NOT NULL,
    claimed_at TIMESTAMPTZ NOT NULL,
    UNIQUE (pack_id, user_id)
);

CREATE TABLE welfare_claim_codes (
    claim_id BIGINT NOT NULL REFERENCES welfare_claims(id),
    redeem_code_id BIGINT PRIMARY KEY REFERENCES redeem_codes(id)
);
CREATE INDEX idx_welfare_claim_codes_claim ON welfare_claim_codes (claim_id);
