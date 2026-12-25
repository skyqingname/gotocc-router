package handler

import (
	"github.com/LuckyKuang/sub2api-plus/internal/pkg/response"
	"github.com/LuckyKuang/sub2api-plus/internal/server/middleware"
	"github.com/LuckyKuang/sub2api-plus/internal/service"
	"github.com/gin-gonic/gin"
)

type CardShopHandler struct{ shop *service.CardShopService }

func NewCardShopHandler(shop *service.CardShopService) *CardShopHandler {
	return &CardShopHandler{shop: shop}
}

func (h *CardShopHandler) Recharge(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	result, err := h.shop.Recharge(c.Request.Context(), subject.UserID)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *CardShopHandler) Create(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req struct {
		ProductKey string `json:"product_key"`
		Quantity   int    `json:"quantity"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid shop order")
		return
	}
	result, err := h.shop.Create(c.Request.Context(), subject.UserID, req.ProductKey, req.Quantity)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *CardShopHandler) Order(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	result, err := h.shop.Order(c.Request.Context(), subject.UserID, c.Param("trade_no"))
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}
