-- Ops Monitoring: alert when provider-owned errors are unusually high.
-- The metric excludes 429/529, matching the dashboard upstream error-rate semantics.
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '10min';

INSERT INTO ops_alert_rules (
    name, description, enabled, metric_type, operator, threshold,
    window_minutes, sustained_minutes, severity, notify_email, cooldown_minutes,
    created_at, updated_at
) VALUES (
    '上游报错率过高',
    '当上游错误率（不含 429 / 529）超过 5% 且持续 5 分钟时提醒',
    true, 'upstream_error_rate', '>', 5.0, 5, 5, 'P1', true, 20, NOW(), NOW()
) ON CONFLICT (name) DO NOTHING;
