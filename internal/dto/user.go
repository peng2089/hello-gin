package dto

import "hello-gin/internal/model"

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

// UserResponse 用户响应（显式字段白名单，避免泄露持久化模型中的敏感字段）
type UserResponse struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	CreatedAt int64  `json:"created_at"`
}

// LoginResponse 登录响应：包含 token 与用户信息
// 内嵌 UserResponse 使用户字段与 token 位于同一层级
type LoginResponse struct {
	Token string `json:"token"`
	*UserResponse
}

// NewLoginResponse 构造登录响应
func NewLoginResponse(token string, user *model.User) *LoginResponse {
	return &LoginResponse{
		Token:        token,
		UserResponse: NewUserResponse(user),
	}
}

// NewUserResponse 将持久化模型转换为对外响应
func NewUserResponse(user *model.User) *UserResponse {
	if user == nil {
		return nil
	}
	return &UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}
}
