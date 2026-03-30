package handlers

import (
	"gin-learning/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

var users []models.User

func GetAllUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func GetParamId(c *gin.Context) {
	id := c.Param("id")
	name := c.DefaultQuery("name", "kishan")
	c.JSON(http.StatusOK, gin.H{"id": id, "name": name})
}

func AddUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBind(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users = append(users, user)
	c.JSON(http.StatusOK, gin.H{"message": "user created successfully"})
}

func DownloadFile(c *gin.Context) {
	c.FileAttachment("../../file/1.txt", "demo.txt")
}
