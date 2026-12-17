package handler

import (
	"crypto/subtle"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/infra/security"
	"hello-gin/internal/interfaces/admin/dto"
)

// ErrAdminLoginFailed 管理员登录失败
var ErrAdminLoginFailed = httpx.New(20101, "管理员账号或密码错误", 401)

// AuthHandler 后台认证处理器
type AuthHandler struct {
	username  string
	password  string
	jwtSecret string
	tokenTTL  time.Duration
}

// NewAuthHandler 构造后台认证处理器
func NewAuthHandler(username, password, jwtSecret string, tokenTTL time.Duration) *AuthHandler {
	return &AuthHandler{username: username, password: password, jwtSecret: jwtSecret, tokenTTL: tokenTTL}
}

// Login 管理员登录（签发 role=admin 的 JWT）
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, &req, err)
		return
	}

	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(h.username)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(h.password)) == 1
	if !userOK || !passOK {
		httpx.Error(c, ErrAdminLoginFailed)
		return
	}

	token, err := security.GenerateToken(h.jwtSecret, h.tokenTTL, 0, req.Username, security.RoleAdmin)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.SuccessWithMessage(c, "登录成功", dto.NewLoginResponse(token, time.Now().Add(h.tokenTTL).Unix(), req.Username))
}
