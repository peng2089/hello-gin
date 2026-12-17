package httpx

import "github.com/gin-gonic/gin"

// RequestIDHeader 请求 ID 响应头
const RequestIDHeader = "X-Request-ID"

// RequestIDKey 请求 ID 在 gin.Context 中的键
const RequestIDKey = "request_id"

// GetRequestID 从上下文获取 Request ID
func GetRequestID(c *gin.Context) string {
	if v, ok := c.Get(RequestIDKey); ok {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}
