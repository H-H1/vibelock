// Package middleware - HTTP 中间件（黄延中）
// 负责：JWT 认证中间件
// 被依赖：路由层
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/internal/auth"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// JWTAuth JWT 认证中间件
// 校验 Authorization: Bearer <token>，成功后将用户 season_id 写入 context（key: userSeasonID）
func JWTAuth(authSvc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "请先登录")
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		seasonID, err := authSvc.ParseToken(tokenStr)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, err.Error())
			c.Abort()
			return
		}

		c.Set("userSeasonID", seasonID)
		c.Next()
	}
}
