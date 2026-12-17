package mini

import (
	"time"

	"github.com/gin-gonic/gin"

	"hello-gin/internal/infra/httpx"
	"hello-gin/internal/infra/observability"
	"hello-gin/internal/interfaces/mini/handler"
	"hello-gin/internal/interfaces/mini/middleware"
)

// SetupRouter 装配 mini-api 路由
func SetupRouter(userSvc handler.UserService, jwtSecret string, tokenTTL time.Duration) *gin.Engine {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(observability.RequestID(), observability.Logger(), observability.Recovery())

	r.NoRoute(func(c *gin.Context) { httpx.Error(c, httpx.ErrNotFound) })
	r.NoMethod(func(c *gin.Context) { httpx.Error(c, httpx.ErrMethodNotAllowed) })

	r.GET("/health", func(c *gin.Context) {
		httpx.Success(c, gin.H{"status": "ok"})
	})

	authHandler := handler.NewAuthHandler(userSvc, jwtSecret, tokenTTL)
	userHandler := handler.NewUserHandler(userSvc)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/register", authHandler.Register)
		v1.POST("/login", authHandler.Login)
	}

	v1Auth := v1.Group("")
	v1Auth.Use(middleware.Auth(jwtSecret))
	{
		v1Auth.GET("/profile", userHandler.Profile)
	}

	return r
}
