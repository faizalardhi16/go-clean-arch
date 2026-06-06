package router

import (
	"github.com/gin-gonic/gin"
	"github.com/faizalardhi16/go-clean-arch/internal/presentation/handler"
	"github.com/faizalardhi16/go-clean-arch/internal/presentation/middleware"
)

func Setup(health *handler.HealthHandler, users *handler.UserHandler) *gin.Engine {
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS())

	// Health
	r.GET("/health", health.Check)

	// Users API
	v1 := r.Group("/api/v1")
	{
		v1.GET("/users", users.List)
		v1.GET("/users/:id", users.GetByID)
		v1.POST("/users", users.Create)
		v1.PUT("/users/:id", users.Update)
		v1.DELETE("/users/:id", users.Delete)
	}

	return r
}
