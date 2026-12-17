package main

import (
	"context"
	"flag"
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

func main() {
	configPath := flag.String("config", "", "可选 YAML 配置文件路径")
	envPath := flag.String("env", "deploy/env/admin-api.env", "环境变量文件路径（不存在则忽略）")
	port := flag.String("port", "", "服务监听端口（覆盖配置）")
	flag.Parse()

	// 1. 加载配置：环境变量 > env 文件 > YAML > 默认值
	if err := config.LoadEnvFile(*envPath); err != nil {
		log.Fatalf("加载环境变量文件失败: %v", err)
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if *port != "" {
		cfg.Server.Port = *port
	}

	gin.SetMode(cfg.Server.Mode)

	// 2. 初始化数据库并执行迁移
	db, err := persistence.New(cfg.MySQL)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer db.Close()

	if err := persistence.Migrate(db, cfg.MySQL.TablePrefix); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 3. 装配依赖与路由（admin 使用独立 JWT 密钥与有效期）
	userRepo := persistence.NewUserRepository(db, cfg.MySQL.TablePrefix)
	userSvc := user.NewService(userRepo)
	r := admin.SetupRouter(
		userSvc,
		cfg.Admin.Username,
		cfg.Admin.Password,
		cfg.JWT.AdminSecret,
		time.Duration(cfg.JWT.AdminExpireHours)*time.Hour,
	)

	// 4. 启动 HTTP 服务与优雅关闭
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
