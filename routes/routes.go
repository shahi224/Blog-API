package routes

import (
	"blog_api/controllers"
	"blog_api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)

	auth := r.Group("/api")

	auth.Use(middleware.AuthMiddleware())
	{
		auth.POST("/posts", controllers.CreatePost)
		auth.GET("/posts", controllers.GetPost)
	}
}
