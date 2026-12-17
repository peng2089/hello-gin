package user

import "net/http"

// Error 用户领域错误（实现 HTTPStatus/BizCode，供 httpx 统一映射响应）
type Error struct {
	Code    int
	Message string
	Status  int
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) BizCode() int    { return e.Code }
func (e *Error) HTTPStatus() int { return e.Status }

// 用户领域错误码（10xxx 段）
var (
	ErrUserNotFound      = &Error{Code: 10101, Message: "用户不存在", Status: http.StatusNotFound}
	ErrPasswordIncorrect = &Error{Code: 10102, Message: "用户名或密码错误", Status: http.StatusUnauthorized}
	ErrUsernameExist     = &Error{Code: 10103, Message: "用户名已存在", Status: http.StatusConflict}
	ErrInvalidUsername   = &Error{Code: 10104, Message: "用户名长度需在 3~32 个字符之间", Status: http.StatusBadRequest}
	ErrInvalidPassword   = &Error{Code: 10105, Message: "密码长度需在 6~32 个字符之间", Status: http.StatusBadRequest}
	ErrInvalidEmail      = &Error{Code: 10106, Message: "邮箱格式不正确", Status: http.StatusBadRequest}
	ErrUsernameRequired  = &Error{Code: 10107, Message: "用户名不能为空", Status: http.StatusBadRequest}
	ErrPasswordRequired  = &Error{Code: 10108, Message: "密码不能为空", Status: http.StatusBadRequest}
)
