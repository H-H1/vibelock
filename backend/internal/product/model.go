// Package product - 商品模块（黄延中）
// 负责：商品 CRUD、上下架、安装包管理、商品搜索
// 提供：GET /products, GET /products/:id, POST /products, PUT /products/:id, DELETE /products/:id
//
//	POST /products/:id/packages, GET /products/:id/packages
//
// 依赖：user 模块（商家身份验证）
package product

import (
	"time"

	"gorm.io/gorm"
)

// 赛季前缀（与 users 表一致，统一 s1，剥离前 2 字符即为 uuid）
const SeasonDefault = "s1"

// 商品状态
const (
	StatusDraft         = 0 // 草稿
	StatusPendingReview = 1 // 待审核
	StatusPublished     = 2 // 已上架
	StatusUnpublished   = 3 // 已下架
	StatusBanned        = 4 // 已封禁
)

// 授权类型
const (
	LicensePermanent = 1 // 永久
	LicenseYearly    = 2 // 按年
	LicenseMonthly   = 3 // 按月
)

// 商品分类
const (
	CategoryEfficiency = "efficiency" // 效率工具
	CategoryData       = "data"       // 数据处理
	CategoryAI         = "ai"         // AI工具
	CategoryOffice     = "office"     // 办公
	CategoryOther      = "other"      // 其他
)

// 安装包状态
const (
	PackageStatusActive     = 0 // 正常
	PackageStatusDeprecated = 1 // 已弃用
	PackageStatusDeleted    = 2 // 已删除
)

// Product 商品表
// 注意：ID 绝不对外暴露，前端一律使用 season_id
type Product struct {
	ID                  uint64         `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID                int64          `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season              string         `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID            string         `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	UserSeasonID        string         `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"` // 发布商品的商家用户
	Name                string         `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Subtitle            string         `gorm:"column:subtitle;type:varchar(255)" json:"subtitle,omitempty"`
	Description         string         `gorm:"column:description;type:text" json:"description,omitempty"`
	Category            string         `gorm:"column:category;type:varchar(32);not null;default:other" json:"category"`
	Tags                *string        `gorm:"column:tags;type:jsonb" json:"tags,omitempty"` // JSON 数组字符串
	CoverImage          string         `gorm:"column:cover_image;type:varchar(255)" json:"cover_image,omitempty"`
	Images              *string        `gorm:"column:images;type:jsonb" json:"images,omitempty"` // JSON 数组字符串
	SystemRequirements  string         `gorm:"column:system_requirements;type:text" json:"system_requirements,omitempty"`
	Changelog           string         `gorm:"column:changelog;type:text" json:"changelog,omitempty"`
	Price               float64        `gorm:"column:price;type:decimal(12,2);not null;default:0" json:"price"`
	LicenseType         int8           `gorm:"column:license_type;type:smallint;not null;default:1" json:"license_type"`
	LicenseDurationDays *int           `gorm:"column:license_duration_days" json:"license_duration_days,omitempty"`
	MaxDevices          int            `gorm:"column:max_devices;type:int;not null;default:1" json:"max_devices"`
	RenewalPrice        *float64       `gorm:"column:renewal_price;type:decimal(12,2)" json:"renewal_price,omitempty"`
	SalesCount          int            `gorm:"column:sales_count;type:int;not null;default:0" json:"sales_count"`
	Rating              float64        `gorm:"column:rating;type:decimal(3,2);not null;default:0" json:"rating"`
	Status              int8           `gorm:"column:status;type:smallint;not null;default:0" json:"status"`
	ReviewRemark        string         `gorm:"column:review_remark;type:varchar(500)" json:"review_remark,omitempty"` // 审核意见（拒绝原因 / 通过备注）
	SortWeight          int            `gorm:"column:sort_weight;type:int;not null;default:0" json:"sort_weight"`
	CreatedAt           time.Time      `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
	UpdatedAt           *time.Time     `gorm:"column:updated_at;type:timestamp(3)" json:"updated_at,omitempty"`
	DeletedAt           gorm.DeletedAt `gorm:"column:deleted_at;type:timestamp(3);index" json:"-"`

	Packages []ProductPackage `gorm:"-" json:"packages,omitempty"`
}

// TableName 指定表名
func (Product) TableName() string { return "products" }

// ProductPackage 安装包表
type ProductPackage struct {
	ID              uint64     `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID            int64      `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	Season          string     `gorm:"column:season;type:varchar(2);not null;default:s1" json:"season"`
	SeasonID        string     `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	ProductSeasonID string     `gorm:"column:product_season_id;type:varchar(32);not null;index" json:"product_season_id"`
	UserSeasonID    string     `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"` // 商品所属用户（继承自 products）
	Version         string     `gorm:"column:version;type:varchar(32);not null" json:"version"`
	FilePath        string     `gorm:"column:file_path;type:varchar(512);not null" json:"file_path"`
	FileSize        int64      `gorm:"column:file_size;type:bigint;not null;default:0" json:"file_size"`
	Checksum        string     `gorm:"column:checksum;type:varchar(64);not null" json:"checksum"`
	Changelog       string     `gorm:"column:changelog;type:text" json:"changelog,omitempty"`
	DownloadCount   int        `gorm:"column:download_count;type:int;not null;default:0" json:"download_count"`
	Status          int8       `gorm:"column:status;type:smallint;not null;default:0" json:"status"`
	IsLatest        bool       `gorm:"column:is_latest;type:boolean;not null;default:false" json:"is_latest"`
	CreatedAt       time.Time  `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
	UpdatedAt       *time.Time `gorm:"column:updated_at;type:timestamp(3)" json:"updated_at,omitempty"`
}

// TableName 指定表名
func (ProductPackage) TableName() string { return "product_packages" }

// ReviewLog 审核记录表
// 每次管理员审核（通过/拒绝）均写入一条记录，便于商家追溯
type ReviewLog struct {
	ID              uint64    `gorm:"column:id;primaryKey;autoIncrement" json:"-"`
	UUID            int64     `gorm:"column:uuid;type:bigint;uniqueIndex" json:"uuid"`
	SeasonID        string    `gorm:"column:season_id;type:varchar(32);uniqueIndex" json:"season_id"`
	ProductSeasonID string    `gorm:"column:product_season_id;type:varchar(32);not null;index" json:"product_season_id"` // 被审核商品
	UserSeasonID    string    `gorm:"column:user_season_id;type:varchar(32);not null;index" json:"user_season_id"`       // 被审核商品的商家用户
	AdminSeasonID   string    `gorm:"column:admin_season_id;type:varchar(32);not null" json:"admin_season_id"`           // 审核管理员
	Action          string    `gorm:"column:action;type:varchar(10);not null" json:"action"`                             // approve / reject
	Reason          string    `gorm:"column:reason;type:varchar(500)" json:"reason,omitempty"`                           // 审核意见
	CreatedAt       time.Time `gorm:"column:created_at;type:timestamp(3);not null" json:"created_at"`
}

// TableName 指定表名
func (ReviewLog) TableName() string { return "review_logs" }
