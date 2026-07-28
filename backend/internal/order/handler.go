// Package order - 订单接口（黄延中）
// 负责：订单创建/列表/详情/支付/续费的 HTTP 接口
package order

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// Handler 订单 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建处理器
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes 注册路由（全部需要登录）
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	orders := rg.Group("/orders", authMiddleware)
	{
		orders.POST("", h.Create)           // 创建订单
		orders.GET("", h.List)              // 订单列表
		orders.GET("/:id", h.Detail)        // 订单详情
		orders.POST("/:id/pay", h.Pay)      // 支付订单
		orders.POST("/:id/renew", h.Renew)  // 续费
		orders.POST("/:id/cancel", h.Cancel) // 取消订单
	}
}

// Create 创建订单
// POST /api/v1/orders
func (h *Handler) Create(c *gin.Context) {
	buyerSeasonID := c.GetString("userSeasonID")
	var params CreateOrderParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误："+err.Error())
		return
	}
	order, err := h.svc.CreateOrder(buyerSeasonID, &params)
	if err != nil {
		switch err {
		case ErrProductNotPub:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{"order": order})
}

// List 订单列表
// GET /api/v1/orders?status=&page=&page_size=&role=buyer|merchant
func (h *Handler) List(c *gin.Context) {
	userSeasonID := c.GetString("userSeasonID")
	params := &ListOrdersParams{
		Page:     1,
		PageSize: 20,
	}
	// role=merchant 时按商家查，否则按买家查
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

	list, total, err := h.svc.ListOrders(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "获取订单列表失败")
		return
	}
	response.Paginate(c, list, total, params.Page, params.PageSize)
}

// Detail 订单详情
// GET /api/v1/orders/:id
func (h *Handler) Detail(c *gin.Context) {
	seasonID := c.Param("id")
	order, err := h.svc.GetOrderBySeasonID(seasonID)
	if err != nil {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		return
	}
	response.Success(c, gin.H{"order": order})
}

// Pay 支付订单（微信模拟支付）
// POST /api/v1/orders/:id/pay
func (h *Handler) Pay(c *gin.Context) {
	seasonID := c.Param("id")
	buyerSeasonID := c.GetString("userSeasonID")

	var body struct {
		Method string `json:"method"` // wechat / alipay / mock，默认 wechat
	}
	_ = c.ShouldBindJSON(&body)
	if body.Method == "" {
		body.Method = "wechat"
	}

	order, err := h.svc.PayOrder(seasonID, buyerSeasonID, body.Method)
	if err != nil {
		switch err {
		case ErrOrderNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrOrderNotPending:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		case ErrNoPermission:
			response.Error(c, http.StatusForbidden, response.CodeForbidden, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{
		"order":        order,
		"license_code": order.LicenseCode,
		"message":      "支付成功，授权码已生成",
	})
}

// Renew 续费
// POST /api/v1/orders/:id/renew
func (h *Handler) Renew(c *gin.Context) {
	seasonID := c.Param("id")
	buyerSeasonID := c.GetString("userSeasonID")

	order, err := h.svc.RenewOrder(seasonID, buyerSeasonID)
	if err != nil {
		switch err {
		case ErrOrderNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrNotRenewable:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		case ErrNoPermission:
			response.Error(c, http.StatusForbidden, response.CodeForbidden, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{
		"order":        order,
		"license_code": order.LicenseCode,
		"message":      "续费成功，授权已延期",
	})
}

// Cancel 取消订单
// POST /api/v1/orders/:id/cancel
func (h *Handler) Cancel(c *gin.Context) {
	seasonID := c.Param("id")
	buyerSeasonID := c.GetString("userSeasonID")
	order, err := h.svc.CancelOrder(seasonID, buyerSeasonID)
	if err != nil {
		switch err {
		case ErrOrderNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrOrderNotPending:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		case ErrNoPermission:
			response.Error(c, http.StatusForbidden, response.CodeForbidden, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{"order": order})
}
