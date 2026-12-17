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

	"hello-gin/config"
	"hello-gin/internal/database"
	"hello-gin/internal/router"
)

func main() {
	// 配置文件路径可通过 -config 指定，默认 config.yaml
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	port := flag.String("port", "", "服务监听端口（覆盖配置文件）")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 端口优先级：命令行参数 > 配置文件
	if *port != "" {
		cfg.Server.Port = *port
	}

	// 设置 Gin 运行模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化数据库
	db, err := database.New(cfg.MySQL)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer db.Close()

	// 执行迁移
	// if err := database.Migrate(db, cfg.MySQL.TablePrefix); err != nil {
	// 	log.Fatalf("数据库迁移失败: %v", err)
	// }

	// 装配路由
	r := router.SetupRouter(db, cfg.MySQL.TablePrefix, cfg.JWT.Secret, time.Duration(cfg.JWT.ExpireHours)*time.Hour)

	// 创建 HTTP 服务（支持优雅关闭）
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	// 启动服务
	go func() {
		log.Printf("服务启动，监听端口 %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务启动失败: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("正在关闭服务...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("服务关闭异常: %v", err)
	}
	log.Println("服务已关闭")
}
