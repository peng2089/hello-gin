package observability

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 结构化访问日志（包含 Request ID、状态码、耗时）
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		log.Printf(
			"[access] request_id=%s method=%s path=%s query=%q status=%d ip=%s latency=%s errors=%q",
			GetRequestID(c),
			c.Request.Method,
			path,
			query,
			c.Writer.Status(),
			c.ClientIP(),
			latency,
			c.Errors.String(),
		)
	}
}
