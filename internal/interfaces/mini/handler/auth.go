package handler

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/domain/user"
	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/infra/security"
	"hello-gin/internal/interfaces/mini/dto"
)

// UserService 用户领域服务接口（handler 依赖抽象，便于测试）
type UserService interface {
	Register(ctx context.Context, p user.RegisterParams) (*user.User, error)
	Login(ctx context.Context, username, password string) (*user.User, error)
	GetByID(ctx context.Context, id int64) (*user.User, error)
}

// AuthHandler 认证处理器（注册/登录）
type AuthHandler struct {
	svc       UserService
	jwtSecret string
	tokenTTL  time.Duration
}

// NewAuthHandler 构造认证处理器
func NewAuthHandler(svc UserService, jwtSecret string, tokenTTL time.Duration) *AuthHandler {
	return &AuthHandler{svc: svc, jwtSecret: jwtSecret, tokenTTL: tokenTTL}
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, &req, err)
		return
	}

	u, err := h.svc.Register(c.Request.Context(), user.RegisterParams{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.SuccessWithMessage(c, "注册成功", dto.NewUserResponse(u))
}

// Login 用户登录（签发 role=mini 的 JWT）
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BindError(c, &req, err)
		return
	}

	u, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	token, err := security.GenerateToken(h.jwtSecret, h.tokenTTL, u.ID, u.Username, security.RoleMini)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.SuccessWithMessage(c, "登录成功", dto.NewLoginResponse(token, time.Now().Add(h.tokenTTL).Unix(), u))
}
