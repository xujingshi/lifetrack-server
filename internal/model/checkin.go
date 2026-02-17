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
	RepeatTypeFree     RepeatType = 5 // 自由打卡（不定时记录，如体重）
)

// CheckType 打卡类型
type CheckType int8

const (
	CheckTypeNormal CheckType = 0 // 默认打卡（点击即完成）
	CheckTypeRecord CheckType = 1 // 记录模式（可记录文案/数值和图片）
)

// ContentType 记录模式下的内容类型
type ContentType int8

const (
	ContentTypeText   ContentType = 0 // 字符串文案（默认）
	ContentTypeNumber ContentType = 1 // 数字
)

// CheckinItem 打卡项目模型
type CheckinItem struct {
	ID            uint64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint64      `gorm:"index;not null" json:"user_id"`
	Name          string      `gorm:"type:varchar(100);not null" json:"name"`
	ScheduledTime string      `gorm:"type:time" json:"scheduled_time"` // 格式: "HH:MM"
	Icon          string      `gorm:"type:varchar(50)" json:"icon"`
	Color         string      `gorm:"type:varchar(20)" json:"color"`
	Remind        bool        `gorm:"default:false" json:"remind"`
	RepeatType    RepeatType  `gorm:"type:tinyint;default:0" json:"repeat_type"`
	RepeatDays    string      `gorm:"type:varchar(20)" json:"repeat_days"` // 如 "1,3,5" 表示周一三五
	IntervalDays  int         `gorm:"default:1" json:"interval_days"`      // 间隔天数
	CheckType     CheckType   `gorm:"type:tinyint;default:0" json:"check_type"`
	ContentType   ContentType `gorm:"type:tinyint;default:0" json:"content_type"` // 记录模式下: 0=字符串, 1=数字
	AllowImage    bool        `gorm:"default:false" json:"allow_image"`           // 记录模式下是否允许图片
	ValueUnit     string      `gorm:"type:varchar(20)" json:"value_unit"`         // 数值单位，如 "kg"、"步"
	IsActive      bool        `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time   `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (CheckinItem) TableName() string {
	return "checkin_items"
}

// CheckinRecord 打卡记录模型
// 唯一约束: 同一打卡项在同一天只能有一条记录
type CheckinRecord struct {
	ID        uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ItemID    uint64     `gorm:"uniqueIndex:idx_item_date;not null" json:"item_id"`
	UserID    uint64     `gorm:"index;not null" json:"user_id"`
	CheckDate string     `gorm:"uniqueIndex:idx_item_date;type:date;not null" json:"check_date"` // 格式: 2006-01-02
	CheckedAt *time.Time `json:"checked_at"`
	Note      string     `gorm:"type:text" json:"note"`
	ImageURL  string     `gorm:"type:varchar(500)" json:"image_url"` // 图片URL
	Value     *float64   `gorm:"type:decimal(10,2)" json:"value"`    // 数值（如体重）

	// 关联
	Item *CheckinItem `gorm:"foreignKey:ItemID" json:"item,omitempty"`
}

// TableName 指定表名
func (CheckinRecord) TableName() string {
	return "checkin_records"
}

// CreateCheckinItemRequest 创建打卡项请求
type CreateCheckinItemRequest struct {
	Name          string      `json:"name" binding:"required,max=100"`
	ScheduledTime string      `json:"scheduled_time"` // 格式: "HH:MM"
	Icon          string      `json:"icon"`
	Color         string      `json:"color"`
	Remind        bool        `json:"remind"`
	RepeatType    RepeatType  `json:"repeat_type"`
	RepeatDays    string      `json:"repeat_days"`
	IntervalDays  int         `json:"interval_days"`
	CheckType     CheckType   `json:"check_type"`
	ContentType   ContentType `json:"content_type"` // 记录模式: 0=字符串, 1=数字
	AllowImage    bool        `json:"allow_image"`  // 记录模式是否允许图片
	ValueUnit     string      `json:"value_unit"`
}

// UpdateCheckinItemRequest 更新打卡项请求
type UpdateCheckinItemRequest struct {
	Name          string       `json:"name" binding:"max=100"`
	ScheduledTime string       `json:"scheduled_time"`
	Icon          string       `json:"icon"`
	Color         string       `json:"color"`
	Remind        *bool        `json:"remind"`
	RepeatType    RepeatType   `json:"repeat_type"`
	RepeatDays    string       `json:"repeat_days"`
	IntervalDays  int          `json:"interval_days"`
	CheckType     *CheckType   `json:"check_type"`
	ContentType   *ContentType `json:"content_type"`
	AllowImage    *bool        `json:"allow_image"`
	ValueUnit     string       `json:"value_unit"`
	IsActive      *bool        `json:"is_active"`
}

// CreateCheckinRecordRequest 打卡请求
type CreateCheckinRecordRequest struct {
	ItemID    uint64   `json:"item_id" binding:"required"`
	CheckDate string   `json:"check_date" binding:"required"` // 格式: 2006-01-02
	Note      string   `json:"note"`
	ImageURL  string   `json:"image_url"`
	Value     *float64 `json:"value"`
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

// UploadImageResponse 图片上传响应
type UploadImageResponse struct {
	ImageURL string `json:"image_url"`
}

// DetailedStatisticsQuery 详细统计查询参数
type DetailedStatisticsQuery struct {
	Period string `form:"period" binding:"required,oneof=week month year"`
}

// DetailedStatistics 详细统计数据
type DetailedStatistics struct {
	Period         string           `json:"period"`
	TrendData      []TrendDataPoint `json:"trend_data"`
	TotalDays      int              `json:"total_days"`
	CompletedDays  int              `json:"completed_days"`
	CompletionRate float64          `json:"completion_rate"`
	CurrentStreak  int              `json:"current_streak"`
	LongestStreak  int              `json:"longest_streak"`
	BestDay        string           `json:"best_day"`   // 打卡最多的星期
	AvgValue       *float64         `json:"avg_value"`  // 数值型平均值
	MaxValue       *float64         `json:"max_value"`  // 数值型最大值
	MinValue       *float64         `json:"min_value"`  // 数值型最小值
}

// TrendDataPoint 趋势数据点
type TrendDataPoint struct {
	Date      string   `json:"date"`
	Completed int      `json:"completed"`
	Total     int      `json:"total"`
	Value     *float64 `json:"value"` // 数值型打卡
}

// OverallStatisticsQuery 综合统计查询参数
type OverallStatisticsQuery struct {
	Period string `form:"period" binding:"required,oneof=week month year"`
}

// OverallStatistics 综合统计数据
type OverallStatistics struct {
	TotalCheckIns       int           `json:"total_check_ins"`       // 总打卡次数
	ActiveDays          int           `json:"active_days"`           // 活跃天数
	CompletionRate      float64       `json:"completion_rate"`       // 平均完成率
	CurrentStreak       int           `json:"current_streak"`        // 当前连续天数
	LongestStreak       int           `json:"longest_streak"`        // 最长连续天数
	BestWeekday         int           `json:"best_weekday"`          // 最佳打卡日 (0=周日, 1=周一, ...)
	WeekdayDistribution []int         `json:"weekday_distribution"`  // 每周各天打卡次数
	TrendData           []DailyTrend  `json:"trend_data"`            // 趋势数据
	ItemRankings        []ItemRanking `json:"item_rankings"`         // 打卡项排行
}

// DailyTrend 每日趋势数据
type DailyTrend struct {
	Date      string `json:"date"`
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
}

// ItemRanking 打卡项排行
type ItemRanking struct {
	ItemID         uint64  `json:"item_id"`
	ItemName       string  `json:"item_name"`
	CompletedCount int     `json:"completed_count"`
	TotalCount     int     `json:"total_count"`
	CompletionRate float64 `json:"completion_rate"`
}
