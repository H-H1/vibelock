// Package user - 用户数据模型（黄延中）
// 负责：users / user_profiles / user_oauths / login_logs / verification_codes 表结构定义
// 字段类型兼容 PostgreSQL 与 MySQL（smallint/timestamp(3) 两者通用）
// 被依赖：auth 模块、user 模块、admin 模块
package user

import "time"

// 用户状态
const (
	StatusInactive  = 0 // 未激活
	StatusNormal    = 1 // 正常
	StatusFrozen    = 2 // 冻结
	StatusCancelled = 3 // 已注销
)

// 赛季常量
const (
	SeasonDefault = "s1" // 默认赛季标识
)

// User 核心用户表
// 注意：ID 绝不对外暴露，前端一律使用 UUID
type User struct {
	ID           uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID         int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season       string     `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID     string     `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	UserSeasonID string     `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"` // = season_id，统一索引
	Username     *string    `gorm:"column:username;type:varchar(32);uniqueIndex" json:"username,omitempty"`
	Email        *string    `gorm:"column:email;type:varchar(100);uniqueIndex" json:"email,omitempty"`
	CountryCode  string     `gorm:"column:country_code;type:varchar(8);default:+86" json:"country_code,omitempty"`
	Phone        *string    `gorm:"column:phone;type:varchar(20);uniqueIndex:uk_users_phone" json:"phone,omitempty"`
	PasswordHash string     `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	Status       int8       `gorm:"column:status;type:smallint;not null;default:0" json:"status"`
	IsAdmin      bool       `gorm:"column:is_admin;type:boolean;not null;default:false" json:"is_admin"` // 平台管理员（可进入商品审核后台）
	RegisterIP   string     `gorm:"column:register_ip;type:varchar(45)" json:"-"`
	RegisterAt   time.Time  `gorm:"column:register_at;type:timestamp(3);not null" json:"register_at"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at;type:timestamp(3)" json:"last_login_at,omitempty"`
	LastLoginIP  string     `gorm:"column:last_login_ip;type:varchar(45)" json:"-"`
	DeletedAt    *time.Time `gorm:"column:deleted_at;type:timestamp(3)" json:"-"`

	Profile *Profile `gorm:"-" json:"profile,omitempty"`
}

// TableName 指定表名
func (User) TableName() string { return "users" }

// Profile 用户扩展信息表
type Profile struct {
	ID           uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID         int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	SeasonID     string     `gorm:"column:season_id;type:varchar(32);uniqueIndex;not null" json:"-"`
	UserSeasonID string     `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"` // 所属用户
	Nickname     string     `gorm:"column:nickname;type:varchar(50)" json:"nickname"`
	AvatarURL    string     `gorm:"column:avatar_url;type:varchar(255)" json:"avatar_url"`
	Gender       int8       `gorm:"column:gender;type:smallint;not null;default:0" json:"gender"`
	Birthday     *time.Time `gorm:"column:birthday;type:date" json:"birthday,omitempty"`
	Bio          string     `gorm:"column:bio;type:text" json:"bio"`
	Extra        *string    `gorm:"column:extra;type:jsonb" json:"extra,omitempty"`
	UpdatedAt    *time.Time `gorm:"column:updated_at;type:timestamp(3)" json:"-"`
}

// TableName 指定表名
func (Profile) TableName() string { return "user_profiles" }

// OAuth 第三方登录关联表
type OAuth struct {
	ID             uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID           int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	SeasonID       string     `gorm:"column:season_id;type:varchar(32);index;not null" json:"-"`
	UserSeasonID   string     `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"` // 所属用户
	Provider       string     `gorm:"column:provider;type:varchar(20);uniqueIndex:uk_oauth_provider_user;not null" json:"provider"`
	ProviderUserID string     `gorm:"column:provider_user_id;type:varchar(100);uniqueIndex:uk_oauth_provider_user;not null" json:"-"`
	AccessToken    string     `gorm:"column:access_token;type:text" json:"-"`
	RefreshToken   string     `gorm:"column:refresh_token;type:text" json:"-"`
	ExpiresAt      *time.Time `gorm:"column:expires_at;type:timestamp(3)" json:"-"`
	BindAt         time.Time  `gorm:"column:bind_at;type:timestamp(3);not null" json:"bind_at"`
}

// TableName 指定表名
func (OAuth) TableName() string { return "user_oauths" }

// LoginLog 登录日志/风控表
type LoginLog struct {
	ID              uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UUID            int64     `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	SeasonID        *string   `gorm:"column:season_id;type:varchar(32);index" json:"season_id,omitempty"`
	UserSeasonID    *string   `gorm:"column:user_season_id;type:varchar(32);index" json:"user_season_id,omitempty"` // 登录用户
	LoginType       int8      `gorm:"column:login_type;type:smallint;not null;default:1" json:"login_type"`
	UsernameOrPhone string    `gorm:"column:username_or_phone;type:varchar(100)" json:"username_or_phone"`
	IP              string    `gorm:"column:ip;type:varchar(45)" json:"ip"`
	UserAgent       string    `gorm:"column:user_agent;type:varchar(255)" json:"user_agent"`
	Status          int8      `gorm:"column:status;type:smallint;not null;default:0" json:"status"`
	FailedReason    string    `gorm:"column:failed_reason;type:varchar(50)" json:"failed_reason,omitempty"`
	CreatedAt       time.Time `gorm:"column:created_at;type:timestamp(3);not null;index" json:"created_at"`
}

// TableName 指定表名
func (LoginLog) TableName() string { return "login_logs" }

// VerificationCode 验证码表（code 存 SHA-256 哈希，不存明文）
type VerificationCode struct {
	ID           uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UUID         int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	UserSeasonID *string    `gorm:"column:user_season_id;type:varchar(32);index" json:"user_season_id,omitempty"` // 关联用户
	Identifier   string     `gorm:"column:identifier;type:varchar(100);not null;index:idx_verify_identifier" json:"identifier"`
	CodeHash     string     `gorm:"column:code_hash;type:char(64);not null" json:"-"`
	Type         string     `gorm:"column:type;type:varchar(20);not null;index:idx_verify_identifier" json:"type"`
	ExpiresAt    time.Time  `gorm:"column:expires_at;type:timestamp(3);not null" json:"expires_at"`
	UsedAt       *time.Time `gorm:"column:used_at;type:timestamp(3);index:idx_verify_identifier" json:"used_at,omitempty"`
	CreatedAt    time.Time  `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
}

// TableName 指定表名
func (VerificationCode) TableName() string { return "verification_codes" }
