package handler

import (
	"github.com/LuckyKuang/sub2api-plus/internal/handler/dto"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/response"
	"github.com/LuckyKuang/sub2api-plus/internal/service"

	"github.com/gin-gonic/gin"
)

// MarketplaceStatsHandler serves only the anonymous aggregate counters used by the local homepage.
type MarketplaceStatsHandler struct {
	dashboardService  *service.DashboardService
	modelPlazaService *service.ModelPlazaService
	settingService    *service.SettingService
}

func NewMarketplaceStatsHandler(dashboardService *service.DashboardService, modelPlazaService *service.ModelPlazaService, settingService *service.SettingService) *MarketplaceStatsHandler {
	return &MarketplaceStatsHandler{dashboardService: dashboardService, modelPlazaService: modelPlazaService, settingService: settingService}
}

// GetPublicStats handles GET /api/v1/marketplace/stats.
func (h *MarketplaceStatsHandler) GetPublicStats(c *gin.Context) {
	stats, err := h.dashboardService.GetPublicDashboardStats(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := dto.MarketplaceStatsFromService(stats)
	if h.settingService.GetModelPlazaRuntime(c.Request.Context()).Enabled {
		count, err := h.publicModelCount(c)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		out.SupportedModels = &count
	}
	response.Success(c, out)
}

// publicModelCount 是访客在模型广场能看到的模型条数：公开分组各自的模型数相加，
// 与首页登录后按广场数据累加的算法一致，所以「已接入模型」登录前后是同一个数。
// 模型广场关闭时不返回这个数。
func (h *MarketplaceStatsHandler) publicModelCount(c *gin.Context) (int64, error) {
	groups, err := h.modelPlazaService.ListGroups(c.Request.Context())
	if err != nil {
		return 0, err
	}
	if err := h.modelPlazaService.EnrichModels(c.Request.Context(), groups, h.settingService); err != nil {
		return 0, err
	}
	var count int64
	for _, group := range toLocalizedModelPlazaGroups(filterPlazaVisibleGroups(groups, nil, false), nil, "") {
		count += int64(len(group.Models))
	}
	return count, nil
}
