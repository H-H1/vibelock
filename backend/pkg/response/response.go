// Package response - 统一 API 响应格式（熊黎）
// 负责：封装标准 JSON 响应 {code, message, data}
// 提供：Success(), Error(), Paginate() 等快捷函数
// 被依赖：所有 handler 模块
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 业务错误码
const (
	CodeOK            = 0
	CodeBadRequest    = 40000 // 参数错误
	CodeUnauthorized  = 40100 // 未登录或token失效
	CodeForbidden     = 40300 // 无权限
	CodeNotFound      = 40400 // 资源不存在
	CodeConflict      = 40900 // 资源冲突（如用户名已存在）
	CodeInternalError = 50000 // 服务器内部错误
)

// Body 统一响应体
type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: CodeOK, Message: "ok", Data: data})
}

// Error 错误响应（code 为业务码，httpStatus 为 HTTP 状态码）
func Error(c *gin.Context, httpStatus, code int, message string) {
	c.JSON(httpStatus, Body{Code: code, Message: message})
}

// Paginate 分页响应
func Paginate(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	Success(c, gin.H{
		"list":      list,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
