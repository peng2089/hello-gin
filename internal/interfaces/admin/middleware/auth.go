package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/infra/security"
)

// 管理员信息在上下文中的键
const (
	AdminIDKey       = "admin_id"
	AdminUsernameKey = "admin_username"
	AdminRoleKey     = "admin_role"
)

// Auth 后台 JWT 鉴权：校验 Authorization: Bearer <token>，并要求 role=admin
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			httpx.Error(c, httpx.ErrUnauthorized)
			c.Abort()
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			httpx.Error(c, httpx.ErrUnauthorized)
			c.Abort()
			return
		}

		claims, err := security.ParseToken(secret, token)
		if err != nil {
			httpx.Error(c, httpx.ErrUnauthorized)
			c.Abort()
			return
		}
		if claims.Role != security.RoleAdmin {
			httpx.Error(c, httpx.ErrForbidden)
			c.Abort()
			return
		}

		c.Set(AdminIDKey, claims.UserID)
		c.Set(AdminUsernameKey, claims.Username)
		c.Set(AdminRoleKey, claims.Role)
		c.Next()
	}
}

// GetAdminID 从上下文获取管理员 ID
func GetAdminID(c *gin.Context) (int64, bool) {
	v, ok := c.Get(AdminIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

// GetAdminUsername 从上下文获取管理员用户名
func GetAdminUsername(c *gin.Context) (string, bool) {
	v, ok := c.Get(AdminUsernameKey)
	if !ok {
		return "", false
	}
	name, ok := v.(string)
	return name, ok
}
