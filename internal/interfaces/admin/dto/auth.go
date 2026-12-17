package dto

// LoginRequest 管理员登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AdminInfo 管理员基本信息
type AdminInfo struct {
	Username string `json:"username"`
}

// LoginResponse 管理员登录响应
type LoginResponse struct {
	Token     string     `json:"token"`
	ExpiresAt int64      `json:"expires_at"`
	Admin     *AdminInfo `json:"admin"`
}

// NewLoginResponse 构造管理员登录响应
func NewLoginResponse(token string, expiresAt int64, username string) *LoginResponse {
	return &LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		Admin:     &AdminInfo{Username: username},
	}
}
