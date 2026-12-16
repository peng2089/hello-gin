package model

// User 用户持久化模型
// 仅表达数据库表结构，不直接用于对外序列化；对外协议请使用 dto 中的结构体
type User struct {
	ID        int64
	Username  string
	Password  string
	Email     string
	CreatedAt int64 // Unix 时间戳（秒）
	UpdatedAt int64 // Unix 时间戳（秒）
}
