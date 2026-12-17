package handler

import (
	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/interfaces/mini/dto"
	"hello-gin/internal/interfaces/mini/middleware"
)

// UserHandler C 端用户处理器
type UserHandler struct {
	svc UserService
}

// NewUserHandler 构造用户处理器
func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// Profile 当前登录用户信息
func (h *UserHandler) Profile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		httpx.Error(c, httpx.ErrUnauthorized)
		return
	}

	u, err := h.svc.GetByID(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.Success(c, dto.NewUserResponse(u))
}
