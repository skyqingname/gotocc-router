-- API Key quota-triggered RPM queue settings
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS quota_rpm_enabled boolean NOT NULL DEFAULT false;
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS quota_rpm_threshold decimal(20,8) NOT NULL DEFAULT 0;
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS quota_rpm_limit integer NOT NULL DEFAULT 0;
COMMENT ON COLUMN api_keys.quota_rpm_enabled IS 'Queue requests after quota exceeds threshold';
COMMENT ON COLUMN api_keys.quota_rpm_threshold IS 'Quota threshold in USD for queue activation';
COMMENT ON COLUMN api_keys.quota_rpm_limit IS 'Requests per minute after threshold, 0 means unlimited';
