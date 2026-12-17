package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"hello-gin/internal/model"
)

// UserRepository 用户数据访问接口
type UserRepository interface {
	Create(ctx context.Context, user *model.User) (int64, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
}

// userRepo 实现
type userRepo struct {
	db          *sql.DB
	tablePrefix string
}

// NewUserRepository 构造用户数据访问层
func NewUserRepository(db *sql.DB, tablePrefix string) UserRepository {
	return &userRepo{db: db, tablePrefix: tablePrefix}
}

// usersTable 返回用户表名（含前缀）
func (r *userRepo) usersTable() string {
	return "`" + r.tablePrefix + "user`"
}

func (r *userRepo) Create(ctx context.Context, user *model.User) (int64, error) {
	now := time.Now().Unix()
	user.CreatedAt = now
	user.UpdatedAt = now
	result, err := r.db.ExecContext(ctx,
		fmt.Sprintf("INSERT INTO %s (username, password, email, created_at, updated_at) VALUES (?, ?, ?, ?, ?)", r.usersTable()),
		user.Username, user.Password, user.Email, now, now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *userRepo) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT id, username, password, email, created_at, updated_at FROM %s WHERE username = ?", r.usersTable()),
		username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE username = ?", r.usersTable()), username,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT id, username, password, email, created_at, updated_at FROM %s WHERE id = ?", r.usersTable()),
		id,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
