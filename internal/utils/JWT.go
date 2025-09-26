package utils

import (
	"fmt"
	"smart-eye-v2/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func JWTGenerate(uid uint, username string, platform string) (string, error) {
	expired, err := time.ParseDuration(config.GetConfig().Auth.Expired)
	if err != nil {
		return "", err
	}

	JWT := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       uid,
		"username": username,
		"platform": platform,
		"exp":      time.Now().Add(expired).Unix(),
	})

	return JWT.SignedString([]byte(config.GetConfig().Auth.Key))
}

func JWTValidate(tokenString string) (*jwt.MapClaims, error) {
	// 解析并验证 token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.GetConfig().Auth.Key), nil
	})

	if err != nil {
		return nil, err
	}

	// 检查 token 是否有效
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return &claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}
