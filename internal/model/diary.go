package model

import (
	"time"
)

// Diary 日记模型
type Diary struct {
	ID            uint64       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64       `gorm:"index;not null" json:"user_id"`
	Title         string       `gorm:"type:varchar(200)" json:"title"`
	Content       string       `gorm:"type:text" json:"content"` // 可为空，标题/内容/图片有一个即可
	ContentTokens string       `gorm:"type:text" json:"-"` // 分词后的内容，用于搜索
	Mood          *int8        `gorm:"type:tinyint" json:"mood"`      // 心情 1-5，可为 null
	Weather       *string      `gorm:"type:varchar(20)" json:"weather"` // 天气，可为 null
	DiaryDate     string       `gorm:"type:date;not null" json:"diary_date"` // 格式: 2006-01-02
	CreatedAt     time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time    `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联
	Images []DiaryImage `gorm:"foreignKey:DiaryID" json:"images,omitempty"`
}

// TableName 指定表名
func (Diary) TableName() string {
	return "diaries"
}

// DiaryImage 日记图片模型
type DiaryImage struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	DiaryID   uint64    `gorm:"index;not null" json:"diary_id"`
	ImagePath string    `gorm:"type:varchar(500);not null" json:"image_path"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (DiaryImage) TableName() string {
	return "diary_images"
}

// CreateDiaryRequest 创建日记请求
type CreateDiaryRequest struct {
	Title     string  `json:"title" binding:"max=200"`
	Content   string  `json:"content"` // 标题/内容/图片有一个即可
	Mood      *int8   `json:"mood"`
	Weather   *string `json:"weather"`
	DiaryDate string  `json:"diary_date" binding:"required"` // 格式: 2006-01-02
}

// UpdateDiaryRequest 更新日记请求
type UpdateDiaryRequest struct {
	Title     *string `json:"title" binding:"omitempty,max=200"`
	Content   *string `json:"content"`
	Mood      *int8   `json:"mood"`
	Weather   *string `json:"weather"`
	DiaryDate *string `json:"diary_date"` // 格式: 2006-01-02
}

// DiaryListQuery 日记列表查询参数
type DiaryListQuery struct {
	StartDate string `form:"start_date"` // 格式: 2006-01-02
	EndDate   string `form:"end_date"`   // 格式: 2006-01-02
	Mood      *int8  `form:"mood"`
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"page_size,default=20"`
}

// DiarySearchQuery 日记搜索查询参数
type DiarySearchQuery struct {
	Keyword  string `form:"keyword" binding:"required"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
}

// DiaryResponse 日记响应
type DiaryResponse struct {
	Diary
	ImageURLs []string `json:"image_urls"` // 图片URL列表
}
