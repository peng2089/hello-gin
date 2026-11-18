package errs

import "net/http"

// AppError 业务错误
type AppError struct {
	Code       int    // 业务错误码
	Message    string // 错误提示
	HTTPStatus int    // 对应的 HTTP 状态码
}

func (e *AppError) Error() string {
	return e.Message
}

// New 创建一个业务错误
func New(code int, message string, httpStatus int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: httpStatus}
}

// 预定义通用错误
var (
	ErrBadRequest     = New(400, "请求参数错误", http.StatusBadRequest)
	ErrUnauthorized   = New(401, "未授权", http.StatusUnauthorized)
	ErrForbidden      = New(403, "禁止访问", http.StatusForbidden)
	ErrNotFound       = New(404, "资源不存在", http.StatusNotFound)
	ErrConflict       = New(409, "资源冲突", http.StatusConflict)
	ErrInternalServer = New(500, "服务器内部错误", http.StatusInternalServerError)
)
