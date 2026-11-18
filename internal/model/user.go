package model

// User 用户模型
type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Password  string `json:"-"`
	Email     string `json:"email"`
	CreatedAt int64  `json:"created_at"` // Unix 时间戳（秒）
}
