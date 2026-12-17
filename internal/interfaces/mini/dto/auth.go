package dto

import "hello-gin/internal/domain/user"

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应：token、过期时间与用户信息
type LoginResponse struct {
	Token     string        `json:"token"`
	ExpiresAt int64         `json:"expires_at"`
	User      *UserResponse `json:"user"`
}

// NewLoginResponse 构造登录响应
func NewLoginResponse(token string, expiresAt int64, u *user.User) *LoginResponse {
	return &LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      NewUserResponse(u),
	}
}
