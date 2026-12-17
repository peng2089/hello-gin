package handler

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/domain/user"
	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/interfaces/admin/dto"
)

// UserService 后台用户领域服务接口
type UserService interface {
	List(ctx context.Context, limit, offset int) ([]*user.User, int64, error)
}

// UserHandler 后台用户处理器
type UserHandler struct {
	svc UserService
}

// NewUserHandler 构造后台用户处理器
func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// List 分页查询用户
func (h *UserHandler) List(c *gin.Context) {
	limit, offset := 20, 0
	if v := c.Query("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			httpx.ErrorWithDetails(c, httpx.ErrBadRequest, map[string]string{"limit": "必须为正整数"})
			return
		}
		limit = n
		if limit > 100 {
			limit = 100
		}
	}
	if v := c.Query("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			httpx.ErrorWithDetails(c, httpx.ErrBadRequest, map[string]string{"offset": "必须为非负整数"})
			return
		}
		offset = n
	}

	users, total, err := h.svc.List(c.Request.Context(), limit, offset)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.Success(c, dto.NewListResponse(users, total, limit, offset))
}
