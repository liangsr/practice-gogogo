package main

import (
	"fmt"
	"os"
	"smart-eye-v2/internal/api/routes"
	"smart-eye-v2/internal/config"
	"smart-eye-v2/internal/constants"
	"smart-eye-v2/internal/repository"
	"smart-eye-v2/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = constants.EnvDev // 默认开发环境
	}

	config, err := config.Load(env)
	if err != nil {
		fmt.Println("Failed to load config: ", err)
		panic(err)
	}

	if constants.EnvDev == env {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	if constants.EnvDev == env {
		router.SetTrustedProxies([]string{
			"192.168.0.0/16",
			"10.0.0.0/8",
			"172.16.0.0/12",
			"127.0.0.0/8",
		})
	} else {
		router.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	}

	router.ForwardedByClientIP = true

	repository.InitDatabase(config.DB)

	logger.Init(config.Logger.Categories, config.Logger.Options)

	routes.InitRoutes(router)

	router.Run(":" + config.Server.Port)
}
