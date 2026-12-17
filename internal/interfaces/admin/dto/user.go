package dto

import "hello-gin/internal/domain/user"

// UserResponse 后台用户响应（后台字段白名单，独立于 C 端协议）
type UserResponse struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// NewUserResponse 将领域实体转换为后台响应
func NewUserResponse(u *user.User) *UserResponse {
	if u == nil {
		return nil
	}
	return &UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ListResponse 用户列表响应（包含生效的分页参数）
type ListResponse struct {
	Items  []*UserResponse `json:"items"`
	Total  int64           `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

// NewListResponse 构造用户列表响应
func NewListResponse(users []*user.User, total int64, limit, offset int) *ListResponse {
	items := make([]*UserResponse, 0, len(users))
	for _, u := range users {
		items = append(items, NewUserResponse(u))
	}
	return &ListResponse{Items: items, Total: total, Limit: limit, Offset: offset}
}
