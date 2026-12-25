package admin

import (
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/response"
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *UsageHandler) SetTeamUsageService(s *service.AdminTeamUsageService) { h.teamUsage = s }

func (h *UsageHandler) TeamOptions(c *gin.Context) {
	items, err := h.teamUsage.Options(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func teamUsageRange(c *gin.Context) (time.Time, time.Time, string, bool) {
	start, end := parseTimeRange(c)
	granularity := c.DefaultQuery("granularity", "day")
	for _, k := range []string{"start_date", "end_date"} {
		if raw := c.Query(k); raw != "" {
			if _, err := timezone.ParseInUserLocation(time.DateOnly, raw, c.Query("timezone")); err != nil {
				response.BadRequest(c, "Invalid "+k)
				return start, end, granularity, false
			}
		}
	}
	if !end.After(start) || granularity != "day" && granularity != "hour" {
		response.BadRequest(c, "Invalid date range or granularity")
		return start, end, granularity, false
	}
	return start, end, granularity, true
}

func (h *UsageHandler) Teams(c *gin.Context) {
	start, end, g, ok := teamUsageRange(c)
	if !ok {
		return
	}
	filters, ok := parseAdminUsageFilters(c)
	if !ok {
		return
	}
	items, err := h.teamUsage.List(c.Request.Context(), start, end, g, filters)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"items": items})
}

func (h *UsageHandler) TeamDashboard(c *gin.Context) {
	id, ok := adminTeamID(c)
	if !ok {
		return
	}
	if id <= 0 {
		response.ErrorFrom(c, service.ErrTeamNotFound)
		return
	}
	start, end, g, ok := teamUsageRange(c)
	if !ok {
		return
	}
	filters, ok := parseAdminUsageFilters(c)
	if !ok {
		return
	}
	filters.TeamID = id
	report, err := h.teamUsage.Dashboard(c.Request.Context(), start, end, g, filters)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, report)
}
