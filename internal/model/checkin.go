package model

import (
	"time"
)

// RepeatType 重复类型
type RepeatType int8

const (
	RepeatTypeDaily    RepeatType = 0 // 每天
	RepeatTypeWeekday  RepeatType = 1 // 工作日
	RepeatTypeWeekend  RepeatType = 2 // 周末
	RepeatTypeCustom   RepeatType = 3 // 自定义星期
	RepeatTypeInterval RepeatType = 4 // 间隔N天
)

// CheckinItem 打卡项目模型
type CheckinItem struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64     `gorm:"index;not null" json:"user_id"`
	Name          string     `gorm:"type:varchar(100);not null" json:"name"`
	ScheduledTime string     `gorm:"type:time" json:"scheduled_time"` // 格式: "HH:MM"
	Icon          string     `gorm:"type:varchar(50)" json:"icon"`
	Color         string     `gorm:"type:varchar(20)" json:"color"`
	Remind        bool       `gorm:"default:false" json:"remind"`
	RepeatType    RepeatType `gorm:"type:tinyint;default:0" json:"repeat_type"`
	RepeatDays    string     `gorm:"type:varchar(20)" json:"repeat_days"` // 如 "1,3,5" 表示周一三五
	IntervalDays  int        `gorm:"default:1" json:"interval_days"`      // 间隔天数
	IsActive      bool       `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (CheckinItem) TableName() string {
	return "checkin_items"
}

// CheckinRecord 打卡记录模型
type CheckinRecord struct {
	ID        uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ItemID    uint64     `gorm:"index;not null" json:"item_id"`
	UserID    uint64     `gorm:"index;not null" json:"user_id"`
	CheckDate string     `gorm:"type:date;not null" json:"check_date"` // 格式: 2006-01-02
	CheckedAt *time.Time `json:"checked_at"`
	Note      string     `gorm:"type:text" json:"note"`

	// 关联
	Item *CheckinItem `gorm:"foreignKey:ItemID" json:"item,omitempty"`
}

// TableName 指定表名
func (CheckinRecord) TableName() string {
	return "checkin_records"
}

// CreateCheckinItemRequest 创建打卡项请求
type CreateCheckinItemRequest struct {
	Name          string     `json:"name" binding:"required,max=100"`
	ScheduledTime string     `json:"scheduled_time"` // 格式: "HH:MM"
	Icon          string     `json:"icon"`
	Color         string     `json:"color"`
	Remind        bool       `json:"remind"`
	RepeatType    RepeatType `json:"repeat_type"`
	RepeatDays    string     `json:"repeat_days"`
	IntervalDays  int        `json:"interval_days"`
}

// UpdateCheckinItemRequest 更新打卡项请求
type UpdateCheckinItemRequest struct {
	Name          string     `json:"name" binding:"max=100"`
	ScheduledTime string     `json:"scheduled_time"`
	Icon          string     `json:"icon"`
	Color         string     `json:"color"`
	Remind        *bool      `json:"remind"`
	RepeatType    RepeatType `json:"repeat_type"`
	RepeatDays    string     `json:"repeat_days"`
	IntervalDays  int        `json:"interval_days"`
	IsActive      *bool      `json:"is_active"`
}

// CreateCheckinRecordRequest 打卡请求
type CreateCheckinRecordRequest struct {
	ItemID    uint64 `json:"item_id" binding:"required"`
	CheckDate string `json:"check_date" binding:"required"` // 格式: 2006-01-02
	Note      string `json:"note"`
}

// CheckinRecordQuery 打卡记录查询参数
type CheckinRecordQuery struct {
	ItemID    uint64 `form:"item_id"`
	StartDate string `form:"start_date"` // 格式: 2006-01-02
	EndDate   string `form:"end_date"`   // 格式: 2006-01-02
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"page_size,default=50"`
}

// CalendarQuery 日历查询参数
type CalendarQuery struct {
	Year  int `form:"year" binding:"required"`
	Month int `form:"month" binding:"required,min=1,max=12"`
}

// CheckinStatistics 打卡统计
type CheckinStatistics struct {
	TotalItems     int                `json:"total_items"`      // 总打卡项数
	TodayCompleted int                `json:"today_completed"`  // 今日已完成
	TodayTotal     int                `json:"today_total"`      // 今日应完成
	WeekStreak     int                `json:"week_streak"`      // 连续打卡周数
	MonthlyStats   []MonthlyStatItem  `json:"monthly_stats"`    // 月度统计
}

// MonthlyStatItem 月度统计项
type MonthlyStatItem struct {
	ItemID   uint64 `json:"item_id"`
	ItemName string `json:"item_name"`
	Total    int    `json:"total"`     // 应打卡天数
	Done     int    `json:"done"`      // 已打卡天数
	Rate     float64 `json:"rate"`     // 完成率
}

// CalendarDayStatus 日历某天的状态
type CalendarDayStatus struct {
	Date      string `json:"date"`       // 日期
	Completed bool   `json:"completed"`  // 是否完成
	Note      string `json:"note"`       // 备注
}

// ItemCalendarData 单个打卡项的日历数据
type ItemCalendarData struct {
	CompletedDates []string `json:"completed_dates"` // 已完成日期列表
	CurrentStreak  int      `json:"current_streak"`  // 当前连续天数
	LongestStreak  int      `json:"longest_streak"`  // 最长连续天数
}
