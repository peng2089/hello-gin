package user

import (
	"context"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

// RegisterParams 注册入参
type RegisterParams struct {
	Username string
	Password string
	Email    string
}

// Service 用户领域服务接口
type Service interface {
	Register(ctx context.Context, p RegisterParams) (*User, error)
	Login(ctx context.Context, username, password string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	List(ctx context.Context, limit, offset int) ([]*User, int64, error)
}

type service struct {
	repo Repository
}

// NewService 构造用户领域服务
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// Register 注册
func (s *service) Register(ctx context.Context, p RegisterParams) (*User, error) {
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

	u := &User{
		Username: p.Username,
		Password: string(hashed),
		Email:    p.Email,
	}
	if _, err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	// 重新查询，返回包含 created_at 等完整信息
	return s.repo.FindByUsername(ctx, p.Username)
}

// Login 登录
func (s *service) Login(ctx context.Context, username, password string) (*User, error) {
	if username == "" || password == "" {
		return nil, ErrPasswordIncorrect
	}

	u, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrPasswordIncorrect
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, ErrPasswordIncorrect
	}

	return u, nil
}

// GetByID 按 ID 查询用户
func (s *service) GetByID(ctx context.Context, id int64) (*User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}
	return u, nil
}

// List 分页查询用户（limit 上限 100，默认 20）
func (s *service) List(ctx context.Context, limit, offset int) ([]*User, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

var emailPattern = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func validateUsername(username string) error {
	if username == "" {
		return ErrUsernameRequired
	}
	if len(username) < 3 || len(username) > 32 {
		return ErrInvalidUsername
	}
	return nil
}

func validatePassword(password string) error {
	if password == "" {
		return ErrPasswordRequired
	}
	if len(password) < 6 || len(password) > 32 {
		return ErrInvalidPassword
	}
	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return nil
	}
	if !emailPattern.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}
