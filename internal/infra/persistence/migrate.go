package persistence

import (
	"database/sql"
	"fmt"
)

// Migrate 执行数据库迁移（自动建表）
func Migrate(db *sql.DB, tablePrefix string) error {
	userTable := "`" + tablePrefix + "user`"

	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(64) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			email VARCHAR(128) NOT NULL DEFAULT '',
			created_at INT NOT NULL DEFAULT 0,
			updated_at INT NOT NULL DEFAULT 0
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`, userTable),
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
