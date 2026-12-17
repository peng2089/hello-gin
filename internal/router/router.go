package router

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/handler"
	"hello-gin/internal/middleware"
	"hello-gin/internal/repository"
	"hello-gin/internal/service"
)

// SetupRouter 装配依赖并注册路由
// db 由外部注入，便于测试与复用
func SetupRouter(db *sql.DB, tablePrefix, jwtSecret string, jwtTTL time.Duration) *gin.Engine {
	// 依赖装配：repository -> service -> handler
	userRepo := repository.NewUserRepository(db, tablePrefix)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc, jwtSecret, jwtTTL)

	r := gin.New()
	// 全局中间件：RequestID -> Logger -> Recovery
	r.Use(middleware.RequestID(), middleware.Logger(), middleware.Recovery())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		v1.POST("/register", userHandler.Register)
		v1.POST("/login", userHandler.Login)
	}

	// 需要鉴权的路由组
	v1Auth := v1.Group("")
	v1Auth.Use(middleware.Auth(jwtSecret))
	{
		v1Auth.GET("/profile", userHandler.Profile)
	}

	return r
}
