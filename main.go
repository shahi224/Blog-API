package main

import (
	"blog_api/database"
	"blog_api/models"
	"blog_api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	database.ConnectDB()

	database.DB.AutoMigrate(&models.User{}, &models.Post{})

	routes.SetupRoutes(r)

	r.Run(":8080")
}
