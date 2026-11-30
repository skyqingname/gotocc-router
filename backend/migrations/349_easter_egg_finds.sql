-- Console easter egg. One row per user and site-local calendar day; the unique
-- pair keeps a user to one find a day. The reward is added to users.balance in
-- the same transaction that inserts the row, and the site-wide daily limit is
-- counted from found_date.
CREATE TABLE IF NOT EXISTS easter_egg_finds (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    found_date DATE NOT NULL,
    reward DECIMAL(20,8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT easter_egg_finds_user_date_unique UNIQUE (user_id, found_date)
);

CREATE INDEX IF NOT EXISTS idx_easter_egg_finds_found_date ON easter_egg_finds (found_date);

COMMENT ON TABLE easter_egg_finds IS 'Console easter egg finds credited to the user balance';
COMMENT ON COLUMN easter_egg_finds.found_date IS 'Calendar day in the site timezone';
