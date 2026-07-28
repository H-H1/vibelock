// Package payment - 支付接口（黄延中）
// 负责：支付记录查询、微信支付回调
package payment

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// Handler 支付 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建处理器
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	pay := rg.Group("/payments", authMiddleware)
	{
		pay.GET("", h.List)                  // 支付记录列表
		pay.GET("/:id", h.Detail)            // 支付详情
	}
	// 微信回调（无需登录鉴权，由微信服务器调用）
	rg.POST("/payments/wechat/notify", h.WeChatNotify)
}

// List 支付记录列表
// GET /api/v1/payments?status=&page=&page_size=&role=buyer|merchant
func (h *Handler) List(c *gin.Context) {
	userSeasonID := c.GetString("userSeasonID")
	params := &ListPaymentsParams{
		Page:     1,
		PageSize: 20,
	}
	role := c.DefaultQuery("role", "buyer")
	if role == "merchant" {
		params.MerchantSeasonID = userSeasonID
	} else {
		params.BuyerSeasonID = userSeasonID
	}
	if statusStr := c.Query("status"); statusStr != "" {
		if s, err := strconv.Atoi(statusStr); err == nil {
			st := int8(s)
			params.Status = &st
		}
	}
	if pageStr := c.Query("page"); pageStr != "" {
		params.Page, _ = strconv.Atoi(pageStr)
	}
	if psStr := c.Query("page_size"); psStr != "" {
		params.PageSize, _ = strconv.Atoi(psStr)
	}

	list, total, err := h.svc.ListPayments(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "获取支付记录失败")
		return
	}
	response.Paginate(c, list, total, params.Page, params.PageSize)
}

// Detail 支付详情
// GET /api/v1/payments/:id
func (h *Handler) Detail(c *gin.Context) {
	seasonID := c.Param("id")
	pay, err := h.svc.GetPaymentBySeasonID(seasonID)
	if err != nil {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		return
	}
	response.Success(c, gin.H{"payment": pay})
}

// WeChatNotify 微信支付回调
// POST /api/v1/payments/wechat/notify
// 生产环境：微信服务器支付成功后回调此接口，需验签
func (h *Handler) WeChatNotify(c *gin.Context) {
	var body struct {
		TransactionID string `json:"transaction_id"`
		OrderSeasonID string `json:"order_season_id"`
		Amount        float64 `json:"amount"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "参数错误"})
		return
	}
	if err := h.svc.HandleWeChatCallback(body.TransactionID, body.OrderSeasonID, body.Amount); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": err.Error()})
		return
	}
	// 微信回调要求返回特定格式
	c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "成功"})
}
