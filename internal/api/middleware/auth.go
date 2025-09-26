package middleware

import (
	"fmt"
	"net/http"
	"smart-eye-v2/internal/utils"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("smart-eye")
		if err != nil || token == "" {
			fmt.Println("Auth token not found, err:", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		claims, err := utils.JWTValidate(token)
		if err != nil {
			fmt.Println("Auth token validate error, err:", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		c.Set("uid", uint((*claims)["id"].(float64)))
		c.Set("username", (*claims)["username"].(string))
		c.Set("platform", (*claims)["platform"].(string))

		c.Next()
	}
}
