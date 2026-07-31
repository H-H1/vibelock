// Package auth - 认证服务（黄延中）
// 负责：注册、登录、JWT 签发与校验、登录日志记录
// 被依赖：auth handler、middleware
package auth

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/vibelock/vibelock-backend/internal/user"
	"github.com/vibelock/vibelock-backend/pkg/email"
	"github.com/vibelock/vibelock-backend/pkg/utils"
	"gorm.io/gorm"
)

// 业务错误
var (
	ErrIdentifierExists  = errors.New("用户名/邮箱/手机号已被注册")
	ErrInvalidCredential = errors.New("用户名或密码错误")
	ErrAccountFrozen     = errors.New("账号已被冻结，请联系客服")
	ErrAccountCancelled  = errors.New("账号已注销")
	ErrAccountInactive   = errors.New("账号未激活")
	ErrUserNotFound      = errors.New("用户不存在")
)

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	phonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)
)

// Service 认证服务
type Service struct {
	db         *gorm.DB
	rdb        *redis.Client
	ctx        context.Context
	jwtSecret  []byte
	jwtExpireH int
	// dummyHash 防用户枚举：用户不存在时也执行一次等耗时的 bcrypt 比较
	dummyHash string
	mailer    *email.Sender
	debug     bool
}

// NewService 创建认证服务
func NewService(db *gorm.DB, rdb *redis.Client, jwtSecret string, jwtExpireH int, mailer *email.Sender, debug bool) *Service {
	hash, _ := utils.HashPassword("timing-safe-dummy-password")
	return &Service{
		db:         db,
		rdb:        rdb,
		ctx:        context.Background(),
		jwtSecret:  []byte(jwtSecret),
		jwtExpireH: jwtExpireH,
		dummyHash:  hash,
		mailer:     mailer,
		debug:      debug,
	}
}

// Login 用户登录，返回 JWT
func (s *Service) Login(p *LoginParams, ip, userAgent string) (string, *user.User, error) {
	identifier := strings.TrimSpace(p.Identifier)

	// 1. 按标识类型查找用户（自动识别邮箱/手机号/用户名）
	var u user.User
	query := s.db.Where("deleted_at IS NULL")
	switch {
	case strings.Contains(identifier, "@"):
		query = query.Where("email = ?", strings.ToLower(identifier))
	case phonePattern.MatchString(identifier):
		query = query.Where("phone = ?", identifier)
	default:
		query = query.Where("username = ?", identifier)
	}
	found := query.First(&u).Error == nil

	// 2. 防用户枚举：无论用户是否存在，都执行相同耗时的 bcrypt 比较
	passwordHash := s.dummyHash
	if found {
		passwordHash = u.PasswordHash
	}
	passwordOK := utils.CheckPassword(p.Password, passwordHash)

	// 3. 统一失败口径，不泄露"用户不存在"还是"密码错误"
	if !found || !passwordOK {
		s.recordLog(nil, identifier, ip, userAgent, 1, 0, "用户名或密码错误")
		return "", nil, ErrInvalidCredential
	}

	// 4. 状态检查
	switch u.Status {
	case user.StatusFrozen:
		s.recordLog(&u.SeasonID, identifier, ip, userAgent, 1, 0, "账号冻结")
		return "", nil, ErrAccountFrozen
	case user.StatusCancelled:
		s.recordLog(&u.SeasonID, identifier, ip, userAgent, 1, 0, "账号已注销")
		return "", nil, ErrAccountCancelled
	case user.StatusInactive:
		s.recordLog(&u.SeasonID, identifier, ip, userAgent, 1, 0, "账号未激活")
		return "", nil, ErrAccountInactive
	}

	// 5. 签发 JWT（claims 只放 season_id）
	token, err := s.GenerateToken(u.SeasonID)
	if err != nil {
		return "", nil, err
	}

	// 6. 更新最后登录信息 + 记录成功日志
	now := time.Now()
	s.db.Model(&u).Updates(map[string]interface{}{
		"last_login_at": now,
		"last_login_ip": ip,
	})
	u.LastLoginAt = &now
	s.recordLog(&u.SeasonID, identifier, ip, userAgent, 1, 1, "")

	return token, &u, nil
}

// GenerateToken 签发 JWT（season_id 存入 claims）
func (s *Service) GenerateToken(seasonID string) (string, error) {
	claims := jwt.MapClaims{
		"season_id": seasonID,
		"exp":       time.Now().Add(time.Duration(s.jwtExpireH) * time.Hour).Unix(),
		"iat":       time.Now().Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
}

// ParseToken 校验 JWT，返回用户 season_id
func (s *Service) ParseToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return "", errors.New("token 无效或已过期")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("token claims 解析失败")
	}
	seasonID, _ := claims["season_id"].(string)
	if seasonID == "" {
		return "", errors.New("token 缺少 season_id")
	}
	return seasonID, nil
}

// GetUserBySeasonID 按 season_id 查询用户（含资料），排除软删除
func (s *Service) GetUserBySeasonID(seasonID string) (*user.User, error) {
	var u user.User
	err := s.db.Where("season_id = ? AND deleted_at IS NULL", seasonID).
		First(&u).Error
	if err != nil {
		return nil, ErrUserNotFound
	}
	// 手动加载 Profile（不依赖 GORM 关联）
	var p user.Profile
	if err := s.db.Where("season_id = ?", seasonID).First(&p).Error; err == nil {
		u.Profile = &p
	}
	return &u, nil
}

// recordLog 异步写登录日志，不阻塞主流程
// loginType：1-密码 2-邮箱验证码 3-OAuth
func (s *Service) recordLog(userID *string, identifier, ip, userAgent string, loginType, status int8, failedReason string) {
	log := user.LoginLog{
		UUID:            utils.GenID(),
		SeasonID:        userID,
		UserSeasonID:    userID,
		LoginType:       loginType,
		UsernameOrPhone: identifier,
		IP:              ip,
		UserAgent:       userAgent,
		Status:          status,
		FailedReason:    failedReason,
		CreatedAt:       time.Now(),
	}
	go s.db.Create(&log)
}
