-- A shared code funds each recipient once. Existing single-use codes are
-- still claimed by the conditional update of redeem_codes.status.
CREATE UNIQUE INDEX idx_group_balance_grants_code_user
    ON group_balance_grants (source_redeem_code_id, user_id)
    WHERE source_redeem_code_id IS NOT NULL;

DROP INDEX idx_group_balance_grants_source_redeem_code;
