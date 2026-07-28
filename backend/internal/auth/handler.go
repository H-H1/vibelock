// Package auth - 认证接口（黄延中）
// 负责：注册/登录/当前用户信息的 HTTP 接口
package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// Handler 认证 HTTP 处理器
type Handler struct {
	svc *Service
}

// NewHandler 创建处理器
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	auth := rg.Group("/auth")
	{
		auth.POST("/send-code", h.SendCode)
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		auth.POST("/login-code", h.LoginCode)
		auth.GET("/me", authMiddleware, h.Me)
		auth.POST("/logout", authMiddleware, h.Logout)
	}
}

// SendCodeParams 发送验证码参数
type SendCodeParams struct {
	Email string `json:"email" binding:"required,email"`
	Type  string `json:"type" binding:"required,oneof=register login"`
}

// SendCode 发送邮箱验证码
// POST /api/v1/auth/send-code
func (h *Handler) SendCode(c *gin.Context) {
	var params SendCodeParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误：需要有效的 email 和 type(register/login)")
		return
	}

	err := h.svc.SendCode(params.Email, params.Type)
	if err != nil {
		switch err {
		case ErrEmailRegistered:
			response.Error(c, http.StatusConflict, response.CodeConflict, err.Error())
		case ErrEmailNotRegistered:
			response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		case ErrSendTooFrequent:
			response.Error(c, http.StatusTooManyRequests, response.CodeBadRequest, err.Error())
		case ErrEmailSendFailed:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, err.Error())
		}
		return
	}
	response.Success(c, gin.H{"message": "验证码已发送，请查收邮件"})
}

// RegisterParams 注册参数（邮箱 + 验证码，其余字段服务端生成默认值）
type RegisterParams struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

// Register 邮箱验证码注册
// POST /api/v1/auth/register
func (h *Handler) Register(c *gin.Context) {
	var params RegisterParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误：需要 email 和 6 位验证码")
		return
	}

	u, err := h.svc.RegisterByEmail(params.Email, params.Code, c.ClientIP())
	if err != nil {
		switch err {
		case ErrEmailRegistered:
			response.Error(c, http.StatusConflict, response.CodeConflict, err.Error())
		case ErrCodeInvalid:
			response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
		default:
			response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "注册失败")
		}
		return
	}

	// 注册成功直接签发 token，免再次登录
	token, err := h.svc.GenerateToken(u.SeasonID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "token 签发失败")
		return
	}

	response.Success(c, gin.H{
		"token": token,
		"user":  u,
	})
}

// LoginParams 密码登录参数（暂保留接口，前端当前使用验证码登录）
type LoginParams struct {
	Identifier string `json:"identifier" binding:"required"` // 用户名 / 邮箱 / 手机号
	Password   string `json:"password" binding:"required"`
}

// Login 密码登录
// POST /api/v1/auth/login
func (h *Handler) Login(c *gin.Context) {
	var params LoginParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误：请输入登录标识和密码")
		return
	}

	token, u, err := h.svc.Login(&params, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		h.respondLoginError(c, err)
		return
	}

	response.Success(c, gin.H{
		"token": token,
		"user":  u,
	})
}

// LoginCodeParams 验证码登录参数
type LoginCodeParams struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

// LoginCode 邮箱验证码登录
// POST /api/v1/auth/login-code
func (h *Handler) LoginCode(c *gin.Context) {
	var params LoginCodeParams
	if err := c.ShouldBindJSON(&params); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误：需要 email 和 6 位验证码")
		return
	}

	token, u, err := h.svc.LoginByCode(params.Email, params.Code, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		h.respondLoginError(c, err)
		return
	}

	response.Success(c, gin.H{
		"token": token,
		"user":  u,
	})
}

// respondLoginError 登录类错误的统一响应
func (h *Handler) respondLoginError(c *gin.Context, err error) {
	switch err {
	case ErrInvalidCredential:
		response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, err.Error())
	case ErrEmailNotRegistered:
		response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
	case ErrCodeInvalid:
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, err.Error())
	case ErrAccountFrozen, ErrAccountCancelled, ErrAccountInactive:
		response.Error(c, http.StatusForbidden, response.CodeForbidden, err.Error())
	default:
		response.Error(c, http.StatusInternalServerError, response.CodeInternalError, "登录失败")
	}
}

// Me 获取当前登录用户信息
// GET /api/v1/auth/me
func (h *Handler) Me(c *gin.Context) {
	seasonID, _ := c.Get("userSeasonID")
	u, err := h.svc.GetUserBySeasonID(seasonID.(string))
	if err != nil {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, err.Error())
		return
	}
	response.Success(c, gin.H{"user": u})
}

// Logout 登出（JWT 无状态，前端清除 token 即可；此接口预留审计/黑名单扩展）
// POST /api/v1/auth/logout
func (h *Handler) Logout(c *gin.Context) {
	response.Success(c, gin.H{"message": "已退出登录"})
}
