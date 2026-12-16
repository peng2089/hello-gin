package middleware

import (
	"log"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/pkg/errs"
	"hello-gin/internal/pkg/response"
)

// Recovery 捕获 panic，记录堆栈并返回统一错误响应
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[panic] request_id=%s method=%s path=%s err=%v\n%s",
					GetRequestID(c), c.Request.Method, c.Request.URL.Path, rec, debug.Stack())

				// 避免响应头已写出时重复写入
				if c.Writer.Written() {
					c.Abort()
					return
				}
				response.Error(c, errs.ErrInternalServer)
				c.Abort()
			}
		}()
		c.Next()
	}
}
