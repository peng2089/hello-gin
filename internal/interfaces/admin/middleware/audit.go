package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Audit 敏感写操作审计日志：记录管理员、方法、路径、状态码与来源 IP
func Audit() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if !isWriteMethod(c.Request.Method) {
			return
		}
		username, _ := GetAdminUsername(c)
		log.Printf(
			"[audit] admin=%s method=%s path=%s status=%d ip=%s",
			username, c.Request.Method, c.Request.URL.Path, c.Writer.Status(), c.ClientIP(),
		)
	}
}

func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
