CREATE TABLE annual_report_snapshots (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    year INT NOT NULL,
    payload_json JSONB NOT NULL,
    data_through TIMESTAMPTZ NOT NULL,
    first_viewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_viewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    view_count INT NOT NULL DEFAULT 1,
    generated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, year)
);
CREATE INDEX annual_report_snapshots_year_idx ON annual_report_snapshots (year);

CREATE TABLE annual_report_egg_claims (
    id BIGSERIAL PRIMARY KEY,
    year INT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id),
    reward_amount NUMERIC(20,8) NOT NULL,
    doubled BOOLEAN NOT NULL,
    claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (year, user_id)
);
CREATE INDEX annual_report_claims_user_idx ON annual_report_egg_claims (user_id, claimed_at DESC);
