package model

import (
	"time"
)

// PlanStatus 规划状态
type PlanStatus int8

const (
	PlanStatusTodo       PlanStatus = 0 // 待办
	PlanStatusInProgress PlanStatus = 1 // 进行中
	PlanStatusDone       PlanStatus = 2 // 已完成
)

// PlanPriority 规划优先级
type PlanPriority int8

const (
	PlanPriorityLow    PlanPriority = 0 // 低
	PlanPriorityMedium PlanPriority = 1 // 中
	PlanPriorityHigh   PlanPriority = 2 // 高
)

// Plan 规划模型
type Plan struct {
	ID          uint64       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64       `gorm:"index;not null" json:"user_id"`
	Title       string       `gorm:"type:varchar(200);not null" json:"title"`
	Description string       `gorm:"type:text" json:"description"`
	DueDate     *time.Time   `gorm:"type:date" json:"due_date"`
	Priority    PlanPriority `gorm:"type:tinyint;default:0" json:"priority"`
	Status      PlanStatus   `gorm:"type:tinyint;default:0" json:"status"`
	CreatedAt   time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time    `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (Plan) TableName() string {
	return "plans"
}

// CreatePlanRequest 创建规划请求
type CreatePlanRequest struct {
	Title       string       `json:"title" binding:"required,max=200"`
	Description string       `json:"description"`
	DueDate     string       `json:"due_date"` // 格式: 2006-01-02
	Priority    PlanPriority `json:"priority"`
}

// UpdatePlanRequest 更新规划请求
type UpdatePlanRequest struct {
	Title       string       `json:"title" binding:"max=200"`
	Description string       `json:"description"`
	DueDate     string       `json:"due_date"`
	Priority    PlanPriority `json:"priority"`
	Status      PlanStatus   `json:"status"`
}

// UpdatePlanStatusRequest 更新规划状态请求
type UpdatePlanStatusRequest struct {
	Status PlanStatus `json:"status" binding:"required"`
}

// PlanListQuery 规划列表查询参数
type PlanListQuery struct {
	Status   *PlanStatus `form:"status"`
	Priority *PlanPriority `form:"priority"`
	Page     int         `form:"page,default=1"`
	PageSize int         `form:"page_size,default=20"`
}
