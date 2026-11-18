package service

import (
	"hello-gin/internal/pkg/errs"
	"net/http"
)

// 用户模块业务错误码（1xxx 段）
var (
	ErrUserNotFound      = errs.New(1001, "用户不存在", http.StatusUnauthorized)
	ErrPasswordIncorrect = errs.New(1002, "用户名或密码错误", http.StatusUnauthorized)
	ErrUsernameExist     = errs.New(1003, "用户名已存在", http.StatusConflict)
	ErrInvalidUsername   = errs.New(1004, "用户名长度需在 3~32 个字符之间", http.StatusBadRequest)
	ErrInvalidPassword   = errs.New(1005, "密码长度需在 6~32 个字符之间", http.StatusBadRequest)
	ErrInvalidEmail      = errs.New(1006, "邮箱格式不正确", http.StatusBadRequest)
)
