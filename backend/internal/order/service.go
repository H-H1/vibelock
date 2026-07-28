// Package order - 订单服务（黄延中）
// 负责：订单创建/支付/续费，支付后自动生成授权码（mock，待熊黎 license API 对接）
package order

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/vibelock/vibelock-backend/internal/payment"
	"github.com/vibelock/vibelock-backend/internal/product"
	"github.com/vibelock/vibelock-backend/pkg/utils"
	"gorm.io/gorm"
)

// 业务错误
var (
	ErrOrderNotFound   = errors.New("订单不存在")
	ErrProductNotPub   = errors.New("商品未上架，无法购买")
	ErrOrderNotPending = errors.New("订单非待支付状态")
	ErrOrderNotPaid    = errors.New("订单未支付")
	ErrNotRenewable    = errors.New("订单不支持续费")
	ErrNoPermission    = errors.New("无权操作此订单")
)

// LicenseGenerator 授权码生成接口（解耦 license 模块）
// 熊黎 license API 就绪后替换为 HTTP 调用
type LicenseGenerator interface {
	Generate(productSeasonID, orderSeasonID, buyerSeasonID string, maxDevices int, durationDays *int) (string, error)
}

// MockLicenseGenerator 默认 mock 实现
type MockLicenseGenerator struct{}

// Generate 生成格式如 VL-XXXX-XXXX-XXXX 的授权码
func (m *MockLicenseGenerator) Generate(productSeasonID, orderSeasonID, buyerSeasonID string, maxDevices int, durationDays *int) (string, error) {
	uuid := utils.GenID()
	code := fmt.Sprintf("VL-%s-%s", strconv.FormatInt(uuid, 16), strconv.FormatInt(uuid>>32, 16))
	// 截取为 VL-XXXX-XXXX-XXXX 风格
	if len(code) > 16 {
		code = code[:16]
	}
	return code, nil
}

// Service 订单服务
type Service struct {
	db         *gorm.DB
	productSvc *product.Service
	paymentSvc *payment.Service
	licenseGen LicenseGenerator
}

// NewService 创建订单服务
func NewService(db *gorm.DB, productSvc *product.Service, paymentSvc *payment.Service) *Service {
	return &Service{
		db:         db,
		productSvc: productSvc,
		paymentSvc: paymentSvc,
		licenseGen: &MockLicenseGenerator{},
	}
}

// SetLicenseGenerator 替换授权码生成器（熊黎 license API 就绪后调用）
func (s *Service) SetLicenseGenerator(gen LicenseGenerator) {
	s.licenseGen = gen
}

// genSeasonID 生成赛季 ID
func genSeasonID() (int64, string) {
	uuid := utils.GenID()
	return uuid, SeasonDefault + strconv.FormatInt(uuid, 10)
}

// CreateOrderParams 创建订单参数
type CreateOrderParams struct {
	ProductSeasonID string `json:"product_season_id"`
	Quantity        int    `json:"quantity"`
}

// CreateOrder 创建订单（下单时快照商品信息）
func (s *Service) CreateOrder(buyerSeasonID string, p *CreateOrderParams) (*Order, error) {
	if p.Quantity <= 0 {
		p.Quantity = 1
	}

	// 查询商品
	prod, err := s.productSvc.GetProductBySeasonID(p.ProductSeasonID)
	if err != nil {
		return nil, err
	}
	if prod.Status != product.StatusPublished {
		return nil, ErrProductNotPub
	}

	uuid, seasonID := genSeasonID()
	totalAmount := prod.Price * float64(p.Quantity)
	now := time.Now()

	order := &Order{
		UUID:                uuid,
		Season:              SeasonDefault,
		SeasonID:            seasonID,
		ProductSeasonID:     prod.SeasonID,
		MerchantSeasonID:    prod.MerchantSeasonID,
		BuyerSeasonID:       buyerSeasonID,
		ProductName:         prod.Name,
		ProductCover:        prod.CoverImage,
		UnitPrice:           prod.Price,
		Quantity:            p.Quantity,
		TotalAmount:         totalAmount,
		LicenseType:         prod.LicenseType,
		LicenseDurationDays: prod.LicenseDurationDays,
		MaxDevices:          prod.MaxDevices,
		Status:              StatusPending,
		CreatedAt:           now,
	}

	if err := s.db.Create(order).Error; err != nil {
		return nil, fmt.Errorf("创建订单失败: %w", err)
	}
	return order, nil
}

