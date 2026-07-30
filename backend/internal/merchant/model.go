// Package merchant - 商家入驻数据模型（黄延中）
// 负责：merchants + merchant_subscriptions 表结构定义
package merchant

import "time"

// 赛季前缀（统一 s1）
const SeasonDefault = "s1"

// 入驻套餐
const (
	PlanStarter    = "starter"    // 入门 ¥99，含 5 个授权席位首年免费
	PlanPro        = "pro"        // 预留
	PlanEnterprise = "enterprise" // 预留
)

// 入驻状态
const (
	StatusPending  = 0 // 待支付
	StatusActive   = 1 // 已生效
	StatusExpired  = 2 // 已过期
	StatusRefunded = 3 // 已退款
)

// 入门套餐定价（与商业模式文档一致）
const StarterPlanAmount = 99.00
const StarterPlanGrantedSeats = 5

// Merchant 商家入驻表（身份与支付信息）
type Merchant struct {
	ID              uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID            int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season          string     `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID        string     `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	UserSeasonID    string     `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"`
	Status          int8       `gorm:"column:status;type:smallint;not null;default:0" json:"status"`
	PaymentSeasonID string     `gorm:"column:payment_season_id;type:varchar(32)" json:"payment_season_id,omitempty"`
	TransactionID   string     `gorm:"column:transaction_id;type:varchar(64)" json:"transaction_id,omitempty"`
	PaidAt          *time.Time `gorm:"column:paid_at;type:timestamp(3)" json:"paid_at,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
	UpdatedAt       *time.Time `gorm:"column:updated_at;type:timestamp(3)" json:"updated_at,omitempty"`
	ExpiredAt       *time.Time `gorm:"column:expired_at;type:timestamp(3)" json:"expired_at,omitempty"`

	// 关联的套餐订阅（应用层维护，非外键）
	Subscription *Subscription `gorm:"-" json:"subscription,omitempty"`
}

// TableName 指定表名
func (Merchant) TableName() string { return "merchants" }

// Subscription 商家套餐订阅表（套餐方案与席位）
type Subscription struct {
	ID            uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID          int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season        string     `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID      string     `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	UserSeasonID  string     `gorm:"column:user_season_id;type:varchar(32);not null;uniqueIndex" json:"user_season_id"`
	Plan          string     `gorm:"column:plan;type:varchar(20);not null;default:starter" json:"plan"`
	Amount        float64    `gorm:"column:amount;type:decimal(12,2);not null;default:99.00" json:"amount"`
	GrantedSeats  int        `gorm:"column:granted_seats;type:int;not null;default:5" json:"granted_seats"`
	SeatsExpireAt *time.Time `gorm:"column:seats_expire_at;type:timestamp(3)" json:"seats_expire_at,omitempty"`
	CreatedAt     time.Time  `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
	UpdatedAt     *time.Time `gorm:"column:updated_at;type:timestamp(3)" json:"updated_at,omitempty"`
}

// TableName 指定表名
func (Subscription) TableName() string { return "merchant_subscriptions" }

// Plan 商家套餐表（4 档阶梯定价）
type Plan struct {
	ID             uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID           int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season         string     `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID       string     `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	Code           string     `gorm:"column:code;type:varchar(20);not null;uniqueIndex" json:"code"`
	Name           string     `gorm:"column:name;type:varchar(20);not null" json:"name"`
	Sort           int        `gorm:"column:sort;type:int;not null;default:0" json:"sort"`
	MinSeats       int        `gorm:"column:min_seats;type:int;not null" json:"min_seats"`
	MaxSeats       int        `gorm:"column:max_seats;type:int;not null" json:"max_seats"`
	UnitPriceYear  float64    `gorm:"column:unit_price_year;type:decimal(10,2);not null" json:"unit_price_year"`
	UnitPriceMonth float64    `gorm:"column:unit_price_month;type:decimal(10,2);not null" json:"unit_price_month"`
	Description    string     `gorm:"column:description;type:varchar(255)" json:"description"`
	Status         int8       `gorm:"column:status;type:smallint;not null;default:1" json:"status"`
	CreatedAt      time.Time  `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"column:updated_at;type:timestamp(3)" json:"updated_at,omitempty"`
}

// TableName 指定表名
func (Plan) TableName() string { return "merchant_plans" }
