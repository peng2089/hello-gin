package service

import (
	"context"
	"errors"
	"regexp"

	"golang.org/x/crypto/bcrypt"
	"hello-gin/internal/model"
	"hello-gin/internal/repository"
)

// RegisterParams 注册入参
// 参数较多或可能扩展时，使用参数结构体可避免同类型参数顺序传错，并便于后续新增字段
// 注意：不直接复用 handler 的请求结构体，保持业务层对外部协议的解耦
type RegisterParams struct {
	Username string
	Password string
	Email    string
}

// UserService 用户业务逻辑接口
type UserService interface {
	Register(ctx context.Context, p RegisterParams) (*model.User, error)
	Login(ctx context.Context, username, password string) (*model.User, error)
	GetByID(ctx context.Context, id int64) (*model.User, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService 构造用户业务层
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// Register 注册
func (s *userService) Register(ctx context.Context, p RegisterParams) (*model.User, error) {
	if err := validateUsername(p.Username); err != nil {
		return nil, err
	}
	if err := validatePassword(p.Password); err != nil {
		return nil, err
	}
	if err := validateEmail(p.Email); err != nil {
		return nil, err
	}

	exists, err := s.repo.ExistsByUsername(ctx, p.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUsernameExist
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: p.Username,
		Password: string(hashed),
		Email:    p.Email,
	}
	if _, err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	// 重新查询，返回包含 created_at 等完整信息
	return s.repo.FindByUsername(ctx, p.Username)
}

// Login 登录
func (s *userService) Login(ctx context.Context, username, password string) (*model.User, error) {
	if username == "" || password == "" {
		return nil, ErrPasswordIncorrect
	}

	user, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrPasswordIncorrect
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrPasswordIncorrect
	}

	return user, nil
}

// GetByID 按 ID 查询用户（用于已登录用户的资料接口）
func (s *userService) GetByID(ctx context.Context, id int64) (*model.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// validateUsername 校验用户名
func validateUsername(username string) error {
	if username == "" {
		return errors.New("用户名不能为空")
	}
	if len(username) < 3 || len(username) > 32 {
		return ErrInvalidUsername
	}
	return nil
}

// validatePassword 校验密码
func validatePassword(password string) error {
	if password == "" {
		return errors.New("密码不能为空")
	}
	if len(password) < 6 || len(password) > 32 {
		return ErrInvalidPassword
	}
	return nil
}

// validateEmail 校验邮箱（允许为空）
func validateEmail(email string) error {
	if email == "" {
		return nil
	}
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !re.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}
