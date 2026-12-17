package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/infra/security"
)

// 用户信息在上下文中的键
const (
	UserIDKey   = "auth_user_id"
	UsernameKey = "auth_username"
)

// Auth 小程序端 JWT 鉴权：校验 Authorization: Bearer <token>，并要求 role=mini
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
		if claims.Role != security.RoleMini {
			httpx.Error(c, httpx.ErrForbidden)
			c.Abort()
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Set(UsernameKey, claims.Username)
		c.Next()
	}
}

// GetUserID 从上下文获取当前登录用户 ID
func GetUserID(c *gin.Context) (int64, bool) {
	v, ok := c.Get(UserIDKey)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

// GetUsername 从上下文获取当前登录用户名
func GetUsername(c *gin.Context) (string, bool) {
	v, ok := c.Get(UsernameKey)
	if !ok {
		return "", false
	}
	name, ok := v.(string)
	return name, ok
}
