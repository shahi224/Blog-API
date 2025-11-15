package controllers

import (
	"blog_api/database"
	"blog_api/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreatePost(c *gin.Context) {
	var post models.Post

	if err := c.ShouldBind(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&post)
	c.JSON(http.StatusOK, gin.H{"message": "Post ceated"})
}

func GetPost(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	search := c.Query("search")

	var posts []models.Post

	query := database.DB

	if search != "" {
		query = query.Where("title LIKE ?", "%"+search+"%")
	}

	query.Offset((page - 1) * limit).Limit(limit).Find(&posts)
	c.JSON(http.StatusOK, posts)
}
