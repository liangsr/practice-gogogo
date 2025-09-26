package routes

import (
	"smart-eye-v2/internal/api/handlers"
	"smart-eye-v2/internal/api/middleware"

	"github.com/gin-gonic/gin"
)

func initAuthRoutes(router *gin.Engine) {
	authRouter := router.Group("/auth")
	authRouter.POST("/login", handlers.Login)
	authRouter.POST("/logout", middleware.Auth(), handlers.Logout)
}
