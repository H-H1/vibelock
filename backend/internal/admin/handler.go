// Package admin - 平台后台接口（黄延中）
// 负责：商品发布审核的 HTTP 接口（全部需要管理员权限）
package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// Handler 平台后台 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建处理器
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes 注册路由
// adminMiddleware：管理员鉴权中间件（JWT + is_admin 校验）
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, adminMiddleware gin.HandlerFunc) {
	ad := rg.Group("/admin", adminMiddleware)
	{
		ad.GET("/products", h.ListProducts)              // 待审核商品列表（默认 status=1）
		ad.POST("/products/:id/review", h.ReviewProduct) // 审核商品（通过/拒绝）
	}
}

// ListProducts 待审核商品列表
// GET /api/v1/admin/products?status=&page=&page_size=
func (h *Handler) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var status *int8
	if statusStr := c.Query("status"); statusStr != "" {
		if s, err := strconv.Atoi(statusStr); err == nil {
			st := int8(s)
			status = &st
		}
	}

	list, total, err := h.svc.ListProducts(status, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "获取商品列表失败")
		return
	}
	response.Paginate(c, list, total, page, pageSize)
}

// ReviewProductParams 审核参数
type ReviewProductParams struct {
	Action string `json:"action" binding:"required,oneof=approve reject"` // approve=通过上架 reject=退回草稿
	Reason string `json:"reason"`                                         // 审核意见（拒绝原因 / 通过备注，最多500字）
}

// ReviewProduct 审核商品
// POST /api/v1/admin/products/:id/review
func (h *Handler) ReviewProduct(c *gin.Context) {
	seasonID := c.Param("id")
	var params ReviewProductParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误：action 仅支持 approve / reject")
		return
	}

	p, err := h.svc.ReviewProduct(seasonID, params.Action == "approve", params.Reason, c.GetString("userSeasonID"))
	if err != nil {
		switch err {
		case ErrProductNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrNotPendingReview:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{"product": p})
}
