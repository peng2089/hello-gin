package user

// User 用户领域实体
// 仅表达业务与持久化字段，不直接用于对外序列化；对外协议请使用各端 dto
type User struct {
	ID        int64
	Username  string
	Password  string
	Email     string
	CreatedAt int64 // Unix 时间戳（秒）
	UpdatedAt int64 // Unix 时间戳（秒）
}
