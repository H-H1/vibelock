// Package middleware - HTTP 中间件（黄延中）
// 负责：管理员鉴权中间件（在 JWT 认证之上校验 users.is_admin）
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vibelock/vibelock-backend/internal/auth"
	"github.com/vibelock/vibelock-backend/pkg/response"
)

// AdminAuth 管理员鉴权中间件
// 解析 Bearer token → 查询用户 → 校验 is_admin，全部通过才放行
// 成功后将用户 season_id 写入 context（key: userSeasonID），与 JWTAuth 行为一致
func AdminAuth(authSvc *auth.Service) gin.HandlerFunc {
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

		u, err := authSvc.GetUserBySeasonID(seasonID)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "用户不存在或已注销")
			c.Abort()
			return
		}
		if !u.IsAdmin {
			response.Error(c, http.StatusForbidden, response.CodeForbidden, "无管理员权限")
			c.Abort()
			return
		}

		c.Set("userSeasonID", seasonID)
		c.Next()
	}
}
