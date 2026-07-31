// Package payment - 支付模块（黄延中）
// 负责：支付记录管理、微信模拟支付、支付回调处理
// 依赖：order 模块
package payment

import (
	"time"
)

// 赛季前缀（统一 s1）
const SeasonDefault = "s1"

// 支付状态
const (
	StatusPending  = 0 // 待支付
	StatusPaid     = 1 // 已支付
	StatusFailed   = 2 // 失败
	StatusRefunded = 3 // 已退款
)

// 支付方式
const (
	MethodWechat = "wechat"
	MethodAlipay = "alipay"
	MethodMock   = "mock"
)

// Payment 支付记录表
type Payment struct {
	ID               uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID             int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season           string     `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID         string     `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	OrderSeasonID    string     `gorm:"column:order_season_id;type:varchar(32);not null;index" json:"order_season_id"`
	UserSeasonID     string     `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"` // 支付用户
	MerchantSeasonID string     `gorm:"column:merchant_season_id;type:varchar(32);not null;index" json:"merchant_season_id"`
	Amount           float64    `gorm:"column:amount;type:decimal(12,2);not null" json:"amount"`
	Method           string     `gorm:"column:method;type:varchar(20);not null;default:wechat" json:"method"`
	Status           int8       `gorm:"column:status;type:smallint;not null;default:0" json:"status"`
	TransactionID    string     `gorm:"column:transaction_id;type:varchar(64);uniqueIndex:uk_payments_transaction" json:"transaction_id,omitempty"`
	CallbackPayload  string     `gorm:"column:callback_payload;type:text" json:"-"`
	PaidAt           *time.Time `gorm:"column:paid_at;type:timestamp(3)" json:"paid_at,omitempty"`
	RefundedAt       *time.Time `gorm:"column:refunded_at;type:timestamp(3)" json:"refunded_at,omitempty"`
	RefundReason     string     `gorm:"column:refund_reason;type:varchar(255)" json:"refund_reason,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
	UpdatedAt        *time.Time `gorm:"column:updated_at;type:timestamp(3)" json:"updated_at,omitempty"`
}

// TableName 指定表名
func (Payment) TableName() string { return "payments" }
