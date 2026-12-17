package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
}

func TestLoadDefaultsWhenFileMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "not-exist.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != "8080" || cfg.Server.Mode != "debug" {
		t.Fatalf("unexpected server config: %+v", cfg.Server)
	}
	if cfg.JWT.Secret == "" || cfg.JWT.ExpireHours != 24 {
		t.Fatalf("unexpected jwt config: %+v", cfg.JWT)
	}
	if cfg.JWT.AdminSecret == "" || cfg.JWT.AdminExpireHours != 4 {
		t.Fatalf("unexpected admin jwt config: %+v", cfg.JWT)
	}
	if cfg.MySQL.MaxOpenConns != 100 || cfg.MySQL.MaxIdleConns != 10 {
		t.Fatalf("unexpected pool config: %+v", cfg.MySQL)
	}
}

func TestLoadFromFileAndEnvOverride(t *testing.T) {
	clearEnv(t, "SERVER_PORT", "GIN_MODE", "MYSQL_HOST", "MYSQL_DBNAME", "MYSQL_TABLE_PREFIX",
		"JWT_SECRET", "JWT_EXPIRE_HOURS", "ADMIN_JWT_SECRET", "ADMIN_JWT_EXPIRE_HOURS",
		"ADMIN_USERNAME", "ADMIN_PASSWORD", "MYSQL_MAX_OPEN_CONNS")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
server:
  port: "9000"
  mode: "release"
mysql:
  host: "db.local"
  port: "3307"
  user: "u"
  password: "p"
  dbname: "mydb"
  table_prefix: "tp_"
  max_open_conns: 50
jwt:
  secret: "file-secret"
  expire_hours: 12
  admin_secret: "file-admin-secret"
  admin_expire_hours: 2
admin:
  username: "rootadmin"
  password: "rootpass"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != "9000" || cfg.Server.Mode != "release" {
		t.Fatalf("unexpected server config: %+v", cfg.Server)
	}
	if cfg.MySQL.Host != "db.local" || cfg.MySQL.TablePrefix != "tp_" || cfg.MySQL.MaxOpenConns != 50 {
		t.Fatalf("unexpected mysql config: %+v", cfg.MySQL)
	}
	if cfg.JWT.Secret != "file-secret" || cfg.JWT.ExpireHours != 12 {
		t.Fatalf("unexpected jwt config: %+v", cfg.JWT)
	}
	if cfg.JWT.AdminSecret != "file-admin-secret" || cfg.JWT.AdminExpireHours != 2 {
		t.Fatalf("unexpected admin jwt config: %+v", cfg.JWT)
	}
	if cfg.Admin.Username != "rootadmin" || cfg.Admin.Password != "rootpass" {
		t.Fatalf("unexpected admin config: %+v", cfg.Admin)
	}

	// 环境变量优先级高于文件
	t.Setenv("SERVER_PORT", "9100")
	t.Setenv("MYSQL_DBNAME", "envdb")
	t.Setenv("JWT_SECRET", "env-secret")
	t.Setenv("JWT_EXPIRE_HOURS", "48")
	t.Setenv("ADMIN_JWT_SECRET", "env-admin-secret")
	t.Setenv("ADMIN_JWT_EXPIRE_HOURS", "6")
	t.Setenv("MYSQL_MAX_OPEN_CONNS", "20")

	cfg, err = Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != "9100" || cfg.MySQL.DBName != "envdb" || cfg.MySQL.MaxOpenConns != 20 {
		t.Fatalf("env override failed: %+v %+v", cfg.Server, cfg.MySQL)
	}
	if cfg.JWT.Secret != "env-secret" || cfg.JWT.ExpireHours != 48 {
		t.Fatalf("jwt env override failed: %+v", cfg.JWT)
	}
	if cfg.JWT.AdminSecret != "env-admin-secret" || cfg.JWT.AdminExpireHours != 6 {
		t.Fatalf("admin jwt env override failed: %+v", cfg.JWT)
	}
}

func TestLoadInvalidJWTExpireEnvIgnored(t *testing.T) {
	clearEnv(t, "JWT_EXPIRE_HOURS")
	t.Setenv("JWT_EXPIRE_HOURS", "abc")
	cfg, err := Load(filepath.Join(t.TempDir(), "none.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.JWT.ExpireHours != 24 {
		t.Fatalf("expected default 24, got %d", cfg.JWT.ExpireHours)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(path, []byte("server: [unclosed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestLoadEnvFile(t *testing.T) {
	const k1, k2 = "HELLO_GIN_TEST_ENV_A", "HELLO_GIN_TEST_ENV_B"
	_ = os.Unsetenv(k1)
	t.Setenv(k2, "existing")
	t.Cleanup(func() {
		_ = os.Unsetenv(k1)
	})

	path := filepath.Join(t.TempDir(), "test.env")
	content := "# comment\n" + k1 + "=from-file\n" + k2 + "=ignored\n\nBADLINE\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadEnvFile(path); err != nil {
		t.Fatalf("LoadEnvFile: %v", err)
	}
	if got := os.Getenv(k1); got != "from-file" {
		t.Fatalf("want from-file, got %q", got)
	}
	if got := os.Getenv(k2); got != "existing" {
		t.Fatalf("existing env must not be overridden, got %q", got)
	}

	// 不存在的文件视为可选
	if err := LoadEnvFile(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Fatalf("missing file should be ignored: %v", err)
	}
}

func TestDSN(t *testing.T) {
	m := MySQLConfig{Host: "h", Port: "3306", User: "u", Password: "p", DBName: "d"}
	dsn := m.DSN()
	if !strings.HasPrefix(dsn, "u:p@tcp(h:3306)/d?") {
		t.Fatalf("unexpected dsn: %s", dsn)
	}
}