// GetOrderBySeasonID 按 season_id 查询订单
func (s *Service) GetOrderBySeasonID(seasonID string) (*Order, error) {
	var o Order
	err := s.db.Where("season_id = ?", seasonID).First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

// ListOrdersParams 列表查询参数
type ListOrdersParams struct {
	BuyerSeasonID    string
	MerchantSeasonID string
	Status           *int8
	Page             int
	PageSize         int
}

// ListOrders 订单列表
func (s *Service) ListOrders(p *ListOrdersParams) ([]Order, int64, error) {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 50 {
		p.PageSize = 20
	}

	q := s.db.Model(&Order{})
	if p.BuyerSeasonID != "" {
		q = q.Where("buyer_season_id = ?", p.BuyerSeasonID)
	}
	if p.MerchantSeasonID != "" {
		q = q.Where("merchant_season_id = ?", p.MerchantSeasonID)
	}
	if p.Status != nil {
		q = q.Where("status = ?", *p.Status)
	}

	var total int64
	q.Count(&total)

	var list []Order
	offset := (p.Page - 1) * p.PageSize
	err := q.Order("created_at DESC").Offset(offset).Limit(p.PageSize).Find(&list).Error
	return list, total, err
}

// PayOrder 支付订单（微信模拟支付）
// 流程：创建支付记录 → 模拟微信支付成功 → 更新订单状态 → 生成授权码
func (s *Service) PayOrder(orderSeasonID, buyerSeasonID string, method string) (*Order, error) {
	order, err := s.GetOrderBySeasonID(orderSeasonID)
	if err != nil {
		return nil, err
	}
	if order.BuyerSeasonID != buyerSeasonID {
		return nil, ErrNoPermission
	}
	if order.Status != StatusPending {
		return nil, ErrOrderNotPending
	}

	if method == "" {
		method = "wechat"
	}

	// 1. 创建支付记录并模拟微信支付成功
	_, err = s.paymentSvc.SimulateWeChatPay(
		order.SeasonID,
		order.BuyerSeasonID,
		order.MerchantSeasonID,
		order.TotalAmount,
	)
	if err != nil {
		return nil, fmt.Errorf("支付失败: %w", err)
	}

	// 2. 计算授权到期时间
	var licenseExpiresAt *time.Time
	now := time.Now()
	if order.LicenseDurationDays != nil && *order.LicenseDurationDays > 0 {
		exp := now.AddDate(0, 0, *order.LicenseDurationDays)
		licenseExpiresAt = &exp
	}

	// 3. 生成授权码（mock，待熊黎 license API 对接）
	licenseCode, err := s.licenseGen.Generate(
		order.ProductSeasonID,
		order.SeasonID,
		order.BuyerSeasonID,
		order.MaxDevices,
		order.LicenseDurationDays,
	)
	if err != nil {
		return nil, fmt.Errorf("授权码生成失败: %w", err)
	}

	// 4. 更新订单状态
	updates := map[string]interface{}{
		"status":             StatusPaid,
		"paid_at":            now,
		"license_expires_at": licenseExpiresAt,
		"payment_method":     method,
		"license_code":       licenseCode,
		"updated_at":         now,
	}
	if err := s.db.Model(order).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("更新订单失败: %w", err)
	}

	// 5. 更新商品销量（异步，不阻塞主流程）
	go s.productSvc.IncrementSalesCount(order.ProductSeasonID, order.Quantity)

	// 重新查询返回最新数据
	order, _ = s.GetOrderBySeasonID(orderSeasonID)
	order.LicenseCode = licenseCode
	order.PaymentMethod = method
	return order, nil
}

// RenewOrder 续费（基于已支付订单创建续费订单并自动支付）
func (s *Service) RenewOrder(orderSeasonID, buyerSeasonID string) (*Order, error) {
	origOrder, err := s.GetOrderBySeasonID(orderSeasonID)
	if err != nil {
		return nil, err
	}
	if origOrder.BuyerSeasonID != buyerSeasonID {
		return nil, ErrNoPermission
	}
	if origOrder.Status != StatusPaid && origOrder.Status != StatusActivated && origOrder.Status != StatusExpired {
		return nil, ErrOrderNotPaid
	}

	// 查商品续费价
	prod, err := s.productSvc.GetProductBySeasonID(origOrder.ProductSeasonID)
	if err != nil {
		return nil, err
	}
	if prod.RenewalPrice == nil {
		return nil, ErrNotRenewable
	}

	uuid, seasonID := genSeasonID()
	now := time.Now()
	totalAmount := *prod.RenewalPrice

	renewOrder := &Order{
		UUID:                uuid,
		Season:              SeasonDefault,
		SeasonID:            seasonID,
		ProductSeasonID:     origOrder.ProductSeasonID,
		MerchantSeasonID:    origOrder.MerchantSeasonID,
		BuyerSeasonID:       buyerSeasonID,
		ProductName:         origOrder.ProductName,
		ProductCover:        origOrder.ProductCover,
		UnitPrice:           *prod.RenewalPrice,
		Quantity:            1,
		TotalAmount:         totalAmount,
		LicenseType:         origOrder.LicenseType,
		LicenseDurationDays: origOrder.LicenseDurationDays,
		MaxDevices:          origOrder.MaxDevices,
		Status:              StatusPending,
		RenewFromOrderID:    &origOrder.SeasonID,
		CreatedAt:           now,
	}

	if err := s.db.Create(renewOrder).Error; err != nil {
		return nil, fmt.Errorf("创建续费订单失败: %w", err)
	}

	// 自动支付
	return s.PayOrder(renewOrder.SeasonID, buyerSeasonID, "wechat")
}

// CancelOrder 取消订单（仅待支付状态可取消）
func (s *Service) CancelOrder(orderSeasonID, buyerSeasonID string) (*Order, error) {
	order, err := s.GetOrderBySeasonID(orderSeasonID)
	if err != nil {
		return nil, err
	}
	if order.BuyerSeasonID != buyerSeasonID {
		return nil, ErrNoPermission
	}
	if order.Status != StatusPending {
		return nil, ErrOrderNotPending
	}
	now := time.Now()
	s.db.Model(order).Updates(map[string]interface{}{
		"status":       StatusCancelled,
		"cancelled_at": now,
		"updated_at":   now,
	})
	return s.GetOrderBySeasonID(orderSeasonID)
}
