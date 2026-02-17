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

// ========== Plan 相关 ==========

// CreatePlan 创建规划
func (s *PlanService) CreatePlan(userID uint64, req *model.CreatePlanRequest) (*model.Plan, error) {
	plan := &model.Plan{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		Color:       req.Color,
	}

	// 默认值
	if plan.Icon == "" {
		plan.Icon = "📋"
	}
	if plan.Color == "" {
		plan.Color = "#007AFF"
	}

	if err := s.planRepo.CreatePlan(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// GetPlanByID 获取规划详情
func (s *PlanService) GetPlanByID(id, userID uint64) (*model.Plan, error) {
	plan, err := s.planRepo.GetPlanByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规划不存在")
		}
		return nil, err
	}
	return plan, nil
}

// GetPlanWithTasks 获取规划及其任务
func (s *PlanService) GetPlanWithTasks(id, userID uint64) (*model.Plan, error) {
	plan, err := s.planRepo.GetPlanWithTasks(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规划不存在")
		}
		return nil, err
	}
	return plan, nil
}

// UpdatePlan 更新规划
func (s *PlanService) UpdatePlan(id, userID uint64, req *model.UpdatePlanRequest) (*model.Plan, error) {
	plan, err := s.planRepo.GetPlanByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规划不存在")
		}
		return nil, err
	}

	// 更新字段
	if req.Name != nil {
		plan.Name = *req.Name
	}
	if req.Description != nil {
		plan.Description = *req.Description
	}
	if req.Icon != nil {
		plan.Icon = *req.Icon
	}
	if req.Color != nil {
		plan.Color = *req.Color
	}
	if req.IsArchived != nil {
		plan.IsArchived = *req.IsArchived
	}

	if err := s.planRepo.UpdatePlan(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// DeletePlan 删除规划
func (s *PlanService) DeletePlan(id, userID uint64) error {
	_, err := s.planRepo.GetPlanByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("规划不存在")
		}
		return err
	}

	return s.planRepo.DeletePlan(id, userID)
}

// ListPlans 获取规划列表（带进度）
func (s *PlanService) ListPlans(userID uint64, query *model.PlanListQuery) ([]model.PlanWithProgress, error) {
	return s.planRepo.ListPlansWithProgress(userID, query)
}

// ========== Task 相关 ==========

// CreateTask 创建任务
func (s *PlanService) CreateTask(userID uint64, req *model.CreateTaskRequest) (*model.Task, error) {
	// 检查规划是否存在
	_, err := s.planRepo.GetPlanByID(req.PlanID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("规划不存在")
		}
		return nil, err
	}

	// 获取排序值
	sortOrder := s.planRepo.GetMaxSortOrder(req.PlanID, userID, req.ParentID) + 1

	task := &model.Task{
		PlanID:      req.PlanID,
		ParentID:    req.ParentID,
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		Status:      model.TaskStatusTodo,
		SortOrder:   sortOrder,
	}

	// 解析日期
	if req.DueDate != nil && *req.DueDate != "" {
		dueDate, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			return nil, errors.New("日期格式错误")
		}
		task.DueDate = &dueDate
	}

	if err := s.planRepo.CreateTask(task); err != nil {
		return nil, err
	}

	return task, nil
}

// GetTaskByID 获取任务详情
func (s *PlanService) GetTaskByID(id, userID uint64) (*model.Task, error) {
	task, err := s.planRepo.GetTaskByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("任务不存在")
		}
		return nil, err
	}
	return task, nil
}

// UpdateTask 更新任务
func (s *PlanService) UpdateTask(id, userID uint64, req *model.UpdateTaskRequest) (*model.Task, error) {
	task, err := s.planRepo.GetTaskByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("任务不存在")
		}
		return nil, err
	}

	// 更新字段
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Priority != nil {
		task.Priority = *req.Priority
	}
	if req.Status != nil {
		task.Status = *req.Status
		// 如果状态变为已完成，记录完成时间
		if *req.Status == model.TaskStatusDone {
			now := time.Now()
			task.CompletedAt = &now
		} else {
			task.CompletedAt = nil
		}
	}
	if req.DueDate != nil {
		if *req.DueDate == "" {
			task.DueDate = nil
		} else {
			dueDate, err := time.Parse("2006-01-02", *req.DueDate)
			if err != nil {
				return nil, errors.New("日期格式错误")
			}
			task.DueDate = &dueDate
		}
	}
	if req.SortOrder != nil {
		task.SortOrder = *req.SortOrder
	}

	if err := s.planRepo.UpdateTask(task); err != nil {
		return nil, err
	}

	return task, nil
}

// UpdateTaskStatus 快速更新任务状态
func (s *PlanService) UpdateTaskStatus(id, userID uint64, status model.TaskStatus) error {
	_, err := s.planRepo.GetTaskByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("任务不存在")
		}
		return err
	}

	var completedAt *string
	if status == model.TaskStatusDone {
		now := time.Now().Format("2006-01-02 15:04:05")
		completedAt = &now
	}

	return s.planRepo.UpdateTaskStatus(id, userID, status, completedAt)
}

// DeleteTask 删除任务
func (s *PlanService) DeleteTask(id, userID uint64) error {
	_, err := s.planRepo.GetTaskByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("任务不存在")
		}
		return err
	}

	return s.planRepo.DeleteTask(id, userID)
}

// ListTasks 获取任务列表
func (s *PlanService) ListTasks(userID uint64, query *model.TaskListQuery) ([]model.Task, error) {
	return s.planRepo.ListTasks(userID, query)
}
