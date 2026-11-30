package dto

import "github.com/LuckyKuang/sub2api-plus/internal/service"

// MarketplaceStats is the narrow public aggregate used by the GotoCC homepage.
type MarketplaceStats struct {
	TodayTokens int64 `json:"today_tokens"`
	TotalTokens int64 `json:"total_tokens"`
	TotalUsers  int64 `json:"total_users"`
	// SupportedModels 是访客在模型广场能看到的模型条数，模型广场关闭时不返回。
	SupportedModels *int64 `json:"supported_models,omitempty"`
}

func MarketplaceStatsFromService(stats *service.DashboardPublicStats) *MarketplaceStats {
	if stats == nil {
		return nil
	}
	return &MarketplaceStats{
		TodayTokens: stats.TodayTokens,
		TotalTokens: stats.TotalTokens,
		TotalUsers:  stats.TotalUsers,
	}
}
