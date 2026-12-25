package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/service"
)

var _ service.TeamDashboardReader = (*usageLogRepository)(nil)

// 团队趋势和团队看板按请求时区分桶。其他调用沿用数据库连接的时区。
func usageTrendTimestamp(column string, teamID int64, start time.Time, args []any) (string, []any) {
	if teamID == 0 {
		return column, args
	}
	return fmt.Sprintf("%s AT TIME ZONE $%d", column, len(args)+1), append(args, start.Location().String())
}

// GetTeamDashboardStats 只统计指定范围内该团队的请求；今日和最近窗口也受同一筛选限制。
func (r *usageLogRepository) GetTeamDashboardStats(ctx context.Context, start, end time.Time, f UsageLogFilters) (*DashboardStats, error) {
	where, args := usageLogRangeWhere(f, start, end)
	now := time.Now().In(start.Location())
	args = append(args, time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()))
	today := fmt.Sprintf("$%d", len(args))
	const sums = `COUNT(*),COALESCE(SUM(input_tokens),0),COALESCE(SUM(output_tokens),0),COALESCE(SUM(cache_creation_tokens),0),COALESCE(SUM(cache_read_tokens),0),COALESCE(SUM(total_cost),0),COALESCE(SUM(actual_cost),0),COALESCE(SUM(COALESCE(account_stats_cost,total_cost)*COALESCE(account_rate_multiplier,1)),0)`
	var s DashboardStats
	err := scanSingleRow(ctx, r.sql, `WITH scoped AS (
 SELECT user_id,api_key_id,account_id,created_at,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,total_cost,actual_cost,account_stats_cost,account_rate_multiplier,duration_ms
 FROM usage_logs `+where+`), totals AS (
 SELECT `+sums+`,COALESCE(AVG(duration_ms),0),COUNT(DISTINCT user_id),COUNT(DISTINCT api_key_id),COUNT(DISTINCT account_id) FROM scoped
 ), daily AS (
 SELECT `+sums+`,COUNT(DISTINCT user_id),COUNT(DISTINCT api_key_id),COUNT(DISTINCT user_id) FILTER (WHERE created_at>=date_trunc('hour',now())),
 COUNT(*) FILTER (WHERE created_at>=now()-interval '5 minutes') / 5,
 COALESCE(SUM(input_tokens+output_tokens+cache_creation_tokens+cache_read_tokens) FILTER (WHERE created_at>=now()-interval '5 minutes'),0) / 5
 FROM scoped WHERE created_at>=`+today+`)
 SELECT * FROM totals CROSS JOIN daily`, args,
		&s.TotalRequests, &s.TotalInputTokens, &s.TotalOutputTokens, &s.TotalCacheCreationTokens, &s.TotalCacheReadTokens, &s.TotalCost, &s.TotalActualCost, &s.TotalAccountCost, &s.AverageDurationMs, &s.TotalUsers, &s.TotalAPIKeys, &s.TotalAccounts,
		&s.TodayRequests, &s.TodayInputTokens, &s.TodayOutputTokens, &s.TodayCacheCreationTokens, &s.TodayCacheReadTokens, &s.TodayCost, &s.TodayActualCost, &s.TodayAccountCost, &s.ActiveUsers, &s.ActiveAPIKeys, &s.HourlyActiveUsers, &s.Rpm, &s.Tpm)
	s.TotalTokens = s.TotalInputTokens + s.TotalOutputTokens + s.TotalCacheCreationTokens + s.TotalCacheReadTokens
	s.TodayTokens = s.TodayInputTokens + s.TodayOutputTokens + s.TodayCacheCreationTokens + s.TodayCacheReadTokens
	return &s, err
}
