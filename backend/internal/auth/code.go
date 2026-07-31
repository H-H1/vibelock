// Package auth - 邮箱验证码服务（黄延中）
// 负责：验证码生成/发送/校验，邮箱验证码注册与登录
// 安全约束：验证码只存 SHA-256 哈希；60秒重发限制；10分钟过期；一次性使用
package auth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/vibelock/vibelock-backend/internal/user"
	"github.com/vibelock/vibelock-backend/pkg/utils"

	"gorm.io/gorm"
)

// Redis key 前缀
const (
	codeKeyPrefix   = "vibelock:code:"    // 验证码存储：vibelock:code:{type}:{email}
	codeCooldownKey = "vibelock:code:cd:" // 重发冷却：vibelock:code:cd:{type}:{email}
)

// 验证码相关错误
var (
	ErrEmailRegistered    = errors.New("该邮箱已注册，请直接登录")
	ErrEmailNotRegistered = errors.New("该邮箱未注册，请先注册")
	ErrSendTooFrequent    = errors.New("验证码发送过于频繁，请60秒后再试")
	ErrCodeInvalid        = errors.New("验证码错误或已过期")
	ErrEmailSendFailed    = errors.New("邮件发送失败，请检查邮箱地址是否有效")
)

// 验证码类型
const (
	CodeTypeRegister = "register"
	CodeTypeLogin    = "login"
)

const (
	codeTTL            = 10 * time.Minute // 验证码有效期
	codeResendInterval = 60 * time.Second // 重发间隔
)

// 登录方式（写入 login_logs.login_type）
const (
	loginTypePassword  = 1
	loginTypeEmailCode = 2
)

// SendCode 生成验证码并发送邮件
func (s *Service) SendCode(emailAddr, codeType string) error {
	emailAddr = strings.ToLower(strings.TrimSpace(emailAddr))
	if !emailPattern.MatchString(emailAddr) {
		return errors.New("邮箱格式不正确")
	}

	// 1. 按场景校验邮箱注册状态
	var count int64
	s.db.Model(&user.User{}).Where("email = ? AND deleted_at IS NULL", emailAddr).Count(&count)
	switch codeType {
	case CodeTypeRegister:
		if count > 0 {
			return ErrEmailRegistered
		}
	case CodeTypeLogin:
		// 登录即注册：未注册邮箱也允许发送验证码，LoginByCode 会自动创建账号
	default:
		return errors.New("不支持的验证码类型")
	}

	// 2. 60秒重发限制（Redis 冷却键）
	cdKey := codeCooldownKey + codeType + ":" + emailAddr
	exists, _ := s.rdb.Exists(s.ctx, cdKey).Result()
	if exists > 0 {
		return ErrSendTooFrequent
	}

	// 3. 生成 6 位数字验证码，哈希后存入 Redis（10 分钟过期）
	code := generateCode()
	codeKey := codeKeyPrefix + codeType + ":" + emailAddr
	if err := s.rdb.Set(s.ctx, codeKey, utils.SHA256Hex(code), codeTTL).Err(); err != nil {
		return fmt.Errorf("验证码存储失败，请稍后重试")
	}
	// 设置重发冷却键（60 秒过期）
	s.rdb.Set(s.ctx, cdKey, "1", codeResendInterval)

	// 4. debug 模式下输出到服务端日志，方便本地联调（生产模式不输出）
	if s.debug {
		log.Printf("[DEV] verification code for %s (%s): %s", emailAddr, codeType, code)
	}

	// 5. 发送邮件
	subject := "VibeLock 验证码"
	body := buildCodeEmailHTML(code, codeType)
	if err := s.mailer.Send(emailAddr, subject, body); err != nil {
		log.Printf("[EMAIL] send to %s failed: %v", emailAddr, err)
		return ErrEmailSendFailed
	}
	return nil
}

// verifyCode 校验验证码（一次性：校验通过即从 Redis 删除）
func (s *Service) verifyCode(emailAddr, codeType, code string) error {
	codeKey := codeKeyPrefix + codeType + ":" + emailAddr
	hash, err := s.rdb.Get(s.ctx, codeKey).Result()
	if err != nil {
		return ErrCodeInvalid
	}
	if utils.SHA256Hex(code) != hash {
		return ErrCodeInvalid
	}
	// 一次性使用：校验通过立即删除
	s.rdb.Del(s.ctx, codeKey)
	return nil
}

// RegisterByEmail 邮箱验证码注册
// 默认值策略：用户名自动生成（u_xxxxxxxx），密码随机生成（后续可通过邮箱验证码重置），昵称取邮箱前缀
func (s *Service) RegisterByEmail(emailAddr, code, registerIP string) (*user.User, error) {
	emailAddr = strings.ToLower(strings.TrimSpace(emailAddr))
	if !emailPattern.MatchString(emailAddr) {
		return nil, errors.New("邮箱格式不正确")
	}

	var count int64
	s.db.Model(&user.User{}).Where("email = ? AND deleted_at IS NULL", emailAddr).Count(&count)
	if count > 0 {
		return nil, ErrEmailRegistered
	}

	if err := s.verifyCode(emailAddr, CodeTypeRegister, code); err != nil {
		return nil, err
	}

	return s.autoRegister(emailAddr, registerIP)
}

