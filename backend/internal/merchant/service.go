// Package merchant - 商家入驻服务（黄延中）
// 负责：商家身份校验、入门费支付（微信 mock）、入驻状态查询
// 流程：普通用户 → 调起支付 ¥99 → mock 微信支付成功 → 写入 merchants + merchant_subscriptions → 成为商家可发布商品
package merchant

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
	ErrAlreadyMerchant = errors.New("已是商家，无需重复入驻")
	ErrNotMerchant     = errors.New("非商家用户，请先完成商家入驻")
	ErrOrderNotFound   = errors.New("入驻订单不存在")
	ErrOrderNotPending = errors.New("入驻订单非待支付状态")
)

// Service 商家服务
type Service struct {
	db *gorm.DB
}

// NewService 创建商家服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// genSeasonID 生成赛季 ID
func genSeasonID() (int64, string) {
	uuid := utils.GenID()
	return uuid, SeasonDefault + strconv.FormatInt(uuid, 10)
}

// genTransactionID 生成模拟微信交易号
func genTransactionID() string {
	uuid := utils.GenID()
	return fmt.Sprintf("wx_merchant_%d_%d", time.Now().Unix(), uuid%100000)
}

// IsMerchant 判断用户是否为已生效商家
func (s *Service) IsMerchant(userSeasonID string) (bool, error) {
	if userSeasonID == "" {
		return false, nil
	}
	var count int64
	err := s.db.Model(&Merchant{}).
		Where("user_season_id = ? AND status = ?", userSeasonID, StatusActive).
		Count(&count).Error
	return count > 0, err
}

// GetMerchantByUserID 查询用户的入驻记录（含套餐订阅）
func (s *Service) GetMerchantByUserID(userSeasonID string) (*Merchant, error) {
	var m Merchant
	err := s.db.Where("user_season_id = ? AND status = ?", userSeasonID, StatusActive).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotMerchant
		}
		return nil, err
	}
	// 加载关联的套餐订阅
	var sub Subscription
	if err := s.db.Where("user_season_id = ?", userSeasonID).First(&sub).Error; err == nil {
		m.Subscription = &sub
	}
	return &m, nil
}

// CreateOnboardingOrder 创建商家入驻订单（待支付状态）
// 同时写入 merchants（待支付） + merchant_subscriptions（套餐快照）
// 返回入驻订单，前端调起支付后调用 PayOnboarding 完成入驻
func (s *Service) CreateOnboardingOrder(userSeasonID string) (*Merchant, error) {
	// 已是商家则拒绝重复入驻
	isM, err := s.IsMerchant(userSeasonID)
	if err != nil {
		return nil, err
	}
	if isM {
		return nil, ErrAlreadyMerchant
	}

	// 检查是否有未支付的入驻订单，有则直接返回（避免重复创建）
	var existing Merchant
	if err := s.db.Where("user_season_id = ? AND status = ?", userSeasonID, StatusPending).
		Order("created_at DESC").First(&existing).Error; err == nil {
		// 附带订阅信息返回
		var sub Subscription
		if err := s.db.Where("user_season_id = ?", userSeasonID).First(&sub).Error; err == nil {
			existing.Subscription = &sub
		}
		return &existing, nil
	}

	// 事务：同时创建入驻记录 + 套餐订阅记录
	mUUID, mSeasonID := genSeasonID()
	sUUID, sSeasonID := genSeasonID()
	now := time.Now()

	m := &Merchant{
		UUID:         mUUID,
		Season:       SeasonDefault,
		SeasonID:     mSeasonID,
		UserSeasonID: userSeasonID,
		Status:       StatusPending,
		CreatedAt:    now,
	}
	sub := &Subscription{
		UUID:         sUUID,
		Season:       SeasonDefault,
		SeasonID:     sSeasonID,
		UserSeasonID: userSeasonID,
		Plan:         PlanStarter,
		Amount:       StarterPlanAmount,
		GrantedSeats: StarterPlanGrantedSeats,
		CreatedAt:    now,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 1. 删除可能存在的旧订阅（status=2 已过期或 status=3 已退款的旧记录清理）
		//    merchants 表保留历史，subscription 唯一索引要求每用户一条
		if err := tx.Where("user_season_id = ?", userSeasonID).
			Delete(&Subscription{}).Error; err != nil {
			return err
		}
		// 2. 创建套餐订阅
		if err := tx.Create(sub).Error; err != nil {
			return err
		}
		// 3. 创建入驻记录
		return tx.Create(m).Error
	})
	if err != nil {
		return nil, fmt.Errorf("创建入驻订单失败: %w", err)
	}

	m.Subscription = sub
	return m, nil
}

