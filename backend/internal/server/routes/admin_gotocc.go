package routes

import (
	"github.com/LuckyKuang/sub2api-plus/internal/handler"
	"github.com/LuckyKuang/sub2api-plus/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func registerTeamRoutes(admin *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware) {
	teams := admin.Group("/teams")
	{
		teams.GET("", h.Admin.Team.List)
		teams.POST("", h.Admin.Team.Create)
		teams.GET("/:id", h.Admin.Team.Get)
		teams.GET("/:id/members", h.Admin.Team.ListMembers)
		teams.GET("/:id/usage", h.Admin.Team.GetUsage)
		teams.PATCH("/:id", h.Admin.Team.Update)
		teams.PATCH("/:id/balance", h.Admin.Team.AdjustBalance)
		teams.GET("/:id/group-rates", h.Admin.Team.GetGroupRates)
		teams.PUT("/:id/group-rates", h.Admin.Team.UpdateGroupRates)
		teams.POST("/:id/force-transfer", gin.HandlerFunc(stepUpAuth), h.Admin.Team.ForceTransfer)
		teams.DELETE("/:id", gin.HandlerFunc(stepUpAuth), h.Admin.Team.Dissolve)
	}
}

func registerReusableInvitationCodeRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	if h.Admin == nil || h.Admin.ReusableInvitationCode == nil {
		return
	}
	codes := admin.Group("/reusable-invitation-codes")
	{
		codes.GET("", h.Admin.ReusableInvitationCode.List)
		codes.POST("", h.Admin.ReusableInvitationCode.Create)
		codes.PUT("/:id/owner", h.Admin.ReusableInvitationCode.SetOwner)
		codes.POST("/:id/disable", h.Admin.ReusableInvitationCode.Disable)
		codes.GET("/:id/uses", h.Admin.ReusableInvitationCode.ListUses)
	}
}

// registerAgentRoutes 注册 LC-024 代理中心管理端路由（只读代理名单）
func registerAgentRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	agents := admin.Group("/agents")
	{
		agents.GET("", h.Agent.List)
	}
}

// registerModelPlazaOverrideRoutes 注册模型广场按模型展示信息（简介、厂商、用途）的管理路由。
func registerModelPlazaOverrideRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	admin.GET("/model-plaza/overrides", h.Admin.Setting.GetModelPlazaOverrides)
	admin.PUT("/model-plaza/overrides", h.Admin.Setting.UpdateModelPlazaOverrides)
}

// registerAdminCheckinRoutes 注册签到中心管理路由：读规则和发放统计、改规则；彩蛋的规则和统计在同一页。
func registerAdminCheckinRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	admin.GET("/annual-report/config", h.AnnualReport.Admin)
	admin.PUT("/annual-report/config", h.AnnualReport.Update)
	admin.GET("/checkin", h.Checkin.AdminOverview)
	admin.PUT("/checkin", h.Checkin.AdminUpdateRules)
	admin.GET("/checkin/welfare", h.Checkin.AdminWelfare)
	admin.POST("/checkin/welfare", h.Checkin.AdminSaveWelfare)
	admin.PUT("/checkin/welfare/:id", h.Checkin.AdminSaveWelfare)
	admin.DELETE("/checkin/welfare/:id", h.Checkin.AdminDeleteWelfare)
	admin.GET("/checkin/welfare/:id/claims", h.Checkin.AdminWelfareClaims)
	admin.GET("/checkin/easter-egg", h.Checkin.AdminEasterEgg)
	admin.PUT("/checkin/easter-egg", h.Checkin.AdminUpdateEasterEgg)
}

// registerCanvasBridgeRoutes retains account verification for existing Canvas logins.
func registerCanvasBridgeRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	bridge := admin.Group("/canvas-bridge")
	{
		bridge.POST("/verify", h.Admin.CanvasBridge.Verify)
	}
}

func registerAdminInvoiceRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	if h.Invoice == nil {
		return
	}
	invoices := admin.Group("/invoices")
	{
		invoices.GET("", h.Invoice.AdminListRequests)
		invoices.GET("/settings", h.Invoice.AdminGetSettings)
		invoices.PUT("/settings", h.Invoice.AdminUpdateSettings)
		invoices.GET("/:id", h.Invoice.AdminGetRequest)
		invoices.POST("/:id/issue", h.Invoice.AdminIssue)
		invoices.PUT("/:id/delivery", h.Invoice.AdminUpdateDelivery)
		invoices.POST("/:id/reject", h.Invoice.AdminReject)
		invoices.POST("/:id/resend-email", h.Invoice.AdminResendEmail)
		invoices.GET("/:id/file", h.Invoice.AdminDownloadFile)
	}
}
