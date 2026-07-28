// Package utils - 工具函数集（熊黎）
// 负责：密码哈希、Snowflake ID 生成等通用函数
// 提供：HashPassword(), CheckPassword(), GenerateUUID(), GenID(), GenIDStr(), SHA256Hex()
// 被依赖：license 模块、auth 模块
package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strconv"
	"sync"

	"github.com/H-H1/snowflakeid"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// bcryptCost 成本因子，推荐 10-12
const bcryptCost = 12

var (
	idGen     *snowflakeid.ShardPool
	idGenOnce sync.Once
)

// initSnowflake 初始化 Snowflake ID 生成器（懒加载，全局单例）
func initSnowflake() {
	idGenOnce.Do(func() {
		sf, err := snowflakeid.NewSnowflakeAuto()
		if err != nil {
			log.Fatalf("init snowflake failed: %v", err)
		}
		pool, err := snowflakeid.NewShardPool(sf.MachineID())
		if err != nil {
			log.Fatalf("init snowflake shard pool failed: %v", err)
		}
		idGen = pool
	})
}

// GenID 生成全局唯一 Snowflake ID（int64）
// 并发安全：首次调用自动初始化，后续直接复用
func GenID() int64 {
	initSnowflake()
	id, err := idGen.NextID(0)
	if err != nil {
		log.Fatalf("generate snowflake id failed: %v", err)
	}
	return id
}

// GenIDStr 生成全局唯一 ID 的字符串形式（十进制）
// 示例: "7456231890456781234"
func GenIDStr() string {
	return strconv.FormatInt(GenID(), 10)
}

// GenSeasonID 生成赛季 ID：前缀（如 "s1"）+ Snowflake ID
// 示例: "s17456231890456781234"
func GenSeasonID(season string) string {
	return fmt.Sprintf("%s%d", season, GenID())
}

// ParseSeasonID 解析赛季 ID，拆分为赛季前缀和 Snowflake ID
// "s17456231890456781234" -> season="s1", id=7456231890456781234
func ParseSeasonID(raw string) (season string, id int64, err error) {
	if len(raw) < 2 {
		return "", 0, errors.New("invalid season id: too short")
	}
	season = raw[:2]
	id, err = strconv.ParseInt(raw[2:], 10, 64)
	if err != nil {
		return "", 0, fmt.Errorf("invalid season id: %w", err)
	}
	return
}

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

// GenerateUUID 生成带连字符的 UUID v4（36位）
// 用途：默认密码等非 ID 场景的随机字符串生成
func GenerateUUID() string {
	return uuid.NewString()
}

// SHA256Hex 计算字符串的 SHA-256 十六进制摘要（用于验证码哈希存储）
func SHA256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
