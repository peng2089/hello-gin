package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/domain/user"
	"hello-gin/internal/infra/config"
	"hello-gin/internal/infra/persistence"
	"hello-gin/internal/interfaces/admin"
)

// version 由构建参数注入
var version = "dev"

const defaultEnvPath = "deploy/env/admin-api.env"

// cliOptions 命令行参数
type cliOptions struct {
	configPath string
	envPath    string
	port       string
}

// parseOptions 解析命令行参数（独立函数便于单测）
func parseOptions(args []string, defaultEnv string) (cliOptions, error) {
	fs := flag.NewFlagSet("admin-api", flag.ContinueOnError)
	var opts cliOptions
	fs.StringVar(&opts.configPath, "config", "", "可选 YAML 配置文件路径")
	fs.StringVar(&opts.envPath, "env", defaultEnv, "环境变量文件路径（不存在则忽略）")
	fs.StringVar(&opts.port, "port", "", "服务监听端口（覆盖配置）")
	if err := fs.Parse(args); err != nil {
		return cliOptions{}, err
	}
	return opts, nil
}

// loadConfig 加载配置：环境变量 > env 文件 > YAML > 默认值，并应用端口覆盖
func loadConfig(opts cliOptions) (*config.Config, error) {
	if err := config.LoadEnvFile(opts.envPath); err != nil {
		return nil, fmt.Errorf("加载环境变量文件失败: %w", err)
	}
	cfg, err := config.Load(opts.configPath)
	if err != nil {
		return nil, fmt.Errorf("加载配置失败: %w", err)
	}
	if opts.port != "" {
		cfg.Server.Port = opts.port
	}
	return cfg, nil
}

// setupRouter 装配 admin-api 依赖与路由
func setupRouter(db *sql.DB, cfg *config.Config) *gin.Engine {
	userRepo := persistence.NewUserRepository(db, cfg.MySQL.TablePrefix)
	userSvc := user.NewService(userRepo)
	return admin.SetupRouter(
		userSvc,
		cfg.Admin.Username,
		cfg.Admin.Password,
		cfg.JWT.AdminSecret,
		time.Duration(cfg.JWT.AdminExpireHours)*time.Hour,
	)
}

func main() {
	opts, err := parseOptions(os.Args[1:], defaultEnvPath)
	if err != nil {
		log.Fatalf("解析参数失败: %v", err)
	}

	cfg, err := loadConfig(opts)
	if err != nil {
		log.Fatalf("%v", err)
	}

	gin.SetMode(cfg.Server.Mode)

	// 初始化数据库并执行迁移
	db, err := persistence.New(cfg.MySQL)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer db.Close()

	if err := persistence.Migrate(db, cfg.MySQL.TablePrefix); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	r := setupRouter(db, cfg)

	// 启动 HTTP 服务与优雅关闭
	srv := &http.Server{Addr: ":" + cfg.Server.Port, Handler: r}

	go func() {
		log.Printf("admin-api %s 启动，监听端口 %s", version, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("admin-api 启动失败: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("admin-api 正在关闭...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("admin-api 关闭异常: %v", err)
	}
	log.Println("admin-api 已关闭")
}
