package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 应用配置（mini-api 与 admin-api 共用结构，各自加载自己的配置文件/环境变量）
type Config struct {
	Server ServerConfig `yaml:"server"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	JWT    JWTConfig    `yaml:"jwt"`
	Admin  AdminConfig  `yaml:"admin"`
}

// ServerConfig 服务监听配置
type ServerConfig struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"` // gin 运行模式：debug / release
}

// MySQLConfig 数据库与连接池配置（各服务可独立设置连接池上限）
type MySQLConfig struct {
	Host                   string `yaml:"host"`
	Port                   string `yaml:"port"`
	User                   string `yaml:"user"`
	Password               string `yaml:"password"`
	DBName                 string `yaml:"dbname"`
	TablePrefix            string `yaml:"table_prefix"`
	MaxOpenConns           int    `yaml:"max_open_conns"`
	MaxIdleConns           int    `yaml:"max_idle_conns"`
	ConnMaxLifetimeSeconds int    `yaml:"conn_max_lifetime_seconds"`
}

// JWTConfig JWT 配置：mini 与 admin 使用各自独立的密钥与有效期
type JWTConfig struct {
	Secret           string `yaml:"secret"`
	ExpireHours      int    `yaml:"expire_hours"`
	AdminSecret      string `yaml:"admin_secret"`
	AdminExpireHours int    `yaml:"admin_expire_hours"`
}

// AdminConfig 后台管理员引导账号（生产环境通过环境变量注入）
type AdminConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// Load 加载配置：优先环境变量，其次 YAML 文件，最后默认值
func Load(path string) (*Config, error) {
	cfg := defaultConfig()

	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("解析配置文件失败: %w", err)
			}
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	applyEnv(cfg)
	return cfg, nil
}

// LoadEnvFile 加载 KEY=VALUE 形式的环境变量文件
// 已存在的环境变量不会被覆盖（优先级：真实环境变量 > env 文件）；文件不存在视为可选
func LoadEnvFile(path string) error {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return nil
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{Port: "8080", Mode: "debug"},
		MySQL: MySQLConfig{
			Host:                   "localhost",
			Port:                   "3306",
			User:                   "root",
			Password:               "123456",
			DBName:                 "demo",
			TablePrefix:            "",
			MaxOpenConns:           100,
			MaxIdleConns:           10,
			ConnMaxLifetimeSeconds: 300,
		},
		JWT: JWTConfig{
			Secret:           "change-me-in-production",
			ExpireHours:      24,
			AdminSecret:      "change-me-admin-in-production",
			AdminExpireHours: 4,
		},
		Admin: AdminConfig{
			Username: "admin",
			Password: "admin123456",
		},
	}
}

func applyEnv(cfg *Config) {
	setStr := func(key string, target *string) {
		if v := os.Getenv(key); v != "" {
			*target = v
		}
	}
	setInt := func(key string, target *int) {
		if v := os.Getenv(key); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				*target = n
			}
		}
	}

	setStr("SERVER_PORT", &cfg.Server.Port)
	setStr("GIN_MODE", &cfg.Server.Mode)
	setStr("MYSQL_HOST", &cfg.MySQL.Host)
	setStr("MYSQL_PORT", &cfg.MySQL.Port)
	setStr("MYSQL_USER", &cfg.MySQL.User)
	setStr("MYSQL_PASSWORD", &cfg.MySQL.Password)
	setStr("MYSQL_DBNAME", &cfg.MySQL.DBName)
	setStr("MYSQL_TABLE_PREFIX", &cfg.MySQL.TablePrefix)
	setInt("MYSQL_MAX_OPEN_CONNS", &cfg.MySQL.MaxOpenConns)
	setInt("MYSQL_MAX_IDLE_CONNS", &cfg.MySQL.MaxIdleConns)
	setInt("MYSQL_CONN_MAX_LIFETIME_SECONDS", &cfg.MySQL.ConnMaxLifetimeSeconds)
	setStr("JWT_SECRET", &cfg.JWT.Secret)
	setInt("JWT_EXPIRE_HOURS", &cfg.JWT.ExpireHours)
	setStr("ADMIN_JWT_SECRET", &cfg.JWT.AdminSecret)
	setInt("ADMIN_JWT_EXPIRE_HOURS", &cfg.JWT.AdminExpireHours)
	setStr("ADMIN_USERNAME", &cfg.Admin.Username)
	setStr("ADMIN_PASSWORD", &cfg.Admin.Password)
}

// DSN 返回 MySQL 连接字符串
func (m MySQLConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		m.User, m.Password, m.Host, m.Port, m.DBName,
	)
}
