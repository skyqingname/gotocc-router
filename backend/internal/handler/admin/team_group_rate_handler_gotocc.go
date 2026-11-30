package admin

import (
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// GetGroupRates 返回团队的分组专属倍率（团队密钥按它计费，与所有者个人倍率分开）。
func (h *TeamHandler) GetGroupRates(c *gin.Context) {
	teamID, ok := adminTeamID(c)
	if !ok {
		return
	}
	rates, err := h.service.AdminGetGroupRates(c.Request.Context(), teamID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_rates": rates})
}

// UpdateGroupRates 写入团队的分组专属倍率；值为 null 的分组回到分组默认倍率。
func (h *TeamHandler) UpdateGroupRates(c *gin.Context) {
	teamID, ok := adminTeamID(c)
	if !ok {
		return
	}
	var req struct {
		GroupRates map[int64]*float64 `json:"group_rates" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	rates, err := h.service.AdminUpdateGroupRates(c.Request.Context(), teamID, req.GroupRates)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"group_rates": rates})
}
