package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/config"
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

	opts, err = parseOptions([]string{"-config", "c.yaml", "-env", "x.env", "-port", "18080"}, defaultEnvPath)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if opts.configPath != "c.yaml" || opts.envPath != "x.env" || opts.port != "18080" {
		t.Fatalf("unexpected options: %+v", opts)
	}

	if _, err := parseOptions([]string{"-not-exist"}, defaultEnvPath); err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestLoadConfigPrecedence(t *testing.T) {
	clearEnv(t, "SERVER_PORT", "MYSQL_DBNAME", "JWT_SECRET")

	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "config.yaml")
	yamlContent := `
server:
  port: "9001"
  mode: "release"
mysql:
  dbname: "yaml-db"
  table_prefix: "tp_"
jwt:
  secret: "yaml-secret"
  expire_hours: 12
`
	if err := os.WriteFile(yamlPath, []byte(yamlContent), 0o600); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(dir, "mini.env")
	envContent := "SERVER_PORT=9002\nMYSQL_DBNAME=env-db\nJWT_SECRET=env-secret\n"
	if err := os.WriteFile(envPath, []byte(envContent), 0o600); err != nil {
		t.Fatal(err)
	}

	opts, err := parseOptions([]string{"-config", yamlPath, "-env", envPath, "-port", "9999"}, defaultEnvPath)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	cfg, err := loadConfig(opts)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Server.Port != "9999" || cfg.Server.Mode != "release" {
		t.Fatalf("unexpected server config: %+v", cfg.Server)
	}
	if cfg.MySQL.DBName != "env-db" || cfg.MySQL.TablePrefix != "tp_" {
		t.Fatalf("unexpected mysql config: %+v", cfg.MySQL)
	}
	if cfg.JWT.Secret != "env-secret" || cfg.JWT.ExpireHours != 12 {
		t.Fatalf("unexpected jwt config: %+v", cfg.JWT)
	}

	// 不带 -port 时使用 env 文件中的端口
	opts.port = ""
	cfg, err = loadConfig(opts)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Server.Port != "9002" {
		t.Fatalf("want port 9002, got %s", cfg.Server.Port)
	}
}

func TestLoadConfigMissingFilesUsesDefaults(t *testing.T) {
	clearEnv(t, "SERVER_PORT", "MYSQL_DBNAME", "JWT_SECRET")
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
	if cfg.JWT.Secret == "" || cfg.JWT.ExpireHours != 24 {
		t.Fatalf("unexpected jwt defaults: %+v", cfg.JWT)
	}
}

func TestSetupRouterSmoke(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: "8080", Mode: "test"},
		MySQL:  config.MySQLConfig{TablePrefix: "tbl_"},
		JWT:    config.JWTConfig{Secret: "mini-secret", ExpireHours: 24},
	}
	r := setupRouter(nil, cfg)

	doGet := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}

	w := doGet("/health")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) ||
		!strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Fatalf("unexpected health response: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing X-Request-ID header")
	}

	w = doGet("/api/v1/profile")
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), `"code":40101`) {
		t.Fatalf("unexpected profile response: %d %s", w.Code, w.Body.String())
	}

	w = doGet("/not-exist")
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `"code":40401`) {
		t.Fatalf("unexpected not-found response: %d %s", w.Code, w.Body.String())
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/register", strings.NewReader(`{"username":"alice"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"code":40001`) ||
		!strings.Contains(w.Body.String(), `"password":"不能为空"`) {
		t.Fatalf("unexpected register response: %d %s", w.Code, w.Body.String())
	}
}
