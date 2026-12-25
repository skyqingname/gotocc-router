package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/response"
	"github.com/LuckyKuang/sub2api-plus/internal/server/middleware"
	"github.com/LuckyKuang/sub2api-plus/internal/service"

	"github.com/gin-gonic/gin"
)

func welfareID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid welfare pack ID")
		return 0, false
	}
	return id, true
}

func welfareReply(c *gin.Context, result any, err error) {
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *CheckinHandler) Welfare(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	result, err := h.welfare.Overview(c.Request.Context(), subject.UserID)
	welfareReply(c, result, err)
}

func (h *CheckinHandler) ClaimWelfare(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, ok := welfareID(c)
	if !ok {
		return
	}
	result, err := h.welfare.Claim(c.Request.Context(), subject.UserID, id)
	welfareReply(c, result, err)
}

func (h *CheckinHandler) WelfareHistory(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, size := response.ParsePagination(c)
	items, total, err := h.welfare.History(c.Request.Context(), subject.UserID, page, size)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, size)
}

func (h *CheckinHandler) AdminWelfare(c *gin.Context) {
	page, size := response.ParsePagination(c)
	result, err := h.welfare.AdminOverview(c.Request.Context(), page, size)
	welfareReply(c, result, err)
}

func (h *CheckinHandler) AdminSaveWelfare(c *gin.Context) {
	var id int64
	if c.Param("id") != "" {
		var ok bool
		id, ok = welfareID(c)
		if !ok {
			return
		}
	}
	in := service.WelfareInput{RequireRecharge: true}
	if err := c.ShouldBindJSON(&in); err != nil {
		var timeErr *time.ParseError
		if errors.As(err, &timeErr) {
			response.ErrorWithDetails(c, http.StatusBadRequest, "invalid opening or closing time", "WELFARE_TIME_INVALID", nil)
			return
		}
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	result, err := h.welfare.Save(c.Request.Context(), id, in)
	welfareReply(c, result, err)
}

func (h *CheckinHandler) AdminDeleteWelfare(c *gin.Context) {
	id, ok := welfareID(c)
	if !ok {
		return
	}
	welfareReply(c, gin.H{"deleted": true}, h.welfare.Delete(c.Request.Context(), id))
}

func (h *CheckinHandler) AdminWelfareClaims(c *gin.Context) {
	id, ok := welfareID(c)
	if !ok {
		return
	}
	page, size := response.ParsePagination(c)
	items, total, err := h.welfare.Claims(c.Request.Context(), id, page, size)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, size)
}
