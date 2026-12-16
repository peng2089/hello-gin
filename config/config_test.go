package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
}

func TestLoadFromFileAndEnvOverride(t *testing.T) {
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
jwt:
  secret: "file-secret"
  expire_hours: 12
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	// 清理可能影响结果的环境变量
	t.Setenv("SERVER_PORT", "")
	t.Setenv("JWT_EXPIRE_HOURS", "")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != "9000" || cfg.Server.Mode != "release" {
		t.Fatalf("unexpected server config: %+v", cfg.Server)
	}
	if cfg.MySQL.Host != "db.local" || cfg.MySQL.TablePrefix != "tp_" {
		t.Fatalf("unexpected mysql config: %+v", cfg.MySQL)
	}
	if cfg.JWT.Secret != "file-secret" || cfg.JWT.ExpireHours != 12 {
		t.Fatalf("unexpected jwt config: %+v", cfg.JWT)
	}

	// 环境变量优先级高于文件
	t.Setenv("SERVER_PORT", "9100")
	t.Setenv("MYSQL_DBNAME", "envdb")
	t.Setenv("JWT_SECRET", "env-secret")
	t.Setenv("JWT_EXPIRE_HOURS", "48")

	cfg, err = Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != "9100" || cfg.MySQL.DBName != "envdb" {
		t.Fatalf("env override failed: %+v %+v", cfg.Server, cfg.MySQL)
	}
	if cfg.JWT.Secret != "env-secret" || cfg.JWT.ExpireHours != 48 {
		t.Fatalf("jwt env override failed: %+v", cfg.JWT)
	}
}

func TestLoadInvalidJWTExpireEnvIgnored(t *testing.T) {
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

func TestDSN(t *testing.T) {
	m := MySQLConfig{Host: "h", Port: "3306", User: "u", Password: "p", DBName: "d"}
	dsn := m.DSN()
	if !strings.HasPrefix(dsn, "u:p@tcp(h:3306)/d?") {
		t.Fatalf("unexpected dsn: %s", dsn)
	}
}
