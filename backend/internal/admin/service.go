// Package admin - 平台后台服务（黄延中）
// 负责：商品发布审核（待审核列表、通过/拒绝）
package admin

import (
	"errors"
	"fmt"
	"time"

	"github.com/vibelock/vibelock-backend/internal/product"
	"github.com/vibelock/vibelock-backend/pkg/utils"
	"gorm.io/gorm"
)

// 业务错误
var (
	ErrProductNotFound  = errors.New("商品不存在")
	ErrNotPendingReview = errors.New("商品不在待审核状态，无需审核")
	ErrInvalidReviewAct = errors.New("非法的审核动作，仅支持 approve / reject")
)

// Service 平台后台服务
type Service struct {
	db *gorm.DB
}

// NewService 创建平台后台服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// ListProducts 管理端商品列表（默认只看待审核，可按 status 过滤其他状态）
func (s *Service) ListProducts(status *int8, page, pageSize int) ([]product.Product, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 50 {
		pageSize = 20
	}

	q := s.db.Model(&product.Product{})
	if status != nil {
		q = q.Where("status = ?", *status)
	} else {
		q = q.Where("status = ?", product.StatusPendingReview)
	}

	var total int64
	q.Count(&total)

	var list []product.Product
	offset := (page - 1) * pageSize
	// 待审核按提交时间正序（先提交先审），其余按创建时间倒序
	order := "created_at DESC"
	if status == nil || *status == product.StatusPendingReview {
		order = "created_at ASC"
	}
	err := q.Order(order).Offset(offset).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// ReviewProduct 审核商品：approve=true 通过（上架），false 拒绝（退回草稿）
// reason 为审核意见（拒绝时通常必填原因），adminSeasonID 为操作管理员的 season_id
// 仅待审核（status=1）的商品允许审核，每次审核写入 review_logs 记录
func (s *Service) ReviewProduct(seasonID string, approve bool, reason string, adminSeasonID string) (*product.Product, error) {
	var p product.Product
	err := s.db.Where("season_id = ?", seasonID).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	if p.Status != product.StatusPendingReview {
		return nil, ErrNotPendingReview
	}

	action := "reject"
	newStatus := int8(product.StatusDraft)
	if approve {
		action = "approve"
		newStatus = product.StatusPublished
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":     newStatus,
		"updated_at": now,
	}
	if reason != "" {
		updates["review_remark"] = reason
	}

	// 事务：更新商品状态 + 写入审核记录
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&p).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新商品状态失败: %w", err)
		}
		ruuid := utils.GenID()
		log := &product.ReviewLog{
			UUID:            ruuid,
			SeasonID:        fmt.Sprintf("s1%d", ruuid),
			ProductSeasonID: seasonID,
			UserSeasonID:    p.UserSeasonID,
			Action:          action,
			Reason:          reason,
			CreatedAt:       now,
		}
		return tx.Create(log).Error
	})
	if err != nil {
		return nil, fmt.Errorf("审核操作失败: %w", err)
	}

	p.Status = newStatus
	p.UpdatedAt = &now
	p.ReviewRemark = reason
	return &p, nil
}
