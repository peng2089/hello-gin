package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/config"
	"hello-gin/internal/infra/security"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func clearEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
}

func TestParseOptions(t *testing.T) {
	opts, err := parseOptions(nil, defaultEnvPath)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if opts.configPath != "" || opts.envPath != defaultEnvPath || opts.port != "" {
		t.Fatalf("unexpected defaults: %+v", opts)
	}

	opts, err = parseOptions([]string{"-config", "c.yaml", "-env", "x.env", "-port", "18081"}, defaultEnvPath)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if opts.configPath != "c.yaml" || opts.envPath != "x.env" || opts.port != "18081" {
		t.Fatalf("unexpected options: %+v", opts)
	}

	if _, err := parseOptions([]string{"-not-exist"}, defaultEnvPath); err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestLoadConfigPrecedence(t *testing.T) {
	clearEnv(t, "SERVER_PORT", "MYSQL_DBNAME", "ADMIN_JWT_SECRET", "ADMIN_JWT_EXPIRE_HOURS",
		"ADMIN_USERNAME", "ADMIN_PASSWORD")

	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "config.yaml")
	yamlContent := `
server:
  port: "9101"
  mode: "release"
mysql:
  dbname: "yaml-db"
jwt:
  admin_secret: "yaml-admin-secret"
  admin_expire_hours: 2
admin:
  username: "yaml-admin"
  password: "yaml-pass"
`
	if err := os.WriteFile(yamlPath, []byte(yamlContent), 0o600); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(dir, "admin.env")
	envContent := "SERVER_PORT=9102\nMYSQL_DBNAME=env-db\nADMIN_JWT_SECRET=env-admin-secret\nADMIN_USERNAME=env-admin\n"
	if err := os.WriteFile(envPath, []byte(envContent), 0o600); err != nil {
		t.Fatal(err)
	}

	opts, err := parseOptions([]string{"-config", yamlPath, "-env", envPath, "-port", "9998"}, defaultEnvPath)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	cfg, err := loadConfig(opts)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Server.Port != "9998" || cfg.Server.Mode != "release" {
		t.Fatalf("unexpected server config: %+v", cfg.Server)
	}
	if cfg.MySQL.DBName != "env-db" {
		t.Fatalf("unexpected mysql config: %+v", cfg.MySQL)
	}
	if cfg.JWT.AdminSecret != "env-admin-secret" || cfg.JWT.AdminExpireHours != 2 {
		t.Fatalf("unexpected admin jwt config: %+v", cfg.JWT)
	}
	if cfg.Admin.Username != "env-admin" || cfg.Admin.Password != "yaml-pass" {
		t.Fatalf("unexpected admin config: %+v", cfg.Admin)
	}

	opts.port = ""
	cfg, err = loadConfig(opts)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Server.Port != "9102" {
		t.Fatalf("want port 9102, got %s", cfg.Server.Port)
	}
}

func TestLoadConfigMissingFilesUsesDefaults(t *testing.T) {
	clearEnv(t, "SERVER_PORT", "MYSQL_DBNAME", "ADMIN_JWT_SECRET")
	dir := t.TempDir()
	cfg, err := loadConfig(cliOptions{
		configPath: filepath.Join(dir, "missing.yaml"),
		envPath:    filepath.Join(dir, "missing.env"),
	})
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Server.Port != "8080" || cfg.Server.Mode != "debug" {
		t.Fatalf("unexpected defaults: %+v", cfg.Server)
	}
	if cfg.JWT.AdminSecret == "" || cfg.JWT.AdminExpireHours != 4 {
		t.Fatalf("unexpected admin jwt defaults: %+v", cfg.JWT)
	}
}

func TestSetupRouterSmoke(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: "8081", Mode: "test"},
		MySQL:  config.MySQLConfig{TablePrefix: "tbl_"},
		JWT:    config.JWTConfig{AdminSecret: "admin-secret", AdminExpireHours: 4},
		Admin:  config.AdminConfig{Username: "admin", Password: "pass123"},
	}
	r := setupRouter(nil, cfg)

	doGet := func(path, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w := doGet("/health", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) ||
		!strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected health response: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing X-Request-ID header")
	}

	w = doGet("/not-exist", "")
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"code":40401`) {
		t.Fatalf("unexpected not-found response: %d %s", w.Code, w.Body.String())
	}

	doLogin := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/admin/api/v1/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w = doLogin(`{"username":"admin","password":"wrong"}`)
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), `"code":20101`) {
		t.Fatalf("unexpected login failure response: %d %s", w.Code, w.Body.String())
	}

	w = doLogin(`{"username":"admin","password":"pass123"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) ||
		!strings.Contains(w.Body.String(), `"username":"admin"`) {
		t.Fatalf("unexpected login response: %d %s", w.Code, w.Body.String())
	}

	// 未携带 token 访问受保护接口
	w = doGet("/admin/api/v1/users", "")
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), `"code":40101`) {
		t.Fatalf("unexpected unauthorized response: %d %s", w.Code, w.Body.String())
	}

	// mini 角色 token 不能访问 admin 接口
	miniToken, err := security.GenerateToken(cfg.JWT.AdminSecret, time.Hour, 1, "alice", security.RoleMini)
	if err != nil {
		t.Fatal(err)
	}
	w = doGet("/admin/api/v1/users", miniToken)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"code":40301`) {
		t.Fatalf("unexpected forbidden response: %d %s", w.Code, w.Body.String())
	}
}