// PayOnboarding 商家入驻支付（微信 mock）
// 流程：校验订单存在且待支付 → 模拟微信支付成功 → 更新 merchants 状态 + 计算订阅席位到期时间
func (s *Service) PayOnboarding(seasonID, userSeasonID string) (*Merchant, error) {
	var m Merchant
	if err := s.db.Where("season_id = ?", seasonID).First(&m).Error; err != nil {
		return nil, ErrOrderNotFound
	}
	if m.UserSeasonID != userSeasonID {
		return nil, errors.New("无权操作此入驻订单")
	}
	if m.Status != StatusPending {
		return nil, ErrOrderNotPending
	}

	now := time.Now()
	seatsExpire := now.AddDate(1, 0, 0) // 首年免费，赠送席位 1 年后到期
	txID := genTransactionID()
	paymentSeasonID := SeasonDefault + strconv.FormatInt(utils.GenID(), 10)

	// 事务：同时更新入驻记录 + 套餐订阅
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// 1. 更新入驻记录状态
		if err := tx.Model(&m).Updates(map[string]interface{}{
			"status":            StatusActive,
			"paid_at":           now,
			"transaction_id":    txID,
			"payment_season_id": paymentSeasonID,
			"updated_at":        now,
		}).Error; err != nil {
			return err
		}
		// 2. 更新套餐订阅：写入席位到期时间
		return tx.Model(&Subscription{}).
			Where("user_season_id = ?", userSeasonID).
			Updates(map[string]interface{}{
				"seats_expire_at": seatsExpire,
				"updated_at":      now,
			}).Error
	})
	if err != nil {
		return nil, fmt.Errorf("更新入驻状态失败: %w", err)
	}

	// 重新查询返回最新数据
	if err := s.db.Where("season_id = ?", seasonID).First(&m).Error; err != nil {
		return nil, err
	}
	var sub Subscription
	if err := s.db.Where("user_season_id = ?", userSeasonID).First(&sub).Error; err == nil {
		m.Subscription = &sub
	}
	return &m, nil
}

// OnboardingStatusPayload 给前端返回入驻状态
type OnboardingStatusPayload struct {
	IsMerchant     bool    `json:"is_merchant"`
	Plan           string  `json:"plan,omitempty"`
	Amount         float64 `json:"amount,omitempty"`
	GrantedSeats   int     `json:"granted_seats,omitempty"`
	SeatsExpireAt  *string `json:"seats_expire_at,omitempty"`
	PaidAt         *string `json:"paid_at,omitempty"`
	PendingOrderID string  `json:"pending_order_id,omitempty"` // 待支付订单 ID（前端继续支付用）
}

// ============================================================
// 套餐管理（4 档阶梯）
// ============================================================

// ListPlans 查询所有启用的套餐（按 sort 降序）
func (s *Service) ListPlans() ([]Plan, error) {
	var list []Plan
	err := s.db.Where("status = ?", 1).
		Order("sort DESC").
		Find(&list).Error
	return list, err
}

// GetPlanByCode 按编码查询套餐
func (s *Service) GetPlanByCode(code string) (*Plan, error) {
	var p Plan
	err := s.db.Where("code = ? AND status = ?", code, 1).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("套餐不存在或已下架")
		}
		return nil, err
	}
	return &p, nil
}

