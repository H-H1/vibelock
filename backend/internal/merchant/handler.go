// Package merchant - 商家入驻接口（黄延中）
// 负责：商家身份查询、入驻订单创建、入驻支付（微信 mock）
package merchant

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// Handler 商家入驻 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建处理器
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes 注册路由
// 所有接口均需登录，由 authMiddleware 校验 JWT
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	g := rg.Group("/merchant")
	g.Use(authMiddleware)
	{
		g.GET("/status", h.Status)           // 查询当前用户商家身份
		g.GET("/plans", h.ListPlans)         // 查询可用套餐列表
		g.POST("/onboarding", h.CreateOrder) // 创建入驻订单（按选中套餐）
		g.POST("/onboarding/pay", h.Pay)     // 微信 mock 支付完成入驻
	}
}

// Status 查询商家身份与入驻状态
// GET /api/v1/merchant/status
func (h *Handler) Status(c *gin.Context) {
	userSeasonID := c.GetString("userSeasonID")

	isM, err := h.svc.IsMerchant(userSeasonID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "查询商家状态失败")
		return
	}

	payload := OnboardingStatusPayload{IsMerchant: isM}

	if isM {
		m, err := h.svc.GetMerchantByUserID(userSeasonID)
		if err == nil && m != nil {
			// 优先从套餐订阅表读取
			if m.Subscription != nil {
				payload.Plan = m.Subscription.Plan
				payload.Amount = m.Subscription.Amount
				payload.GrantedSeats = m.Subscription.GrantedSeats
				if m.Subscription.SeatsExpireAt != nil {
					t := m.Subscription.SeatsExpireAt.Format("2006-01-02 15:04:05")
					payload.SeatsExpireAt = &t
				}
			}
			if m.PaidAt != nil {
				t := m.PaidAt.Format("2006-01-02 15:04:05")
				payload.PaidAt = &t
			}
		}
	} else {
		// 查是否有待支付订单 + 关联的套餐订阅
		var pending Merchant
		if err := h.svc.db.Where("user_season_id = ? AND status = ?", userSeasonID, StatusPending).
			Order("created_at DESC").First(&pending).Error; err == nil {
			payload.PendingOrderID = pending.SeasonID
			// 从订阅表读取套餐信息
			var sub Subscription
			if err := h.svc.db.Where("user_season_id = ?", userSeasonID).First(&sub).Error; err == nil {
				payload.Amount = sub.Amount
				payload.Plan = sub.Plan
			}
		}
	}

	response.Success(c, gin.H{"merchant": payload})
}

// CreateOrderRequest 创建入驻订单参数
type CreateOrderRequest struct {
	PlanCode string `json:"plan_code" binding:"required"`   // 套餐编码 basic/advanced/scale/enterprise
	Seats    int    `json:"seats" binding:"required,min=1"` // 席位数量
}

// CreateOrder 创建商家入驻订单（按选中套餐）
// POST /api/v1/merchant/onboarding
// 请求体：{ "plan_code": "advanced", "seats": 10 }
func (h *Handler) CreateOrder(c *gin.Context) {
	userSeasonID := c.GetString("userSeasonID")

	var params CreateOrderRequest
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误：需要 plan_code 和 seats")
		return
	}

	m, err := h.svc.CreateOnboardingWithPlan(userSeasonID, params.PlanCode, params.Seats)
	if err != nil {
		switch err {
		case ErrAlreadyMerchant:
			response.Error(c, http.StatusConflict, response.CodeConflict, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{
		"merchant": m,
		"message":  "入驻订单已创建，请完成支付",
	})
}

// ListPlans 查询可用套餐列表
// GET /api/v1/merchant/plans
func (h *Handler) ListPlans(c *gin.Context) {
	plans, err := h.svc.ListPlans()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "查询套餐失败")
		return
	}
	response.Success(c, gin.H{"plans": plans})
}

// PayRequest 支付参数
type PayRequest struct {
	SeasonID string `json:"season_id" binding:"required"`
}

// Pay 商家入驻支付（微信 mock）
// POST /api/v1/merchant/onboarding/pay
func (h *Handler) Pay(c *gin.Context) {
	userSeasonID := c.GetString("userSeasonID")
	var params PayRequest
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误：需要 season_id")
		return
	}

	m, err := h.svc.PayOnboarding(params.SeasonID, userSeasonID)
	if err != nil {
		switch err {
		case ErrOrderNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrOrderNotPending:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{
		"merchant": m,
		"message":  "支付成功，已成为商家",
	})
}
