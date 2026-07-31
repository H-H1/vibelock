// Package order - 订单模块（黄延中）
// 负责：订单创建/支付/续费/退款、订单状态管理
// 提供：POST /orders, GET /orders, GET /orders/:id, POST /orders/:id/pay, POST /orders/:id/renew
// 依赖：product 模块（商品信息）, payment 模块（支付）, license 模块（支付后生成授权码）
package order

import (
	"time"

	"gorm.io/gorm"
)

// 赛季前缀（统一 s1）
const SeasonDefault = "s1"

// 订单状态
const (
	StatusPending   = 0 // 待支付
	StatusPaid      = 1 // 已支付
	StatusActivated = 2 // 已激活
	StatusExpired   = 3 // 已过期
	StatusRefunded  = 4 // 已退款
	StatusCancelled = 5 // 已取消
)

// Order 订单表
// 注意：ID 绝不对外暴露，前端一律使用 season_id
type Order struct {
	ID                  uint64         `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID                int64          `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season              string         `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID            string         `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	ProductSeasonID     string         `gorm:"column:product_season_id;type:varchar(32);not null;index" json:"product_season_id"`
	MerchantSeasonID    string         `gorm:"column:merchant_season_id;type:varchar(32);not null;index" json:"merchant_season_id"`
	UserSeasonID        string         `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"` // 买家用户
	ProductName         string         `gorm:"column:product_name;type:varchar(128);not null" json:"product_name"`
	ProductCover        string         `gorm:"column:product_cover;type:varchar(255)" json:"product_cover,omitempty"`
	UnitPrice           float64        `gorm:"column:unit_price;type:decimal(12,2);not null" json:"unit_price"`
	Quantity            int            `gorm:"column:quantity;type:int;not null;default:1" json:"quantity"`
	TotalAmount         float64        `gorm:"column:total_amount;type:decimal(12,2);not null" json:"total_amount"`
	LicenseType         int8           `gorm:"column:license_type;type:smallint;not null" json:"license_type"`
	LicenseDurationDays *int           `gorm:"column:license_duration_days" json:"license_duration_days,omitempty"`
	MaxDevices          int            `gorm:"column:max_devices;type:int;not null;default:1" json:"max_devices"`
	Status              int8           `gorm:"column:status;type:smallint;not null;default:0" json:"status"`
	PaidAt              *time.Time     `gorm:"column:paid_at;type:timestamp(3)" json:"paid_at,omitempty"`
	LicenseExpiresAt    *time.Time     `gorm:"column:license_expires_at;type:timestamp(3)" json:"license_expires_at,omitempty"`
	CancelledAt         *time.Time     `gorm:"column:cancelled_at;type:timestamp(3)" json:"cancelled_at,omitempty"`
	RefundedAt          *time.Time     `gorm:"column:refunded_at;type:timestamp(3)" json:"refunded_at,omitempty"`
	RenewFromOrderID    *string        `gorm:"column:renew_from_order_id;type:varchar(32)" json:"renew_from_order_id,omitempty"`
	PaymentMethod       string         `gorm:"column:payment_method;type:varchar(20)" json:"payment_method,omitempty"`
	LicenseCode         string         `gorm:"column:license_code;type:varchar(64);index" json:"license_code,omitempty"`
	CreatedAt           time.Time      `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
	UpdatedAt           *time.Time     `gorm:"column:updated_at;type:timestamp(3)" json:"updated_at,omitempty"`
	DeletedAt           gorm.DeletedAt `gorm:"column:deleted_at;type:timestamp(3);index" json:"-"`
}

// TableName 指定表名
func (Order) TableName() string { return "orders" }
