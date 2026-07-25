// Package utils - 工具函数集（熊黎）
// 负责：密码哈希、UUID 生成等通用函数
// 提供：HashPassword(), CheckPassword(), GenerateUUID(), SHA256Hex()
// 被依赖：license 模块、auth 模块
package utils

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// bcryptCost 成本因子，推荐 10-12
const bcryptCost = 12

// HashPassword 生成 bcrypt 密码哈希
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword 校验密码与 bcrypt 哈希是否匹配
func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateUUID 生成带连字符的 UUID（36位）
func GenerateUUID() string {
	return uuid.NewString()
}

// SHA256Hex 计算字符串的 SHA-256 十六进制摘要（用于验证码哈希存储）
func SHA256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