// autoRegister 使用默认值创建用户：自动用户名 + 随机默认密码 + 邮箱前缀昵称
func (s *Service) autoRegister(emailAddr, registerIP string) (*user.User, error) {
	// username := s.generateUsername()
	defaultPassword := utils.GenerateUUID()
	hash, err := utils.HashPassword(defaultPassword)
	if err != nil {
		return nil, err
	}
	nickname := strings.Split(emailAddr, "@")[0]
	if len(nickname) > 50 {
		nickname = nickname[:50]
	}

	now := time.Now()
	uuid := utils.GenID()

	newUser := &user.User{
		UUID:         uuid,
		Season:       user.SeasonDefault,
		SeasonID:     user.SeasonDefault + strconv.FormatInt(uuid, 10),
		UserSeasonID: user.SeasonDefault + strconv.FormatInt(uuid, 10),
		Username:     &emailAddr,
		Email:        &emailAddr,
		PasswordHash: hash,
		Status:       user.StatusNormal,
		RegisterIP:   registerIP,
		RegisterAt:   now,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(newUser).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate") {
				return ErrEmailRegistered
			}
			return err
		}
		return tx.Create(&user.Profile{
			UUID:         utils.GenID(),
			SeasonID:     newUser.SeasonID,
			UserSeasonID: newUser.SeasonID,
			Nickname:     nickname,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return newUser, nil
}

// LoginByCode 邮箱验证码登录，返回 JWT
// 登录即注册：用户不存在时自动创建账号（默认值策略同 RegisterByEmail）
func (s *Service) LoginByCode(emailAddr, code, ip, userAgent string) (string, *user.User, error) {
	emailAddr = strings.ToLower(strings.TrimSpace(emailAddr))

	var u user.User
	err := s.db.Where("email = ? AND deleted_at IS NULL", emailAddr).First(&u).Error
	if err != nil {
		// 用户不存在：校验验证码，通过后自动注册
		if verifyErr := s.verifyCode(emailAddr, CodeTypeLogin, code); verifyErr != nil {
			s.recordLog(nil, emailAddr, ip, userAgent, loginTypeEmailCode, 0, "验证码错误")
			return "", nil, ErrCodeInvalid
		}
		newUser, regErr := s.autoRegister(emailAddr, ip)
		if regErr != nil {
			return "", nil, regErr
		}
		u = *newUser
	} else {
		// 已存在用户：校验验证码
		if verifyErr := s.verifyCode(emailAddr, CodeTypeLogin, code); verifyErr != nil {
			s.recordLog(&u.SeasonID, emailAddr, ip, userAgent, loginTypeEmailCode, 0, "验证码错误")
			return "", nil, verifyErr
		}
	}

	switch u.Status {
	case user.StatusFrozen:
		s.recordLog(&u.SeasonID, emailAddr, ip, userAgent, loginTypeEmailCode, 0, "账号冻结")
		return "", nil, ErrAccountFrozen
	case user.StatusCancelled:
		s.recordLog(&u.SeasonID, emailAddr, ip, userAgent, loginTypeEmailCode, 0, "账号已注销")
		return "", nil, ErrAccountCancelled
	case user.StatusInactive:
		s.recordLog(&u.SeasonID, emailAddr, ip, userAgent, loginTypeEmailCode, 0, "账号未激活")
		return "", nil, ErrAccountInactive
	}

	token, err := s.GenerateToken(u.SeasonID)
	if err != nil {
		return "", nil, err
	}

	now := time.Now()
	s.db.Model(&u).Updates(map[string]interface{}{
		"last_login_at": now,
		"last_login_ip": ip,
	})
	u.LastLoginAt = &now
	s.recordLog(&u.SeasonID, emailAddr, ip, userAgent, loginTypeEmailCode, 1, "")

	return token, &u, nil
}

// generateCode 生成 6 位数字验证码（crypto/rand 安全随机）
func generateCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	return fmt.Sprintf("%06d", n.Int64())
}

// generateUsername 生成默认用户名 u_xxxxxxxx（字母数字，冲突时重试）
func (s *Service) generateUsername() string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	for i := 0; i < 3; i++ {
		var sb strings.Builder
		sb.WriteString("u_")
		for j := 0; j < 8; j++ {
			n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
			sb.WriteByte(letters[n.Int64()])
		}
		username := sb.String()
		var count int64
		s.db.Model(&user.User{}).Where("username = ?", username).Count(&count)
		if count == 0 {
			return username
		}
	}
	// 极端情况兜底：直接用 snowflake id 片段
	return "u_" + utils.GenIDStr()[:10]
}

// buildCodeEmailHTML 验证码邮件模板
func buildCodeEmailHTML(code, codeType string) string {
	scene := "登录"
	if codeType == CodeTypeRegister {
		scene = "注册"
	}
	return fmt.Sprintf(`<div style="max-width:480px;margin:0 auto;padding:32px;font-family:'PingFang SC','Microsoft YaHei',sans-serif;background:#0a0f1c;border-radius:12px;">
  <h2 style="color:#00ff88;margin:0 0 16px;">VibeLock</h2>
  <p style="color:#e8edf5;font-size:14px;">您正在进行%s操作，验证码为：</p>
  <p style="font-size:32px;font-weight:bold;letter-spacing:8px;color:#00ff88;margin:24px 0;">%s</p>
  <p style="color:#a8b3c7;font-size:13px;">验证码 10 分钟内有效，请勿泄露给他人。如非本人操作，请忽略此邮件。</p>
</div>`, scene, code)
}
