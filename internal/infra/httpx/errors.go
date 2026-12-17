package httpx

import "net/http"

// AppError 通用业务错误（领域错误只需实现 HTTPStatus/BizCode 即可被统一映射）
type AppError struct {
	Code    int
	Message string
	Status  int
}

func (e *AppError) Error() string   { return e.Message }
func (e *AppError) BizCode() int    { return e.Code }
func (e *AppError) HTTPStatus() int { return e.Status }

// New 创建一个业务错误
func New(code int, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, Status: status}
}

// 通用错误码（4xxxx 客户端错误 / 5xxxx 服务端错误，成功码为 0）
var (
	ErrBadRequest       = New(40001, "请求参数错误", http.StatusBadRequest)
	ErrUnauthorized     = New(40101, "未授权", http.StatusUnauthorized)
	ErrForbidden        = New(40301, "禁止访问", http.StatusForbidden)
	ErrNotFound         = New(40401, "资源不存在", http.StatusNotFound)
	ErrMethodNotAllowed = New(40501, "请求方法不允许", http.StatusMethodNotAllowed)
	ErrConflict         = New(40901, "资源冲突", http.StatusConflict)
	ErrInternalServer   = New(50000, "服务器内部错误", http.StatusInternalServerError)
)
