package utils

import (
	"crypto/md5"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// PasswordHash generates a bcrypt hash of the password
func PasswordHash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// PasswordVerify compares a bcrypt hashed password with its possible plaintext equivalent
func PasswordVerify(password, hash string) bool {
	// 1. 尝试 Bcrypt 校验 (默认)
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err == nil {
		return true
	}

	// 2. 尝试明文对比 (兼容某些未经加密的老数据)
	if password == hash {
		return true
	}

	// 3. 尝试 MD5 对比 (兼容老 Java 常规的 MD5 加密)
	hashMD5 := fmt.Sprintf("%x", md5.Sum([]byte(password)))
	if hashMD5 == hash {
		return true
	}

	return false
}
