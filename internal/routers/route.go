package routers

import (
	"gin-learning/internal/handlers"
	"gin-learning/internal/middlewares"

	"github.com/gin-gonic/gin"
)

func SetRouter(r *gin.Engine) {
	r.GET("/", handlers.GetAllUser)
	r.GET("/:id", handlers.GetParamId)
	r.POST("/", handlers.AddUser)
	r.GET("/download", handlers.DownloadFile)

	r.POST("/auth/signup", handlers.CreateUserHandler)
	r.POST("/auth/login", handlers.LoginUserHandler)
	authGroup := r.Group("/auth")
	authGroup.Use(middlewares.JwtAuth(""))
	{
		authGroup.POST("/user", handlers.GetUserDashboardHandler)
		authGroup.Use(middlewares.RequireRole("admin", "user"))
		authGroup.POST("/admin", handlers.GetAdminDashboardHandler)
	}
}
