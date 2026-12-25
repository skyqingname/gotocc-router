package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/usagestats"
)

var (
	dashboardTrendCache        = newSnapshotCache(30 * time.Second)
	dashboardModelStatsCache   = newSnapshotCache(30 * time.Second)
	dashboardGroupStatsCache   = newSnapshotCache(30 * time.Second)
	dashboardUsersTrendCache   = newSnapshotCache(30 * time.Second)
	dashboardAPIKeysTrendCache = newSnapshotCache(30 * time.Second)
)

// 缓存键和实际查询共用完整的筛选结构，避免漏掉团队或其他明细维度。
type dashboardQueryKey struct {
	StartTime   time.Time
	EndTime     time.Time
	Granularity string
	Timezone    string
	ModelSource string
	Filters     usagestats.UsageLogFilters
	Limit       int
	Metric      string
}

func cacheStatusValue(hit bool) string {
	if hit {
		return "hit"
	}
	return "miss"
}

func mustMarshalDashboardCacheKey(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(raw)
}

func snapshotPayloadAs[T any](payload any) (T, error) {
	typed, ok := payload.(T)
	if !ok {
		var zero T
		return zero, fmt.Errorf("unexpected cache payload type %T", payload)
	}
	return typed, nil
}

func (h *DashboardHandler) getUsageTrendCached(ctx context.Context, start, end time.Time, filters usagestats.UsageLogFilters, granularity string) ([]usagestats.TrendDataPoint, bool, error) {
	key := mustMarshalDashboardCacheKey(dashboardQueryKey{StartTime: start, EndTime: end, Filters: filters, Granularity: granularity, Timezone: start.Location().String()})
	entry, hit, err := dashboardTrendCache.GetOrLoad(key, func() (any, error) {
		return h.dashboardService.GetUsageTrendWithUsageFilters(ctx, start, end, granularity, filters)
	})
	if err != nil {
		return nil, hit, err
	}
	data, err := snapshotPayloadAs[[]usagestats.TrendDataPoint](entry.Payload)
	return data, hit, err
}

func (h *DashboardHandler) getModelStatsCached(ctx context.Context, start, end time.Time, filters usagestats.UsageLogFilters, modelSource string) ([]usagestats.ModelStat, bool, error) {
	key := mustMarshalDashboardCacheKey(dashboardQueryKey{StartTime: start, EndTime: end, Filters: filters, ModelSource: modelSource})
	entry, hit, err := dashboardModelStatsCache.GetOrLoad(key, func() (any, error) {
		return h.dashboardService.GetModelStatsWithUsageFiltersBySource(ctx, start, end, filters, modelSource)
	})
	if err != nil {
		return nil, hit, err
	}
	data, err := snapshotPayloadAs[[]usagestats.ModelStat](entry.Payload)
	return data, hit, err
}

func (h *DashboardHandler) getGroupStatsCached(ctx context.Context, start, end time.Time, filters usagestats.UsageLogFilters) ([]usagestats.GroupStat, bool, error) {
	key := mustMarshalDashboardCacheKey(dashboardQueryKey{StartTime: start, EndTime: end, Filters: filters})
	entry, hit, err := dashboardGroupStatsCache.GetOrLoad(key, func() (any, error) {
		return h.dashboardService.GetGroupStatsWithUsageFilters(ctx, start, end, filters)
	})
	if err != nil {
		return nil, hit, err
	}
	data, err := snapshotPayloadAs[[]usagestats.GroupStat](entry.Payload)
	return data, hit, err
}

func (h *DashboardHandler) getAPIKeyUsageTrendCached(ctx context.Context, start, end time.Time, filters usagestats.UsageLogFilters, granularity string, limit int) ([]usagestats.APIKeyUsageTrendPoint, bool, error) {
	key := mustMarshalDashboardCacheKey(dashboardQueryKey{StartTime: start, EndTime: end, Filters: filters, Granularity: granularity, Timezone: start.Location().String(), Limit: limit})
	entry, hit, err := dashboardAPIKeysTrendCache.GetOrLoad(key, func() (any, error) {
		return h.dashboardService.FilteredAPIKeyTrend(ctx, start, end, granularity, limit, filters)
	})
	if err != nil {
		return nil, hit, err
	}
	data, err := snapshotPayloadAs[[]usagestats.APIKeyUsageTrendPoint](entry.Payload)
	return data, hit, err
}

func (h *DashboardHandler) getUserUsageTrendCached(ctx context.Context, start, end time.Time, filters usagestats.UsageLogFilters, granularity string, limit int, metric string) ([]usagestats.UserUsageTrendPoint, bool, error) {
	key := mustMarshalDashboardCacheKey(dashboardQueryKey{StartTime: start, EndTime: end, Filters: filters, Granularity: granularity, Timezone: start.Location().String(), Limit: limit, Metric: metric})
	entry, hit, err := dashboardUsersTrendCache.GetOrLoad(key, func() (any, error) {
		return h.dashboardService.FilteredUserTrend(ctx, start, end, granularity, limit, metric, filters)
	})
	if err != nil {
		return nil, hit, err
	}
	data, err := snapshotPayloadAs[[]usagestats.UserUsageTrendPoint](entry.Payload)
	return data, hit, err
}