// SeedPlans 首次启动初始化 4 档套餐（已存在则跳过）
func (s *Service) SeedPlans() error {
	var count int64
	if err := s.db.Model(&Plan{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now()
	plans := []Plan{
		{Code: "basic", Name: "基础", Sort: 4, MinSeats: 1, MaxSeats: 5, UnitPriceYear: 90.00, UnitPriceMonth: 7.50, Description: "首年免费，次年起 ¥90/个/年", Status: 1},
		{Code: "advanced", Name: "进阶", Sort: 3, MinSeats: 6, MaxSeats: 20, UnitPriceYear: 180.00, UnitPriceMonth: 15.00, Description: "¥15/个/月，¥180/个/年", Status: 1},
		{Code: "scale", Name: "规模", Sort: 2, MinSeats: 21, MaxSeats: 100, UnitPriceYear: 120.00, UnitPriceMonth: 10.00, Description: "¥10/个/月，¥120/个/年", Status: 1},
		{Code: "enterprise", Name: "企业", Sort: 1, MinSeats: 100, MaxSeats: 0, UnitPriceYear: 60.00, UnitPriceMonth: 5.00, Description: "¥5/个/月，¥60/个/年", Status: 1},
	}
	for i := range plans {
		uuid, seasonID := genSeasonID()
		plans[i].UUID = uuid
		plans[i].Season = SeasonDefault
		plans[i].SeasonID = seasonID
		plans[i].CreatedAt = now
	}
	return s.db.Create(&plans).Error
}

// CreateOnboardingWithPlan 按选中套餐创建入驻订单
// planCode: 套餐编码 basic/advanced/scale/enterprise
// seats: 席位数量（必须在套餐 min/max 范围内）
// amount = seats × unit_price_year
func (s *Service) CreateOnboardingWithPlan(userSeasonID, planCode string, seats int) (*Merchant, error) {
	// 已是商家则拒绝重复入驻
	isM, err := s.IsMerchant(userSeasonID)
	if err != nil {
		return nil, err
	}
	if isM {
		return nil, ErrAlreadyMerchant
	}

	// 校验套餐存在
	plan, err := s.GetPlanByCode(planCode)
	if err != nil {
		return nil, err
	}

	// 校验席位数量范围
	if seats < plan.MinSeats {
		seats = plan.MinSeats
	}
	if plan.MaxSeats > 0 && seats > plan.MaxSeats {
		seats = plan.MaxSeats
	}

	// 金额 = 席位数量 × 年费单价
	amount := float64(seats) * plan.UnitPriceYear

	// 检查是否有未支付的入驻订单，有则更新套餐与金额（避免重复创建）
	var existing Merchant
	if err := s.db.Where("user_season_id = ? AND status = ?", userSeasonID, StatusPending).
		Order("created_at DESC").First(&existing).Error; err == nil {
		now := time.Now()
		err := s.db.Transaction(func(tx *gorm.DB) error {
			// 更新入驻订单（无需改金额，金额在订阅表）
			if err := tx.Model(&existing).Update("updated_at", now).Error; err != nil {
				return err
			}
			// 更新订阅表为新选套餐
			return tx.Model(&Subscription{}).
				Where("user_season_id = ?", userSeasonID).
				Updates(map[string]interface{}{
					"plan":          plan.Code,
					"amount":        amount,
					"granted_seats": seats,
					"updated_at":    now,
				}).Error
		})
		if err != nil {
			return nil, fmt.Errorf("更新入驻订单失败: %w", err)
		}
		var sub Subscription
		if err := s.db.Where("user_season_id = ?", userSeasonID).First(&sub).Error; err == nil {
			existing.Subscription = &sub
		}
		return &existing, nil
	}

	// 新建入驻订单 + 订阅记录
	mUUID, mSeasonID := genSeasonID()
	sUUID, sSeasonID := genSeasonID()
	now := time.Now()

	m := &Merchant{
		UUID:         mUUID,
		Season:       SeasonDefault,
		SeasonID:     mSeasonID,
		UserSeasonID: userSeasonID,
		Status:       StatusPending,
		CreatedAt:    now,
	}
	sub := &Subscription{
		UUID:         sUUID,
		Season:       SeasonDefault,
		SeasonID:     sSeasonID,
		UserSeasonID: userSeasonID,
		Plan:         plan.Code,
		Amount:       amount,
		GrantedSeats: seats,
		CreatedAt:    now,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 删除可能存在的旧订阅
		if err := tx.Where("user_season_id = ?", userSeasonID).
			Delete(&Subscription{}).Error; err != nil {
			return err
		}
		if err := tx.Create(sub).Error; err != nil {
			return err
		}
		return tx.Create(m).Error
	})
	if err != nil {
		return nil, fmt.Errorf("创建入驻订单失败: %w", err)
	}

	m.Subscription = sub
	return m, nil
}
