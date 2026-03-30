package handlers

import (
	"fmt"
	"gin-learning/internal/utils"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

type UserProfile struct {
	Id       int      `json:"id"`
	Name     string   `json:"name"`
	Age      int      `json:"age"`
	Roles    []string `json:"roles"`
	Password string   `json:"password"`
}

var (
	mu       sync.Mutex
	Id       int = 1
	userData     = make(map[int]UserProfile)
)

func CreateUserHandler(c *gin.Context) {
	var user UserProfile
	if err := c.ShouldBind(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	mu.Lock()
	defer mu.Unlock()

	user.Id = Id
	userData[Id] = user
	Id++

	c.JSON(http.StatusOK, gin.H{
		"message": "user created successfully",
	})
}

func LoginUserHandler(c *gin.Context) {
	var user UserProfile
	if err := c.ShouldBind(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, exists := userData[user.Id]; !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user not found"})
		return
	}

	userData := userData[user.Id]
	if userData.Password != user.Password {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id or password mismatch"})
		return
	}

	token, err := utils.GenerateJwtToken(fmt.Sprint(userData.Id), strings.Join(userData.Roles, " "), "")
	println(strings.Join(user.Roles, " "))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logged in successfully",
		"token":   token,
	})
}

func GetUserDashboardHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Congo, Only logged user can see this msg",
	})
}

func GetAdminDashboardHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Congo, Only admin can see this msg",
	})
}
