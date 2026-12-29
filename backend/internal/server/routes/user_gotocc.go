package routes

import (
	"github.com/LuckyKuang/sub2api-plus/internal/handler"
	"github.com/LuckyKuang/sub2api-plus/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func registerUserTeamRoutes(authenticated *gin.RouterGroup, h *handler.Handlers, stepUpAuth middleware.StepUpAuthMiddleware, panelRateLimiter *middleware.PanelRateLimiter) {
	// 团队管理沿用 Plus 的认证、面板限流和审计链；敏感生命周期操作额外要求 step-up。
	team := authenticated.Group("/team")
	{
		team.GET("", h.Team.GetCurrent)
		team.POST("", h.Team.Create)
		team.POST("/wallet/fund", h.Team.FundWallet)
		team.PATCH("", h.Team.Update)
		team.PATCH("/default-member-limits", h.Team.UpdateDefaultMemberLimits)
		team.POST("/status", gin.HandlerFunc(stepUpAuth), h.Team.SetStatus)
		team.DELETE("", gin.HandlerFunc(stepUpAuth), h.Team.Dissolve)
		team.GET("/members", h.Team.ListMembers)
		team.GET("/usage", panelRateLimiter.Heavy(), h.Team.GetUsageSummary)
		team.GET("/usage/members", panelRateLimiter.Heavy(), h.Team.ListMemberUsageSeries)
		team.GET("/usage/logs", panelRateLimiter.Heavy(), h.Team.ListUsageLogs)
		team.GET("/usage/models", panelRateLimiter.Heavy(), h.Team.ListUsageModels)
		team.GET("/keys", h.Team.ListTeamKeys)
		team.POST("/keys/:id/disable", h.Team.DisableTeamKey)
		team.POST("/keys/:id/enable", h.Team.EnableTeamKey)
		team.DELETE("/keys/:id", h.Team.DeleteTeamKey)
		team.DELETE("/members/:user_id", h.Team.RemoveMember)
		team.PATCH("/members/:user_id/limits", h.Team.UpdateMemberLimits)
		team.POST("/members/:user_id/usage/reset", h.Team.ResetMemberUsage)
		team.POST("/leave", h.Team.Leave)
		team.GET("/invitations", h.Team.ListInvitations)
		team.POST("/invitations", h.Team.Invite)
		team.POST("/invitations/preview", h.Team.PreviewInvitation)
		team.POST("/invitations/resolve", h.Team.ResolveInvitation)
		team.POST("/invitations/:id/reissue", h.Team.ReissueInvitation)
		team.DELETE("/invitations/:id", h.Team.RevokeInvitation)
		team.POST("/ownership-transfer", gin.HandlerFunc(stepUpAuth), h.Team.StartOwnershipTransfer)
		team.POST("/ownership-transfer/resolve", gin.HandlerFunc(stepUpAuth), h.Team.ResolveOwnershipTransfer)
		team.DELETE("/ownership-transfer", gin.HandlerFunc(stepUpAuth), h.Team.CancelOwnershipTransfer)
	}
}

// registerUserTaskCenterRoutes mounts the task center beside the image task
// history: the user's own video tasks plus an image task summary.
func registerUserTaskCenterRoutes(authenticated *gin.RouterGroup, h *handler.Handlers, panelRateLimiter *middleware.PanelRateLimiter) {
	authenticated.GET("/image-tasks/summary", h.ImageTasks.Summary)
	videoTasks := authenticated.Group("/video-tasks")
	{
		videoTasks.GET("", h.VideoTasks.List)
		videoTasks.GET("/filters", h.VideoTasks.Filters)
		videoTasks.GET("/summary", h.VideoTasks.Summary)
		videoTasks.GET("/:task_id/content", panelRateLimiter.Heavy(), h.VideoTasks.Content)
	}
}

// registerUserCheckinRoutes mounts the check-in center, the console easter egg
// and the passive, per-group service status that replaced the v1/v2/v3 monitor pages.
func registerUserCheckinRoutes(authenticated *gin.RouterGroup, h *handler.Handlers, panelRateLimiter *middleware.PanelRateLimiter) {
	annual := authenticated.Group("/annual-report")
	annual.GET("/meta", h.AnnualReport.Meta)
	annual.GET("/:year", h.AnnualReport.Report)
	annual.POST("/:year/refresh", panelRateLimiter.Heavy(), h.AnnualReport.Refresh)
	annual.POST("/:year/easter-egg/claim", h.AnnualReport.Claim)
	authenticated.GET("/checkin", h.Checkin.Overview)
	authenticated.POST("/checkin", h.Checkin.CheckIn)
	authenticated.GET("/welfare", h.Checkin.Welfare)
	authenticated.GET("/welfare/history", h.Checkin.WelfareHistory)
	authenticated.POST("/welfare/:id/claim", h.Checkin.ClaimWelfare)
	authenticated.GET("/easter-egg", h.Checkin.EasterEggStatus)
	authenticated.POST("/easter-egg", h.Checkin.ClaimEasterEgg)
	if h.Invoice != nil {
		invoices := authenticated.Group("/invoices")
		{
			invoices.GET("/config", h.Invoice.GetConfig)
			invoices.GET("/orders", h.Invoice.ListOrders)
			invoices.GET("/titles", h.Invoice.ListTitles)
			invoices.POST("/titles", h.Reseller.PlatformFunding, h.Invoice.CreateTitle)
			invoices.PUT("/titles/:id", h.Reseller.PlatformFunding, h.Invoice.UpdateTitle)
			invoices.DELETE("/titles/:id", h.Reseller.PlatformFunding, h.Invoice.DeleteTitle)
			invoices.POST("/titles/:id/default", h.Reseller.PlatformFunding, h.Invoice.SetDefaultTitle)
			invoices.GET("/requests", h.Invoice.ListRequests)
			invoices.POST("/requests", h.Reseller.PlatformFunding, h.Invoice.CreateRequest)
			invoices.POST("/requests/:id/cancel", h.Reseller.PlatformFunding, h.Invoice.CancelRequest)
			invoices.GET("/requests/:id/file", panelRateLimiter.Heavy(), h.Invoice.DownloadFile)
		}
	}
	status := authenticated.Group("/service-status")
	status.Use(panelRateLimiter.Heavy())
	{
		status.GET("", h.ServiceStatus.Snapshot)
		status.GET("/groups/:id/models", h.ServiceStatus.Models)
	}
}
