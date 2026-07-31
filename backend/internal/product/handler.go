// Package product - 商品接口（黄延中）
// 负责：商品 CRUD、安装包管理的 HTTP 接口
package product

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/internal/merchant"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// Handler 商品 HTTP 处理器
type Handler struct {
	svc         *Service
	merchantSvc *merchant.Service
}

// NewHandler 创建处理器
// merchantSvc 用于发布商品前校验商家身份
func NewHandler(svc *Service, merchantSvc *merchant.Service) *Handler {
	return &Handler{svc: svc, merchantSvc: merchantSvc}
}

// RegisterRoutes 注册路由
// authMiddleware: JWT 认证中间件（写操作需要登录）
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	prod := rg.Group("/products")
	{
		prod.GET("", h.List)                          // 商品列表（搜索+分类+分页）
		prod.GET("/stats", authMiddleware, h.Stats)   // 商品状态统计（需登录）
		prod.GET("/:id", h.Detail)                    // 商品详情
		prod.POST("", authMiddleware, h.Create)       // 发布商品（需登录）
		prod.PUT("/:id", authMiddleware, h.Update)    // 编辑商品（需登录）
		prod.DELETE("/:id", authMiddleware, h.Delete) // 删除商品（需登录）

		// 安装包
		prod.GET("/:id/packages", h.ListPackages)                   // 安装包列表
		prod.POST("/:id/packages", authMiddleware, h.UploadPackage) // 上传安装包（需登录）
	}
}

// List 商品列表
// GET /api/v1/products?keyword=&category=&page=&page_size=
func (h *Handler) List(c *gin.Context) {
	params := &ListProductsParams{
		Keyword:  c.Query("keyword"),
		Category: c.Query("category"),
		Merchant: c.Query("merchant"),
	}
	if pageStr := c.Query("page"); pageStr != "" {
		params.Page, _ = strconv.Atoi(pageStr)
	}
	if psStr := c.Query("page_size"); psStr != "" {
		params.PageSize, _ = strconv.Atoi(psStr)
	}
	// 默认只看已上架；如果传了 status 参数则按 status 过滤
	if statusStr := c.Query("status"); statusStr != "" {
		if s, err := strconv.Atoi(statusStr); err == nil {
			st := int8(s)
			params.Status = &st
		}
	}

	list, total, err := h.svc.ListProducts(params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "获取商品列表失败")
		return
	}
	response.Paginate(c, list, total, params.Page, params.PageSize)
}

// Detail 商品详情
// GET /api/v1/products/:id
func (h *Handler) Detail(c *gin.Context) {
	seasonID := c.Param("id")
	product, err := h.svc.GetProductBySeasonID(seasonID)
	if err != nil {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		return
	}
	// 附带安装包列表
	pkgs, _ := h.svc.ListPackages(seasonID)
	product.Packages = pkgs
	response.Success(c, gin.H{"product": product})
}

// Create 发布商品
// POST /api/v1/products
// 业务规则：仅商家可发布商品，普通用户调用会被拒绝（前端通过入驻流程引导付费）
func (h *Handler) Create(c *gin.Context) {
	merchantSeasonID := c.GetString("userSeasonID")

	// 商家身份校验：未入驻用户拒绝发布，引导走入驻付费流程
	isM, err := h.merchantSvc.IsMerchant(merchantSeasonID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "商家身份校验失败")
		return
	}
	if !isM {
		response.Error(c, http.StatusForbidden, response.CodeForbidden, "非商家用户，请先完成商家入驻")
		return
	}

	var params CreateProductParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误："+err.Error())
		return
	}
	product, err := h.svc.CreateProduct(merchantSeasonID, &params)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		return
	}
	response.Success(c, gin.H{"product": product})
}

// Update 编辑商品
// PUT /api/v1/products/:id
func (h *Handler) Update(c *gin.Context) {
	seasonID := c.Param("id")
	merchantSeasonID := c.GetString("userSeasonID")
	var params UpdateProductParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误："+err.Error())
		return
	}
	product, err := h.svc.UpdateProduct(seasonID, merchantSeasonID, &params)
	if err != nil {
		switch err {
		case ErrProductNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrNoPermission:
			response.Error(c, http.StatusForbidden, response.CodeForbidden, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{"product": product})
}

// Delete 删除商品
// DELETE /api/v1/products/:id
func (h *Handler) Delete(c *gin.Context) {
	seasonID := c.Param("id")
	merchantSeasonID := c.GetString("userSeasonID")
	if err := h.svc.DeleteProduct(seasonID, merchantSeasonID); err != nil {
		switch err {
		case ErrProductNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrNoPermission:
			response.Error(c, http.StatusForbidden, response.CodeForbidden, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{"message": "已删除"})
}

// ListPackages 安装包列表
// GET /api/v1/products/:id/packages
func (h *Handler) ListPackages(c *gin.Context) {
	seasonID := c.Param("id")
	list, err := h.svc.ListPackages(seasonID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "获取安装包列表失败")
		return
	}
	response.Success(c, gin.H{"list": list})
}

// UploadPackage 上传安装包
// POST /api/v1/products/:id/packages
func (h *Handler) UploadPackage(c *gin.Context) {
	productSeasonID := c.Param("id")
	merchantSeasonID := c.GetString("userSeasonID")
	var params CreatePackageParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误："+err.Error())
		return
	}
	params.ProductSeasonID = productSeasonID
	pkg, err := h.svc.CreatePackage(merchantSeasonID, &params)
	if err != nil {
		switch err {
		case ErrProductNotFound:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrNoPermission:
			response.Error(c, http.StatusForbidden, response.CodeForbidden, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{"package": pkg})
}

// Stats 商品状态统计
// GET /api/v1/products/stats
func (h *Handler) Stats(c *gin.Context) {
	userSeasonID := c.GetString("userSeasonID")
	stats, err := h.svc.GetProductStats(userSeasonID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "统计查询失败")
		return
	}
	response.Success(c, stats)
}
