package repository

import (
	"context"
	"database/sql"
	"time"
)

// fillUserDashboardFocus 补齐用户仪表盘重点卡片的统计：近 24 小时成功数、首字中位数、失败数和平台原因失败数，
// 以及近 dashboardFocusRunwayWindowDays 天扣个人余额的实际费用。口径见 usagestats.UserDashboardFocus。
// 成功、平台原因失败和首字中位数与服务状态（service_status_repo_gotocc.go）同一口径：断流算平台失败，
// 客户端断开和内容审核拦截不计入；错误只取平台或上游原因（含没有可用账号），同一请求已有用量的错误以用量为准，
// 同一请求的多条错误只算一次。订阅和团队钱包的消费不扣个人余额，不算进「还能用几天」。
func (r *usageLogRepository) fillUserDashboardFocus(ctx context.Context, stats *UserDashboardStats, userID int64, now time.Time) error {
	dayAgo := now.Add(-24 * time.Hour)
	windowStart := now.AddDate(0, 0, -dashboardFocusRunwayWindowDays)
	var ttft sql.NullFloat64
	var incomplete int64
	if err := scanSingleRow(ctx, r.sql, `
		WITH counted AS (
			SELECT created_at, actual_cost, billing_type, team_id, first_token_ms, timing_version, first_output_kind,
			       completion_status <> 'client_disconnected' AND COALESCE(request_type, 0) <> 4 AS counted,
			       NOT (completion_status = 'incomplete' OR (completion_status = 'unknown' AND is_complete IS FALSE)) AS ok
			FROM usage_logs
			WHERE user_id = $1 AND created_at >= $3
		)
		SELECT
			COUNT(*) FILTER (WHERE created_at >= $2 AND counted AND ok),
			COUNT(*) FILTER (WHERE created_at >= $2 AND counted AND NOT ok),
			percentile_cont(0.5) WITHIN GROUP (ORDER BY first_token_ms)
				FILTER (WHERE created_at >= $2 AND counted AND ok AND timing_version = 1 AND first_output_kind IS NOT NULL AND first_token_ms IS NOT NULL),
			COALESCE(SUM(actual_cost) FILTER (WHERE billing_type = 0 AND team_id IS NULL), 0)
		FROM counted
	`, []any{userID, dayAgo, windowStart}, &stats.Last24hSuccess, &incomplete, &ttft, &stats.Last7dActualCost); err != nil {
		return err
	}
	if ttft.Valid {
		stats.Last24hTTFTMedianMs = &ttft.Float64
	}
	if err := scanSingleRow(ctx, r.sql, `
		WITH platform_errors AS (
			SELECT DISTINCT ON (k.request_key) e.id
			FROM ops_error_logs e
			CROSS JOIN LATERAL (
				SELECT COALESCE('client:' || NULLIF(e.client_request_id, ''), 'local:' || NULLIF(e.request_id, ''), 'error:' || e.id::text) AS request_key
			) k
			WHERE e.user_id = $1 AND e.created_at >= $2 AND COALESCE(e.status_code, 0) >= 400 AND e.is_count_tokens = FALSE
				AND COALESCE(e.request_type, 0) <> 4 AND e.error_owner IN ('provider', 'platform')
				AND (NOT COALESCE(e.is_business_limited, false) OR e.is_routing_capacity_limited)
				AND NOT EXISTS (
					SELECT 1 FROM usage_logs u
					WHERE u.request_id IN ('client:' || NULLIF(e.client_request_id, ''), 'local:' || NULLIF(e.request_id, ''))
				)
			ORDER BY k.request_key, e.created_at DESC
		)
		SELECT
			(SELECT COUNT(*) FROM ops_error_logs WHERE user_id = $1 AND created_at >= $2 AND COALESCE(status_code, 0) >= 400 AND is_count_tokens = FALSE),
			(SELECT COUNT(*) FROM platform_errors)
	`, []any{userID, dayAgo}, &stats.Last24hFailed, &stats.Last24hPlatformFailed); err != nil {
		return err
	}
	stats.Last24hPlatformFailed += incomplete
	return nil
}
