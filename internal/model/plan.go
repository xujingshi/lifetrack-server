package model

import (
	"time"
)

// TaskStatus 任务状态
type TaskStatus int8

const (
	TaskStatusTodo       TaskStatus = 0 // 待办
	TaskStatusInProgress TaskStatus = 1 // 进行中
	TaskStatusDone       TaskStatus = 2 // 已完成
)

// TaskPriority 任务优先级
type TaskPriority int8

const (
	TaskPriorityLow    TaskPriority = 0 // 低
	TaskPriorityMedium TaskPriority = 1 // 中
	TaskPriorityHigh   TaskPriority = 2 // 高
)

// Plan 规划模型
type Plan struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64    `gorm:"index;not null" json:"user_id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Icon        string    `gorm:"type:varchar(50);default:'📋'" json:"icon"` // emoji 图标
	Color       string    `gorm:"type:varchar(20);default:'#007AFF'" json:"color"` // 主题色
	IsArchived  bool      `gorm:"default:false" json:"is_archived"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联
	Tasks []Task `gorm:"foreignKey:PlanID" json:"tasks,omitempty"`
}

// TableName 指定表名
func (Plan) TableName() string {
	return "plans"
}

// Task 任务模型
type Task struct {
	ID          uint64       `gorm:"primaryKey;autoIncrement" json:"id"`
	PlanID      uint64       `gorm:"index;not null" json:"plan_id"`
	ParentID    *uint64      `gorm:"index" json:"parent_id"` // 父任务ID，用于子任务
	UserID      uint64       `gorm:"index;not null" json:"user_id"`
	Title       string       `gorm:"type:varchar(200);not null" json:"title"`
	Description string       `gorm:"type:text" json:"description"`
	Priority    TaskPriority `gorm:"type:tinyint;default:0" json:"priority"`
	Status      TaskStatus   `gorm:"type:tinyint;default:0" json:"status"`
	DueDate     *time.Time   `gorm:"type:date" json:"due_date"`
	CompletedAt *time.Time   `json:"completed_at"`
	SortOrder   int          `gorm:"default:0" json:"sort_order"`
	CreatedAt   time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time    `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联 - 子任务
	SubTasks []Task `gorm:"foreignKey:ParentID" json:"sub_tasks,omitempty"`
}

// TableName 指定表名
func (Task) TableName() string {
	return "tasks"
}

// ========== 请求/响应模型 ==========

// CreatePlanRequest 创建规划请求
type CreatePlanRequest struct {
	Name        string `json:"name" binding:"required,max=100"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
}

// UpdatePlanRequest 更新规划请求
type UpdatePlanRequest struct {
	Name        *string `json:"name" binding:"omitempty,max=100"`
	Description *string `json:"description"`
	Icon        *string `json:"icon"`
	Color       *string `json:"color"`
	IsArchived  *bool   `json:"is_archived"`
}

// PlanListQuery 规划列表查询参数
type PlanListQuery struct {
	IncludeArchived bool `form:"include_archived"`
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	PlanID      uint64       `json:"plan_id" binding:"required"`
	ParentID    *uint64      `json:"parent_id"`
	Title       string       `json:"title" binding:"required,max=200"`
	Description string       `json:"description"`
	Priority    TaskPriority `json:"priority"`
	DueDate     *string      `json:"due_date"` // 格式: 2006-01-02
}

// UpdateTaskRequest 更新任务请求
type UpdateTaskRequest struct {
	Title       *string       `json:"title" binding:"omitempty,max=200"`
	Description *string       `json:"description"`
	Priority    *TaskPriority `json:"priority"`
	Status      *TaskStatus   `json:"status"`
	DueDate     *string       `json:"due_date"`
	SortOrder   *int          `json:"sort_order"`
}

// UpdateTaskStatusRequest 更新任务状态请求
type UpdateTaskStatusRequest struct {
	Status TaskStatus `json:"status"`
}

// TaskListQuery 任务列表查询参数
type TaskListQuery struct {
	PlanID   uint64      `form:"plan_id" binding:"required"`
	Status   *TaskStatus `form:"status"`
	Priority *TaskPriority `form:"priority"`
}

// PlanWithProgress 带进度的规划
type PlanWithProgress struct {
	Plan
	TotalTasks     int `json:"total_tasks"`
	CompletedTasks int `json:"completed_tasks"`
}
