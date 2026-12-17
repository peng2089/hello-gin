package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"hello-gin/internal/domain/user"
)

type userRepo struct {
	db          *sql.DB
	tablePrefix string
}

// NewUserRepository 构造用户仓储实现
func NewUserRepository(db *sql.DB, tablePrefix string) user.Repository {
	return &userRepo{db: db, tablePrefix: tablePrefix}
}

// usersTable 返回用户表名（含前缀）
func (r *userRepo) usersTable() string {
	return "`" + r.tablePrefix + "user`"
}

func (r *userRepo) Create(ctx context.Context, u *user.User) (int64, error) {
	now := time.Now().Unix()
	u.CreatedAt = now
	u.UpdatedAt = now
	result, err := r.db.ExecContext(ctx,
		fmt.Sprintf("INSERT INTO %s (username, password, email, created_at, updated_at) VALUES (?, ?, ?, ?, ?)", r.usersTable()),
		u.Username, u.Password, u.Email, now, now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *userRepo) FindByUsername(ctx context.Context, username string) (*user.User, error) {
	return r.findOne(ctx,
		fmt.Sprintf("SELECT id, username, password, email, created_at, updated_at FROM %s WHERE username = ?", r.usersTable()),
		username,
	)
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*user.User, error) {
	return r.findOne(ctx,
		fmt.Sprintf("SELECT id, username, password, email, created_at, updated_at FROM %s WHERE id = ?", r.usersTable()),
		id,
	)
}

func (r *userRepo) findOne(ctx context.Context, query string, arg interface{}) (*user.User, error) {
	var u user.User
	err := r.db.QueryRowContext(ctx, query, arg).
		Scan(&u.ID, &u.Username, &u.Password, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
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

func (r *userRepo) List(ctx context.Context, limit, offset int) ([]*user.User, error) {
	rows, err := r.db.QueryContext(ctx,
		fmt.Sprintf("SELECT id, username, password, email, created_at, updated_at FROM %s ORDER BY id DESC LIMIT ? OFFSET ?", r.usersTable()),
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*user.User
	for rows.Next() {
		var u user.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Password, &u.Email, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, &u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepo) Count(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM %s", r.usersTable()),
	).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}
