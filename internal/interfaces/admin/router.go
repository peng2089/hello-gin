package admin

import (
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/domain/user"
	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/infra/observability"
	"hello-gin/internal/interfaces/admin/handler"
	"hello-gin/internal/interfaces/admin/middleware"
)

// SetupRouter 装配 admin-api 路由
func SetupRouter(userSvc user.Service, adminUsername, adminPassword, jwtSecret string, tokenTTL time.Duration) *gin.Engine {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(observability.RequestID(), observability.Logger(), observability.Recovery())

	r.NoRoute(func(c *gin.Context) { httpx.Error(c, httpx.ErrNotFound) })
	r.NoMethod(func(c *gin.Context) { httpx.Error(c, httpx.ErrMethodNotAllowed) })

	r.GET("/health", func(c *gin.Context) {
		httpx.Success(c, gin.H{"status": "ok"})
	})

	authHandler := handler.NewAuthHandler(adminUsername, adminPassword, jwtSecret, tokenTTL)
	userHandler := handler.NewUserHandler(userSvc)

	v1 := r.Group("/admin/api/v1")
	{
		v1.POST("/login", authHandler.Login)
	}

	v1Auth := v1.Group("")
	v1Auth.Use(middleware.Auth(jwtSecret), middleware.Audit())
	{
		v1Auth.GET("/users", userHandler.List)
	}

	return r
}
