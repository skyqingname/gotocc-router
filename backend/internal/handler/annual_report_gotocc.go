package handler

import (
	"strconv"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/response"
	"github.com/LuckyKuang/sub2api-plus/internal/server/middleware"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/gin-gonic/gin"
)

type AnnualReportHandler struct{ reports *service.AnnualReportService }

func NewAnnualReportHandler(reports *service.AnnualReportService) *AnnualReportHandler {
	return &AnnualReportHandler{reports: reports}
}

func annualSubject(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

func (h *AnnualReportHandler) Meta(c *gin.Context) {
	id, ok := annualSubject(c)
	if !ok {
		return
	}
	meta, err := h.reports.Meta(c.Request.Context(), id)
	if response.ErrorFrom(c, err) {
		return
	}
	if meta == nil {
		response.Success(c, gin.H{"available": false})
		return
	}
	response.Success(c, meta)
}

func (h *AnnualReportHandler) Report(c *gin.Context) { h.report(c, false) }

func (h *AnnualReportHandler) Refresh(c *gin.Context) { h.report(c, true) }

func (h *AnnualReportHandler) report(c *gin.Context, refresh bool) {
	id, ok := annualSubject(c)
	if !ok {
		return
	}
	year, _ := strconv.Atoi(c.Param("year"))
	result, err := h.reports.Report(c.Request.Context(), id, year, refresh)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *AnnualReportHandler) Claim(c *gin.Context) {
	id, ok := annualSubject(c)
	if !ok {
		return
	}
	year, _ := strconv.Atoi(c.Param("year"))
	var body struct {
		Keys []*int `json:"keys"`
	}
	var keys []int
	if c.ShouldBindJSON(&body) == nil && len(body.Keys) == 4 {
		for _, key := range body.Keys {
			if key != nil {
				keys = append(keys, *key)
			}
		}
	}
	// Validate the sequence in the service after the site and account gates.
	result, err := h.reports.Claim(c.Request.Context(), id, year, keys)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *AnnualReportHandler) adminAllowed(c *gin.Context) bool {
	id, ok := annualSubject(c)
	return ok && !response.ErrorFrom(c, h.reports.RequireMainSite(c.Request.Context(), id))
}

func (h *AnnualReportHandler) Admin(c *gin.Context) {
	if !h.adminAllowed(c) {
		return
	}
	var year int
	if raw, exists := c.GetQuery("year"); exists {
		var err error
		year, err = strconv.Atoi(raw)
		if err != nil || year == 0 {
			response.ErrorFrom(c, service.ErrAnnualReportYear)
			return
		}
	}
	result, err := h.reports.Admin(c.Request.Context(), year)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

// PUT replaces the complete settings record. Distinguish missing fields from explicit false and zero.
type annualSettingsRequest struct {
	Enabled               *bool    `json:"enabled" binding:"required"`
	ActiveYear            *int     `json:"active_year" binding:"required"`
	ShowEntryBanner       *bool    `json:"show_entry_banner" binding:"required"`
	EasterEggEnabled      *bool    `json:"easter_egg_enabled" binding:"required"`
	EasterEggRewardAmount *float64 `json:"easter_egg_reward_amount" binding:"required"`
	EasterEggMaxClaims    *int     `json:"easter_egg_max_claims" binding:"required"`
	EasterEggDoubleChance *int     `json:"easter_egg_double_chance" binding:"required"`
	EasterEggRequireUsage *bool    `json:"easter_egg_require_usage" binding:"required"`
}

func (h *AnnualReportHandler) Update(c *gin.Context) {
	if !h.adminAllowed(c) {
		return
	}
	var body annualSettingsRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		response.ErrorFrom(c, service.ErrAnnualReportSettings)
		return
	}
	result, err := h.reports.Update(c.Request.Context(), service.AnnualReportSettings{
		Enabled: *body.Enabled, ActiveYear: *body.ActiveYear, ShowEntryBanner: *body.ShowEntryBanner, EasterEggEnabled: *body.EasterEggEnabled,
		EasterEggRewardAmount: *body.EasterEggRewardAmount, EasterEggMaxClaims: *body.EasterEggMaxClaims,
		EasterEggDoubleChance: *body.EasterEggDoubleChance, EasterEggRequireUsage: *body.EasterEggRequireUsage,
	})
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}
