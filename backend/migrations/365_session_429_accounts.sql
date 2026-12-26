-- Keep rejected account IDs for the lifetime of the existing conversation.
ALTER TABLE openai_session_routes
    ADD COLUMN rate_limited_account_ids BIGINT[] NOT NULL DEFAULT '{}';
