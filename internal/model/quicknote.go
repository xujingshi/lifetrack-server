package model

import (
	"time"
)

// QuickNote 快速笔记模型（咻）
type QuickNote struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64    `gorm:"index;not null" json:"user_id"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	IsVoice   bool      `gorm:"default:false" json:"is_voice"` // 是否语音输入
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (QuickNote) TableName() string {
	return "quick_notes"
}

// CreateQuickNoteRequest 创建快速笔记请求
type CreateQuickNoteRequest struct {
	Content string `json:"content" binding:"required"`
	IsVoice bool   `json:"is_voice"`
}

// QuickNoteListQuery 快速笔记列表查询参数
type QuickNoteListQuery struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=50"`
	Keyword  string `form:"keyword"`
}

// UpdateQuickNoteRequest 更新快速笔记请求
type UpdateQuickNoteRequest struct {
	Content string `json:"content" binding:"required"`
}
