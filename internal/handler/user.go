package handler

import (
	"context"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/dto"
	"hello-gin/internal/model"
	"hello-gin/internal/pkg/errs"
	"hello-gin/internal/pkg/response"
	"hello-gin/internal/service"
)

// UserService 用户业务接口（handler 依赖抽象，便于测试与解耦）
type UserService interface {
	Register(ctx context.Context, p service.RegisterParams) (*model.User, error)
	Login(ctx context.Context, username, password string) (*model.User, error)
}

// UserHandler 用户处理器
type UserHandler struct {
	svc UserService
}

// NewUserHandler 构造用户处理器
func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// Register 用户注册
// @Summary 用户注册
// @Router /api/v1/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errs.ErrBadRequest)
		return
	}

	user, err := h.svc.Register(c.Request.Context(), service.RegisterParams{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	response.SuccessWithMessage(c, "注册成功", dto.NewUserResponse(user))
}

// Login 用户登录
// @Summary 用户登录
// @Router /api/v1/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errs.ErrBadRequest)
		return
	}

	user, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.SuccessWithMessage(c, "登录成功", dto.NewUserResponse(user))
}
