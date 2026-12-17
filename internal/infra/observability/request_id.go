package observability

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/httpx"
)

// RequestIDHeader 请求 ID 响应头（与 httpx 共享定义）
const RequestIDHeader = httpx.RequestIDHeader

// RequestIDKey 请求 ID 在 gin.Context 中的键（与 httpx 共享定义）
const RequestIDKey = httpx.RequestIDKey

// RequestID 为每个请求生成或透传 Request ID，并写入响应头与上下文
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if id == "" {
			buf := make([]byte, 16)
			if _, err := rand.Read(buf); err == nil {
				id = hex.EncodeToString(buf)
			} else {
				id = "unknown"
			}
		}
		c.Set(RequestIDKey, id)
		c.Writer.Header().Set(RequestIDHeader, id)
		c.Next()
	}
}

// GetRequestID 从上下文获取 Request ID
func GetRequestID(c *gin.Context) string {
	return httpx.GetRequestID(c)
}
