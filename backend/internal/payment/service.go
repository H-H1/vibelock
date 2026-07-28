// Package payment - 支付服务（黄延中）
// 负责：支付记录 CRUD、微信模拟支付（首期用模拟支付，生产环境对接微信支付 API）
package payment

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/vibelock/vibelock-backend/pkg/utils"
	"gorm.io/gorm"
)

// 业务错误
var (
	ErrPaymentNotFound = errors.New("支付记录不存在")
	ErrPaymentFailed   = errors.New("支付失败")
)

// Service 支付服务
type Service struct {
	db *gorm.DB
}

// NewService 创建支付服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// genSeasonID 生成赛季 ID
func genSeasonID() (int64, string) {
	uuid := utils.GenID()
	return uuid, SeasonDefault + strconv.FormatInt(uuid, 10)
}

// genTransactionID 生成模拟微信交易号（wx_ + 时间戳 + 随机数）
func genTransactionID() string {
	uuid := utils.GenID()
	return fmt.Sprintf("wx_%d_%d", time.Now().Unix(), uuid%100000)
}

// SimulateWeChatPay 模拟微信支付（首期方案）
// 流程：创建支付记录(status=pending) → 模拟支付成功 → 更新为 status=paid
// 生产环境替换为：统一下单 → 返回预支付二维码 → 用户扫码 → 微信回调 → 更新状态
func (s *Service) SimulateWeChatPay(orderSeasonID, buyerSeasonID, merchantSeasonID string, amount float64) (*Payment, error) {
	uuid, seasonID := genSeasonID()
	now := time.Now()
	txID := genTransactionID()

	// 1. 创建支付记录
	pay := &Payment{
		UUID:             uuid,
		Season:           SeasonDefault,
		SeasonID:         seasonID,
		OrderSeasonID:    orderSeasonID,
		BuyerSeasonID:    buyerSeasonID,
		MerchantSeasonID: merchantSeasonID,
		Amount:           amount,
		Method:           MethodWechat,
		Status:           StatusPending,
		TransactionID:    txID,
		CreatedAt:        now,
	}
	if err := s.db.Create(pay).Error; err != nil {
		return nil, fmt.Errorf("创建支付记录失败: %w", err)
	}

	// 2. 模拟微信支付回调成功（生产环境由微信服务器回调 /payments/wechat/notify）
	paidAt := time.Now()
	callbackPayload := fmt.Sprintf(`{"transaction_id":"%s","order_season_id":"%s","amount":"%.2f","status":"SUCCESS"}`, txID, orderSeasonID, amount)

	err := s.db.Model(pay).Updates(map[string]interface{}{
		"status":           StatusPaid,
		"paid_at":          paidAt,
		"callback_payload": callbackPayload,
		"updated_at":       paidAt,
	}).Error
	if err != nil {
		return nil, fmt.Errorf("更新支付状态失败: %w", err)
	}

	pay.Status = StatusPaid
	pay.PaidAt = &paidAt
	return pay, nil
}

// GetPaymentBySeasonID 按 season_id 查询支付记录
func (s *Service) GetPaymentBySeasonID(seasonID string) (*Payment, error) {
	var p Payment
	err := s.db.Where("season_id = ?", seasonID).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return &p, nil
}

// ListPaymentsByOrder 查询订单的支付记录
func (s *Service) ListPaymentsByOrder(orderSeasonID string) ([]Payment, error) {
	var list []Payment
	err := s.db.Where("order_season_id = ?", orderSeasonID).
		Order("created_at DESC").Find(&list).Error
	return list, err
}

// ListPaymentsParams 支付记录列表查询参数
type ListPaymentsParams struct {
	BuyerSeasonID    string
	MerchantSeasonID string
	Status           *int8
	Page             int
	PageSize         int
}

// ListPayments 支付记录列表
func (s *Service) ListPayments(p *ListPaymentsParams) ([]Payment, int64, error) {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 50 {
		p.PageSize = 20
	}

	q := s.db.Model(&Payment{})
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

	var list []Payment
	offset := (p.Page - 1) * p.PageSize
	err := q.Order("created_at DESC").Offset(offset).Limit(p.PageSize).Find(&list).Error
	return list, total, err
}

// HandleWeChatCallback 微信支付回调（生产环境使用）
// 微信服务器支付成功后回调此接口，验签后更新支付状态
func (s *Service) HandleWeChatCallback(transactionID, orderSeasonID string, amount float64) error {
	pay, err := s.GetPaymentBySeasonID(orderSeasonID)
	if err != nil {
		return err
	}
	if pay.TransactionID != transactionID {
		return errors.New("交易号不匹配")
	}
	now := time.Now()
	return s.db.Model(pay).Updates(map[string]interface{}{
		"status":     StatusPaid,
		"paid_at":    now,
		"updated_at": now,
	}).Error
}
