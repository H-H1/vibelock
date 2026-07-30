// Package product - 商品服务（黄延中）
// 负责：商品 CRUD、搜索、分页、安装包管理
package product

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/vibelock/vibelock-backend/pkg/utils"
	"gorm.io/gorm"
)

// 业务错误
var (
	ErrProductNotFound = errors.New("商品不存在")
	ErrNoPermission    = errors.New("无权操作此商品")
	ErrPackageNotFound = errors.New("安装包不存在")
)

// Service 商品服务
type Service struct {
	db *gorm.DB
}

// NewService 创建商品服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// genSeasonID 生成赛季 ID：s1 + Snowflake
func genSeasonID() (int64, string) {
	uuid := utils.GenID()
	return uuid, SeasonDefault + strconv.FormatInt(uuid, 10)
}

// CreateProductParams 创建商品参数
type CreateProductParams struct {
	Name                string   `json:"name"`
	Subtitle            string   `json:"subtitle"`
	Description         string   `json:"description"`
	Category            string   `json:"category"`
	CoverImage          string   `json:"cover_image"`
	SystemRequirements  string   `json:"system_requirements"`
	Price               float64  `json:"price"`
	LicenseType         int8     `json:"license_type"`
	LicenseDurationDays *int     `json:"license_duration_days"`
	MaxDevices          int      `json:"max_devices"`
	RenewalPrice        *float64 `json:"renewal_price"`
}

// CreateProduct 发布商品
func (s *Service) CreateProduct(merchantSeasonID string, p *CreateProductParams) (*Product, error) {
	if strings.TrimSpace(p.Name) == "" {
		return nil, errors.New("商品名称不能为空")
	}
	if p.Category == "" {
		p.Category = CategoryOther
	}
	if p.MaxDevices <= 0 {
		p.MaxDevices = 1
	}

	uuid, seasonID := genSeasonID()
	now := time.Now()
	product := &Product{
		UUID:                uuid,
		Season:              SeasonDefault,
		SeasonID:            seasonID,
		MerchantSeasonID:    merchantSeasonID,
		Name:                p.Name,
		Subtitle:            p.Subtitle,
		Description:         p.Description,
		Category:            p.Category,
		CoverImage:          p.CoverImage,
		SystemRequirements:  p.SystemRequirements,
		Price:               p.Price,
		LicenseType:         p.LicenseType,
		LicenseDurationDays: p.LicenseDurationDays,
		MaxDevices:          p.MaxDevices,
		RenewalPrice:        p.RenewalPrice,
		Status:              StatusDraft,
		CreatedAt:           now,
	}
	if err := s.db.Create(product).Error; err != nil {
		return nil, fmt.Errorf("创建商品失败: %w", err)
	}
	return product, nil
}

// GetProductBySeasonID 按 season_id 查询商品
func (s *Service) GetProductBySeasonID(seasonID string) (*Product, error) {
	var p Product
	err := s.db.Where("season_id = ?", seasonID).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return &p, nil
}

// ListProductsParams 列表查询参数
type ListProductsParams struct {
	Keyword  string
	Category string
	Merchant string // 按 merchant_season_id 过滤
	Status   *int8  // 默认只查已上架
	Page     int
	PageSize int
}

// ListProducts 商品列表（搜索+分类+分页）
func (s *Service) ListProducts(p *ListProductsParams) ([]Product, int64, error) {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 50 {
		p.PageSize = 20
	}

	q := s.db.Model(&Product{})
	if p.Keyword != "" {
		like := "%" + p.Keyword + "%"
		q = q.Where("name ILIKE ? OR subtitle ILIKE ?", like, like)
	}
	if p.Category != "" {
		q = q.Where("category = ?", p.Category)
	}
	if p.Merchant != "" {
		q = q.Where("merchant_season_id = ?", p.Merchant)
	}
	if p.Status != nil {
		q = q.Where("status = ?", *p.Status)
	} else {
		q = q.Where("status = ?", StatusPublished)
	}

	var total int64
	q.Count(&total)

	var list []Product
	offset := (p.Page - 1) * p.PageSize
	err := q.Order("sort_weight DESC, created_at DESC").
		Offset(offset).Limit(p.PageSize).Find(&list).Error
	return list, total, err
}

// UpdateProductParams 更新商品参数
type UpdateProductParams struct {
	Name                *string  `json:"name"`
	Subtitle            *string  `json:"subtitle"`
	Description         *string  `json:"description"`
	Category            *string  `json:"category"`
	CoverImage          *string  `json:"cover_image"`
	SystemRequirements  *string  `json:"system_requirements"`
	Price               *float64 `json:"price"`
	LicenseType         *int8    `json:"license_type"`
	LicenseDurationDays *int     `json:"license_duration_days"`
	MaxDevices          *int     `json:"max_devices"`
	RenewalPrice        *float64 `json:"renewal_price"`
	Status              *int8    `json:"status"`
	SortWeight          *int     `json:"sort_weight"`
}

