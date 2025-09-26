package utils

import (
	"bytes"
	"crypto/des"
	"encoding/base64"
	"errors"
)

// Encrypt3DES 使用 3DES 加密
func Encrypt3DES(text, secretKey string) (string, error) {
	// 确保密钥长度为 24 字节
	key := padKey([]byte(secretKey), 24)

	// 创建 3DES 加密器
	block, err := des.NewTripleDESCipher(key)
	if err != nil {
		return "", err
	}

	// PKCS7 填充
	paddedData := pkcs7Pad([]byte(text), des.BlockSize)

	// 使用 ECB 模式加密
	encrypted := make([]byte, len(paddedData))
	for i := 0; i < len(paddedData); i += des.BlockSize {
		block.Encrypt(encrypted[i:i+des.BlockSize], paddedData[i:i+des.BlockSize])
	}

	// Base64 编码
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// Decrypt3DES 使用 3DES 解密
func Decrypt3DES(encryptedText, secretKey string) (string, error) {
	// Base64 解码
	encrypted, err := base64.StdEncoding.DecodeString(encryptedText)
	if err != nil {
		return "", err
	}

	// 确保密钥长度为 24 字节
	key := padKey([]byte(secretKey), 24)

	// 创建 3DES 解密器
	block, err := des.NewTripleDESCipher(key)
	if err != nil {
		return "", err
	}

	// 检查数据长度
	if len(encrypted)%des.BlockSize != 0 {
		return "", errors.New("encrypted data is not a multiple of block size")
	}

	// 使用 ECB 模式解密
	decrypted := make([]byte, len(encrypted))
	for i := 0; i < len(encrypted); i += des.BlockSize {
		block.Decrypt(decrypted[i:i+des.BlockSize], encrypted[i:i+des.BlockSize])
	}

	// 去除 PKCS7 填充
	unpadded, err := pkcs7Unpad(decrypted)
	if err != nil {
		return "", err
	}

	return string(unpadded), nil
}

// padKey 确保密钥长度为指定长度
func padKey(key []byte, length int) []byte {
	if len(key) >= length {
		return key[:length]
	}

	padded := make([]byte, length)
	copy(padded, key)

	// 如果密钥长度不足，用 0 填充
	for i := len(key); i < length; i++ {
		padded[i] = 0
	}

	return padded
}

// pkcs7Pad 实现 PKCS7 填充
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

// pkcs7Unpad 去除 PKCS7 填充
func pkcs7Unpad(data []byte) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, errors.New("invalid padding size")
	}

	padding := int(data[length-1])
	if padding > length {
		return nil, errors.New("invalid padding size")
	}

	// 验证填充
	for i := length - padding; i < length; i++ {
		if data[i] != byte(padding) {
			return nil, errors.New("invalid padding")
		}
	}

	return data[:length-padding], nil
}
