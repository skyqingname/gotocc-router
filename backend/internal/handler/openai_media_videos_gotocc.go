package handler

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/LuckyKuang/sub2api-plus/internal/server/middleware"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const serviceMediaVideoBodyLimit = 64 << 10

func readMediaVideoJSON(c *gin.Context) ([]byte, bool) {
	if c.Request.Body == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": "request body is required"}})
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, serviceMediaVideoBodyLimit+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": "failed to read media video JSON body"}})
		return nil, false
	}
	if len(body) > serviceMediaVideoBodyLimit {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": gin.H{"type": "invalid_request_error", "message": "media video JSON body exceeds 64 KiB"}})
		return nil, false
	}
	return body, true
}

func mediaVideoError(c *gin.Context, status int, errType, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"type": errType, "code": code, "message": message}})
}

func (h *OpenAIGatewayHandler) MediaVideoCreate(c *gin.Context) {
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key == nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	body, ok := readMediaVideoJSON(c)
	if !ok {
		return
	}
	if !gjson.ValidBytes(body) || !gjson.ParseBytes(body).IsObject() {
		mediaVideoError(c, http.StatusBadRequest, "invalid_request_error", "invalid_json", "media video request must be a valid JSON object")
		return
	}
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	decision := runSecurityAudit(c, requestLogger(c, "handler.media_video.create"),
		h.securityAuditCoordinator, h.contentModerationService, key, subject,
		service.ContentModerationProtocolOpenAIResponses, gjson.GetBytes(body, "model").String(), body, "http")
	if decision != nil && !decision.AllowNextStage {
		h.openAISecurityAuditError(c, decision)
		return
	}
	if !admitAutoHTTPRoute(c, h.autoGroupResolver, &key) {
		return
	}
	subscription, _ := middleware.GetSubscriptionFromContext(c)
	if h.billingCacheService != nil && key.User != nil {
		if err := h.billingCacheService.CheckBillingEligibility(
			c.Request.Context(),
			key.User,
			key,
			key.Group,
			subscription,
			service.QuotaPlatform(c.Request.Context(), key),
		); err != nil {
			status, code, message, retryAfter := billingErrorDetails(err)
			applyBillingQuotaHeaders(c, err, retryAfter)
			mediaVideoError(c, status, code, code, message)
			return
		}
	}
	status, contentType, payload, err := h.gatewayService.CreateMediaVideo(
		c.Request.Context(),
		key.GroupID,
		service.MediaVideoBinding{
			APIKeyID: key.ID,
			UserID:   key.EffectiveActorUserID(),
			TeamID:   teamIDOf(key),
		},
		body,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidMediaVideoRequest) {
			mediaVideoError(c, http.StatusBadRequest, "invalid_request_error", "invalid_json", "media video request must be a valid JSON object")
			return
		}
		if errors.Is(err, service.ErrNoAvailableAccounts) {
			mediaVideoError(c, http.StatusServiceUnavailable, "not_found_error", "media_video_understanding_unavailable", "no schedulable OpenAI media video account is available in this group")
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": gin.H{"type": "server_error", "message": err.Error()}})
		return
	}
	writeMediaVideoResponse(c, status, contentType, payload)
}

func (h *OpenAIGatewayHandler) MediaVideoContinue(c *gin.Context) {
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key == nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	body, ok := readMediaVideoJSON(c)
	if !ok {
		return
	}
	videoID := strings.TrimSpace(c.Param("video_id"))
	if !service.ValidMediaVideoIDForHandler(videoID) {
		mediaVideoError(c, http.StatusNotFound, "not_found_error", "video_expired", "video_id not found or expired")
		return
	}
	status, contentType, payload, err := h.gatewayService.ContinueMediaVideo(c.Request.Context(), videoID, key.ID, c.Param("action"), body)
	if err != nil {
		if errors.Is(err, service.ErrInvalidMediaVideoRequest) {
			mediaVideoError(c, http.StatusBadRequest, "invalid_request_error", "invalid_json", "media video request must be a valid JSON object")
			return
		}
		if errors.Is(err, service.ErrMediaVideoBindingNotFound) {
			mediaVideoError(c, http.StatusNotFound, "not_found_error", "video_expired", "video_id not found or expired")
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": gin.H{"type": "server_error", "message": err.Error()}})
		return
	}
	writeMediaVideoResponse(c, status, contentType, payload)
}

func writeMediaVideoResponse(c *gin.Context, status int, contentType string, body []byte) {
	if contentType == "" {
		contentType = "application/json"
	}
	c.Data(status, contentType, body)
}

func teamIDOf(key *service.APIKey) int64 {
	if key != nil && key.TeamID != nil {
		return *key.TeamID
	}
	return 0
}
