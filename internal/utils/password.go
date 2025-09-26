package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// AES加密配置 - 请修改为你的密钥
const (
	AESKey = "SmartEye2024SecretKey32Bytes!!" // 32字节密钥
)

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func CheckPassword(password string, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func EncryptPassword(password string) (string, error) {
	plaintext := []byte(password)

	// 创建AES cipher
	block, err := aes.NewCipher([]byte(AESKey))
	if err != nil {
		return "", err
	}

	// 创建GCM模式（推荐，提供认证加密）
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// 生成随机nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	// 加密
	cipherText := gcm.Seal(nonce, nonce, plaintext, nil)

	// Base64编码
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

func DecryptPassword(encryptedPassword string) (string, error) {
	// Base64解码
	cipherText, err := base64.StdEncoding.DecodeString(encryptedPassword)
	if err != nil {
		return "", err
	}

	// 创建AES cipher
	block, err := aes.NewCipher([]byte(AESKey))
	if err != nil {
		return "", err
	}

	// 创建GCM模式
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// 检查长度
	nonceSize := gcm.NonceSize()
	if len(cipherText) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	// 分离nonce和密文
	nonce, cipherText := cipherText[:nonceSize], cipherText[nonceSize:]

	// 解密
	plainText, err := gcm.Open(nil, nonce, cipherText, nil)
	if err != nil {
		return "", err
	}

	return string(plainText), nil
}
