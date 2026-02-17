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

// ========== Plan 相关 ==========

// CreatePlan 创建规划
func (r *PlanRepository) CreatePlan(plan *model.Plan) error {
	return r.db.Create(plan).Error
}

// GetPlanByID 根据ID获取规划
func (r *PlanRepository) GetPlanByID(id, userID uint64) (*model.Plan, error) {
	var plan model.Plan
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&plan).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// GetPlanWithTasks 获取规划及其任务
func (r *PlanRepository) GetPlanWithTasks(id, userID uint64) (*model.Plan, error) {
	var plan model.Plan
	err := r.db.Preload("Tasks", func(db *gorm.DB) *gorm.DB {
		return db.Where("parent_id IS NULL").Order("sort_order ASC, created_at ASC")
	}).Preload("Tasks.SubTasks", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC, created_at ASC")
	}).Where("id = ? AND user_id = ?", id, userID).First(&plan).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// UpdatePlan 更新规划
func (r *PlanRepository) UpdatePlan(plan *model.Plan) error {
	return r.db.Model(plan).Select("name", "description", "icon", "color", "is_archived", "updated_at").Updates(plan).Error
}

// DeletePlan 删除规划
func (r *PlanRepository) DeletePlan(id, userID uint64) error {
	// 先删除所有任务
	r.db.Where("plan_id = ? AND user_id = ?", id, userID).Delete(&model.Task{})
	// 再删除规划
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Plan{}).Error
}

// ListPlans 获取规划列表
func (r *PlanRepository) ListPlans(userID uint64, query *model.PlanListQuery) ([]model.Plan, error) {
	var plans []model.Plan

	db := r.db.Model(&model.Plan{}).Where("user_id = ?", userID)

	if !query.IncludeArchived {
		db = db.Where("is_archived = ?", false)
	}

	err := db.Order("created_at DESC").Find(&plans).Error
	if err != nil {
		return nil, err
	}

	return plans, nil
}

// ListPlansWithProgress 获取带进度的规划列表
func (r *PlanRepository) ListPlansWithProgress(userID uint64, query *model.PlanListQuery) ([]model.PlanWithProgress, error) {
	plans, err := r.ListPlans(userID, query)
	if err != nil {
		return nil, err
	}

	var result []model.PlanWithProgress
	for _, plan := range plans {
		var total, completed int64
		r.db.Model(&model.Task{}).Where("plan_id = ? AND user_id = ?", plan.ID, userID).Count(&total)
		r.db.Model(&model.Task{}).Where("plan_id = ? AND user_id = ? AND status = ?", plan.ID, userID, model.TaskStatusDone).Count(&completed)

		result = append(result, model.PlanWithProgress{
			Plan:           plan,
			TotalTasks:     int(total),
			CompletedTasks: int(completed),
		})
	}

	return result, nil
}

// ========== Task 相关 ==========

// CreateTask 创建任务
func (r *PlanRepository) CreateTask(task *model.Task) error {
	return r.db.Create(task).Error
}

// GetTaskByID 根据ID获取任务
func (r *PlanRepository) GetTaskByID(id, userID uint64) (*model.Task, error) {
	var task model.Task
	err := r.db.Preload("SubTasks", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC, created_at ASC")
	}).Where("id = ? AND user_id = ?", id, userID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// UpdateTask 更新任务
func (r *PlanRepository) UpdateTask(task *model.Task) error {
	return r.db.Model(task).Select("title", "description", "priority", "status", "due_date", "completed_at", "sort_order", "updated_at").Updates(task).Error
}

// DeleteTask 删除任务
func (r *PlanRepository) DeleteTask(id, userID uint64) error {
	// 先删除子任务
	r.db.Where("parent_id = ? AND user_id = ?", id, userID).Delete(&model.Task{})
	// 再删除任务
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Task{}).Error
}

// ListTasks 获取任务列表
func (r *PlanRepository) ListTasks(userID uint64, query *model.TaskListQuery) ([]model.Task, error) {
	var tasks []model.Task

	db := r.db.Model(&model.Task{}).
		Where("plan_id = ? AND user_id = ? AND parent_id IS NULL", query.PlanID, userID)

	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.Priority != nil {
		db = db.Where("priority = ?", *query.Priority)
	}

	err := db.Preload("SubTasks", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC, created_at ASC")
	}).Order("sort_order ASC, created_at ASC").Find(&tasks).Error
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// UpdateTaskStatus 更新任务状态
func (r *PlanRepository) UpdateTaskStatus(id, userID uint64, status model.TaskStatus, completedAt *string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if completedAt != nil {
		updates["completed_at"] = *completedAt
	} else if status != model.TaskStatusDone {
		updates["completed_at"] = nil
	}
	return r.db.Model(&model.Task{}).Where("id = ? AND user_id = ?", id, userID).Updates(updates).Error
}

// GetMaxSortOrder 获取最大排序值
func (r *PlanRepository) GetMaxSortOrder(planID, userID uint64, parentID *uint64) int {
	var maxOrder int
	query := r.db.Model(&model.Task{}).Where("plan_id = ? AND user_id = ?", planID, userID)
	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	} else {
		query = query.Where("parent_id IS NULL")
	}
	query.Select("COALESCE(MAX(sort_order), 0)").Scan(&maxOrder)
	return maxOrder
}