// UpdateProduct 编辑商品（仅商家本人）
func (s *Service) UpdateProduct(seasonID, merchantSeasonID string, p *UpdateProductParams) (*Product, error) {
	product, err := s.GetProductBySeasonID(seasonID)
	if err != nil {
		return nil, err
	}
	if product.MerchantSeasonID != merchantSeasonID {
		return nil, ErrNoPermission
	}

	updates := map[string]interface{}{}
	if p.Name != nil {
		updates["name"] = *p.Name
	}
	if p.Subtitle != nil {
		updates["subtitle"] = *p.Subtitle
	}
	if p.Description != nil {
		updates["description"] = *p.Description
	}
	if p.Category != nil {
		updates["category"] = *p.Category
	}
	if p.CoverImage != nil {
		updates["cover_image"] = *p.CoverImage
	}
	if p.SystemRequirements != nil {
		updates["system_requirements"] = *p.SystemRequirements
	}
	if p.Price != nil {
		updates["price"] = *p.Price
	}
	if p.LicenseType != nil {
		updates["license_type"] = *p.LicenseType
	}
	if p.LicenseDurationDays != nil {
		updates["license_duration_days"] = *p.LicenseDurationDays
	}
	if p.MaxDevices != nil {
		updates["max_devices"] = *p.MaxDevices
	}
	if p.RenewalPrice != nil {
		updates["renewal_price"] = *p.RenewalPrice
	}
	if p.Status != nil {
		// 商家不能直接设为已上架（StatusPublished=2），必须走管理员审核
		// 允许的状态变更：草稿(0)<->待审核(1)、已上架(2)->已下架(3)、已下架(3)->待审核(1) 重新申请
		// 即商家提交 status=2 视为"申请上架"，自动转为待审核(1)
		newStatus := *p.Status
		if newStatus == StatusPublished {
			// 重新上架（从已下架）或首次上架，统一进入待审核
			newStatus = StatusPendingReview
		}
		updates["status"] = newStatus
	}
	if p.SortWeight != nil {
		updates["sort_weight"] = *p.SortWeight
	}

	if len(updates) == 0 {
		return product, nil
	}
	updates["updated_at"] = time.Now()

	if err := s.db.Model(product).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("更新商品失败: %w", err)
	}
	// 重新查询返回最新数据
	return s.GetProductBySeasonID(seasonID)
}

// DeleteProduct 删除商品（软删除，仅商家本人）
func (s *Service) DeleteProduct(seasonID, merchantSeasonID string) error {
	product, err := s.GetProductBySeasonID(seasonID)
	if err != nil {
		return err
	}
	if product.MerchantSeasonID != merchantSeasonID {
		return ErrNoPermission
	}
	return s.db.Delete(product).Error
}

// ============================================================
// 安装包管理
// ============================================================

// CreatePackageParams 上传安装包参数
type CreatePackageParams struct {
	ProductSeasonID string `json:"product_season_id"`
	Version         string `json:"version"`
	FilePath        string `json:"file_path"`
	FileSize        int64  `json:"file_size"`
	Changelog       string `json:"changelog"`
}

// CreatePackage 上传安装包（同时将旧版本标记为非最新）
func (s *Service) CreatePackage(merchantSeasonID string, p *CreatePackageParams) (*ProductPackage, error) {
	// 校验商品归属
	product, err := s.GetProductBySeasonID(p.ProductSeasonID)
	if err != nil {
		return nil, err
	}
	if product.MerchantSeasonID != merchantSeasonID {
		return nil, ErrNoPermission
	}
	if strings.TrimSpace(p.Version) == "" {
		return nil, errors.New("版本号不能为空")
	}

	// 计算文件校验和（实际场景应读取文件内容计算，此处用 file_path 摘要占位）
	checksum := sha256Hex(p.FilePath + p.Version + strconv.FormatInt(time.Now().UnixNano(), 10))

	uuid, seasonID := genSeasonID()
	now := time.Now()

	pkg := &ProductPackage{
		UUID:            uuid,
		Season:          SeasonDefault,
		SeasonID:        seasonID,
		ProductSeasonID: p.ProductSeasonID,
		Version:         p.Version,
		FilePath:        p.FilePath,
		FileSize:        p.FileSize,
		Checksum:        checksum,
		Changelog:       p.Changelog,
		Status:          PackageStatusActive,
		IsLatest:        true,
		CreatedAt:       now,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 将该商品的其他安装包标记为非最新
		if err := tx.Model(&ProductPackage{}).
			Where("product_season_id = ? AND is_latest = true", p.ProductSeasonID).
			Update("is_latest", false).Error; err != nil {
			return err
		}
		return tx.Create(pkg).Error
	})
	if err != nil {
		return nil, fmt.Errorf("上传安装包失败: %w", err)
	}
	return pkg, nil
}

// ListPackages 查询商品的安装包列表
func (s *Service) ListPackages(productSeasonID string) ([]ProductPackage, error) {
	var list []ProductPackage
	err := s.db.Where("product_season_id = ? AND status != ?", productSeasonID, PackageStatusDeleted).
		Order("created_at DESC").Find(&list).Error
	return list, err
}

// GetLatestPackage 获取商品最新版本安装包
func (s *Service) GetLatestPackage(productSeasonID string) (*ProductPackage, error) {
	var pkg ProductPackage
	err := s.db.Where("product_season_id = ? AND is_latest = true AND status = ?", productSeasonID, PackageStatusActive).
		First(&pkg).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}
	return &pkg, nil
}

// IncrementSalesCount 增加商品销量（异步调用，不阻塞主流程）
func (s *Service) IncrementSalesCount(productSeasonID string, count int) {
	s.db.Model(&Product{}).
		Where("season_id = ?", productSeasonID).
		UpdateColumn("sales_count", gorm.Expr("sales_count + ?", count))
}

// sha256Hex 计算字符串 SHA-256
func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
