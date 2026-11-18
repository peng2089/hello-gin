package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/pkg/errs"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "ok",
		Data:    data,
	})
}

// SuccessWithMessage 带自定义提示的成功响应
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: message,
		Data:    data,
	})
}

// Error 失败响应（使用自定义错误码）
func Error(c *gin.Context, err error) {
	if e, ok := err.(*errs.AppError); ok {
		c.JSON(e.HTTPStatus, Response{
			Code:    e.Code,
			Message: e.Message,
		})
		return
	}
	// 未知错误统一返回 500
	c.JSON(http.StatusInternalServerError, Response{
		Code:    500,
		Message: "服务器内部错误",
	})
}
