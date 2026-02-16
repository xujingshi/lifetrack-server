package repository

import (
	"github.com/xujingshi/lifetrack-server/internal/model"
	"gorm.io/gorm"
)

// PlanRepository 规划数据访问
type PlanRepository struct {
	db *gorm.DB
}

// NewPlanRepository 创建规划仓库
func NewPlanRepository(db *gorm.DB) *PlanRepository {
	return &PlanRepository{db: db}
}

// Create 创建规划
func (r *PlanRepository) Create(plan *model.Plan) error {
	return r.db.Create(plan).Error
}

// GetByID 根据ID获取规划
func (r *PlanRepository) GetByID(id, userID uint64) (*model.Plan, error) {
	var plan model.Plan
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&plan).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// Update 更新规划
func (r *PlanRepository) Update(plan *model.Plan) error {
	return r.db.Save(plan).Error
}

// Delete 删除规划
func (r *PlanRepository) Delete(id, userID uint64) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Plan{}).Error
}

// List 获取规划列表
func (r *PlanRepository) List(userID uint64, query *model.PlanListQuery) ([]model.Plan, int64, error) {
	var plans []model.Plan
	var total int64

	db := r.db.Model(&model.Plan{}).Where("user_id = ?", userID)

	// 过滤条件
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.Priority != nil {
		db = db.Where("priority = ?", *query.Priority)
	}

	// 获取总数
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	err = db.Order("created_at DESC").Offset(offset).Limit(query.PageSize).Find(&plans).Error
	if err != nil {
		return nil, 0, err
	}

	return plans, total, nil
}

// UpdateStatus 更新规划状态
func (r *PlanRepository) UpdateStatus(id, userID uint64, status model.PlanStatus) error {
	return r.db.Model(&model.Plan{}).Where("id = ? AND user_id = ?", id, userID).Update("status", status).Error
}
