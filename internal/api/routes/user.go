package routes

import (
	"smart-eye-v2/internal/api/middleware"

	"github.com/gin-gonic/gin"
)

func initUserRoutes(router *gin.Engine) {
	userRouter := router.Group("/user", middleware.Auth())
	userRouter.GET("/")
	userRouter.GET("/:id")
	userRouter.POST("/")
	userRouter.PUT("/:id")
	userRouter.DELETE("/:id")
	userRouter.POST("/registerJPush")
}
