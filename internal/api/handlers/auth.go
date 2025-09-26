package handlers

import (
	"fmt"
	"net/http"
	"smart-eye-v2/internal/service"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Platform string `json:"platform" binding:"required"`
}

func Login(c *gin.Context) {
	service := service.NewService()
	var loginRequest LoginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key := c.Request.Header.Get("x-key")
	code, msg := service.AuthService().Login(c, loginRequest.Username, loginRequest.Password, loginRequest.Platform, key)
	c.IndentedJSON(http.StatusOK, gin.H{"code": code, "msg": msg})
}

func Logout(c *gin.Context) {
	fmt.Println("Logout")
	fmt.Println(c.Get("uid"))
	fmt.Println(c.Get("username"))
	fmt.Println(c.Get("platform"))
	c.IndentedJSON(http.StatusOK, gin.H{"message": "Hello, World!"})
}
