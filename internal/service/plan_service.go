package service

import (
	"errors"
	"time"

	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/repository"
	"gorm.io/gorm"
)

// PlanService 规划服务
type PlanService struct {
	planRepo *repository.PlanRepository
}

// NewPlanService 创建规划服务
func NewPlanService(planRepo *repository.PlanRepository) *PlanService {
	return &PlanService{planRepo: planRepo}
}

// Create 创建规划
func (s *PlanService) Create(userID uint64, req *model.CreatePlanRequest) (*model.Plan, error) {
	plan := &model.Plan{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		Status:      model.PlanStatusTodo,
	}

	// 解析日期
	if req.DueDate != "" {
		dueDate, err := time.Parse("2006-01-02", req.DueDate)
		if err != nil {
			return nil, errors.New("日期格式错误")
		}
		plan.DueDate = &dueDate
	}

	if err := s.planRepo.Create(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// GetByID 获取规划详情
func (s *PlanService) GetByID(id, userID uint64) (*model.Plan, error) {
	plan, err := s.planRepo.GetByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规划不存在")
		}
		return nil, err
	}
	return plan, nil
}

// Update 更新规划
func (s *PlanService) Update(id, userID uint64, req *model.UpdatePlanRequest) (*model.Plan, error) {
	plan, err := s.planRepo.GetByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规划不存在")
		}
		return nil, err
	}

	// 更新字段
	if req.Title != "" {
		plan.Title = req.Title
	}
	if req.Description != "" {
		plan.Description = req.Description
	}
	plan.Priority = req.Priority
	plan.Status = req.Status

	// 解析日期
	if req.DueDate != "" {
		dueDate, err := time.Parse("2006-01-02", req.DueDate)
		if err != nil {
			return nil, errors.New("日期格式错误")
		}
		plan.DueDate = &dueDate
	}

	if err := s.planRepo.Update(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// Delete 删除规划
func (s *PlanService) Delete(id, userID uint64) error {
	// 检查是否存在
	_, err := s.planRepo.GetByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("规划不存在")
		}
		return err
	}

	return s.planRepo.Delete(id, userID)
}

// List 获取规划列表
func (s *PlanService) List(userID uint64, query *model.PlanListQuery) ([]model.Plan, int64, error) {
	// 参数校验
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 20
	}

	return s.planRepo.List(userID, query)
}

// UpdateStatus 更新规划状态
func (s *PlanService) UpdateStatus(id, userID uint64, status model.PlanStatus) error {
	// 检查是否存在
	_, err := s.planRepo.GetByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("规划不存在")
		}
		return err
	}

	return s.planRepo.UpdateStatus(id, userID, status)
}
