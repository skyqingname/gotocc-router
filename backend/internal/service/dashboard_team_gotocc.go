package service

import (
	"context"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/usagestats"
)

// TeamDashboardReader 按团队查用量明细；全站仪表盘缓存和预聚合没有团队维度。
type TeamDashboardReader interface {
	GetTeamDashboardStats(context.Context, time.Time, time.Time, usagestats.UsageLogFilters) (*usagestats.DashboardStats, error)
	GetUserSpendingRankingFiltered(context.Context, time.Time, time.Time, int, usagestats.UsageLogFilters) (*usagestats.UserSpendingRankingResponse, error)
	GetUserUsageTrendFiltered(context.Context, time.Time, time.Time, string, int, string, usagestats.UsageLogFilters) ([]usagestats.UserUsageTrendPoint, error)
	GetAPIKeyUsageTrendFiltered(context.Context, time.Time, time.Time, string, int, usagestats.UsageLogFilters) ([]usagestats.APIKeyUsageTrendPoint, error)
}

func (s *DashboardService) FilteredDashboardStats(ctx context.Context, start, end time.Time, f usagestats.UsageLogFilters) (*usagestats.DashboardStats, error) {
	if f.TeamID == 0 {
		return s.GetDashboardStats(ctx)
	}
	return s.usageRepo.(TeamDashboardReader).GetTeamDashboardStats(ctx, start, end, f)
}

func (s *DashboardService) FilteredUserRanking(ctx context.Context, start, end time.Time, limit int, f usagestats.UsageLogFilters) (*usagestats.UserSpendingRankingResponse, error) {
	if f.TeamID == 0 {
		return s.GetUserSpendingRanking(ctx, start, end, limit)
	}
	return s.usageRepo.(TeamDashboardReader).GetUserSpendingRankingFiltered(ctx, start, end, limit, f)
}

func (s *DashboardService) FilteredUserTrend(ctx context.Context, start, end time.Time, g string, limit int, metric string, f usagestats.UsageLogFilters) ([]usagestats.UserUsageTrendPoint, error) {
	if f.TeamID == 0 {
		return s.GetUserUsageTrend(ctx, start, end, g, limit, metric)
	}
	return s.usageRepo.(TeamDashboardReader).GetUserUsageTrendFiltered(ctx, start, end, g, limit, metric, f)
}

func (s *DashboardService) FilteredAPIKeyTrend(ctx context.Context, start, end time.Time, g string, limit int, f usagestats.UsageLogFilters) ([]usagestats.APIKeyUsageTrendPoint, error) {
	if f.TeamID == 0 {
		return s.GetAPIKeyUsageTrend(ctx, start, end, g, limit)
	}
	return s.usageRepo.(TeamDashboardReader).GetAPIKeyUsageTrendFiltered(ctx, start, end, g, limit, f)
}
