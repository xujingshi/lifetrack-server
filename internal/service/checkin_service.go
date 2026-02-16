package service

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/repository"
	"gorm.io/gorm"
)

// CheckinService 打卡服务
type CheckinService struct {
	checkinRepo *repository.CheckinRepository
}

// NewCheckinService 创建打卡服务
func NewCheckinService(checkinRepo *repository.CheckinRepository) *CheckinService {
	return &CheckinService{checkinRepo: checkinRepo}
}

// ========== 打卡项相关 ==========

// CreateItem 创建打卡项
func (s *CheckinService) CreateItem(userID uint64, req *model.CreateCheckinItemRequest) (*model.CheckinItem, error) {
	item := &model.CheckinItem{
		UserID:        userID,
		Name:          req.Name,
		ScheduledTime: req.ScheduledTime,
		Icon:          req.Icon,
		Color:         req.Color,
		Remind:        req.Remind,
		RepeatType:    req.RepeatType,
		RepeatDays:    req.RepeatDays,
		IntervalDays:  req.IntervalDays,
		IsActive:      true,
	}

	if item.IntervalDays <= 0 {
		item.IntervalDays = 1
	}

	if err := s.checkinRepo.CreateItem(item); err != nil {
		return nil, err
	}

	return item, nil
}

// GetItemByID 获取打卡项详情
func (s *CheckinService) GetItemByID(id, userID uint64) (*model.CheckinItem, error) {
	item, err := s.checkinRepo.GetItemByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("打卡项不存在")
		}
		return nil, err
	}
	return item, nil
}

// UpdateItem 更新打卡项
func (s *CheckinService) UpdateItem(id, userID uint64, req *model.UpdateCheckinItemRequest) (*model.CheckinItem, error) {
	item, err := s.checkinRepo.GetItemByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("打卡项不存在")
		}
		return nil, err
	}

	// 更新字段
	if req.Name != "" {
		item.Name = req.Name
	}
	if req.ScheduledTime != "" {
		item.ScheduledTime = req.ScheduledTime
	}
	if req.Icon != "" {
		item.Icon = req.Icon
	}
	if req.Color != "" {
		item.Color = req.Color
	}
	if req.Remind != nil {
		item.Remind = *req.Remind
	}
	item.RepeatType = req.RepeatType
	if req.RepeatDays != "" {
		item.RepeatDays = req.RepeatDays
	}
	if req.IntervalDays > 0 {
		item.IntervalDays = req.IntervalDays
	}
	if req.IsActive != nil {
		item.IsActive = *req.IsActive
	}

	if err := s.checkinRepo.UpdateItem(item); err != nil {
		return nil, err
	}

	return item, nil
}

// DeleteItem 删除打卡项
func (s *CheckinService) DeleteItem(id, userID uint64) error {
	_, err := s.checkinRepo.GetItemByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("打卡项不存在")
		}
		return err
	}

	return s.checkinRepo.DeleteItem(id, userID)
}

// ListItems 获取打卡项列表
func (s *CheckinService) ListItems(userID uint64, activeOnly bool) ([]model.CheckinItem, error) {
	return s.checkinRepo.ListItems(userID, activeOnly)
}

// ========== 打卡记录相关 ==========

// CreateRecord 打卡
func (s *CheckinService) CreateRecord(userID uint64, req *model.CreateCheckinRecordRequest) (*model.CheckinRecord, error) {
	// 检查打卡项是否存在
	item, err := s.checkinRepo.GetItemByID(req.ItemID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("打卡项不存在")
		}
		return nil, err
	}

	// 检查是否今天需要打卡
	if !s.shouldCheckinOnDate(item, req.CheckDate) {
		return nil, errors.New("该日期不需要打卡")
	}

	// 检查是否已打卡
	existing, _ := s.checkinRepo.GetRecordByItemAndDate(req.ItemID, req.CheckDate)
	if existing != nil {
		return nil, errors.New("该日期已打卡")
	}

	now := time.Now()
	record := &model.CheckinRecord{
		ItemID:    req.ItemID,
		UserID:    userID,
		CheckDate: req.CheckDate,
		CheckedAt: &now,
		Note:      req.Note,
	}

	if err := s.checkinRepo.CreateRecord(record); err != nil {
		return nil, err
	}

	// 加载关联的 Item
	record.Item = item

	return record, nil
}

// DeleteRecord 取消打卡
func (s *CheckinService) DeleteRecord(id, userID uint64) error {
	_, err := s.checkinRepo.GetRecordByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("打卡记录不存在")
		}
		return err
	}

	return s.checkinRepo.DeleteRecord(id, userID)
}

// ListRecords 获取打卡记录列表
func (s *CheckinService) ListRecords(userID uint64, query *model.CheckinRecordQuery) ([]model.CheckinRecord, int64, error) {
	// 参数校验
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 50
	}

	return s.checkinRepo.ListRecords(userID, query)
}

// GetCalendar 获取某打卡项的日历完成情况
func (s *CheckinService) GetCalendar(itemID, userID uint64, year, month int) (*model.ItemCalendarData, error) {
	// 检查打卡项是否存在
	_, err := s.checkinRepo.GetItemByID(itemID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("打卡项不存在")
		}
		return nil, err
	}

	// 获取该月所有打卡记录
	records, err := s.checkinRepo.GetRecordsByItemAndMonth(itemID, year, month)
	if err != nil {
		return nil, err
	}

	// 收集已完成日期（确保格式为 YYYY-MM-DD）
	var completedDates []string
	for _, record := range records {
		// 如果日期包含时间部分，只取日期
		dateStr := record.CheckDate
		if len(dateStr) > 10 {
			dateStr = dateStr[:10]
		}
		completedDates = append(completedDates, dateStr)
	}

	// 计算连续打卡天数
	currentStreak, longestStreak := s.calculateStreaks(itemID, userID)

	return &model.ItemCalendarData{
		CompletedDates: completedDates,
		CurrentStreak:  currentStreak,
		LongestStreak:  longestStreak,
	}, nil
}

// calculateStreaks 计算当前和最长连续打卡天数
func (s *CheckinService) calculateStreaks(itemID, userID uint64) (current, longest int) {
	// 获取该打卡项所有历史记录
	records, err := s.checkinRepo.GetAllRecordsByItem(itemID, userID)
	if err != nil || len(records) == 0 {
		return 0, 0
	}

	// 构建日期集合
	dateSet := make(map[string]bool)
	for _, r := range records {
		dateSet[r.CheckDate] = true
	}

	today := time.Now()
	todayStr := today.Format("2006-01-02")

	// 计算当前连续天数（从今天或昨天开始向前数）
	current = 0
	checkDate := today
	// 如果今天没打卡，从昨天开始数
	if !dateSet[todayStr] {
		checkDate = today.AddDate(0, 0, -1)
	}
	for {
		dateStr := checkDate.Format("2006-01-02")
		if dateSet[dateStr] {
			current++
			checkDate = checkDate.AddDate(0, 0, -1)
		} else {
			break
		}
	}

	// 计算最长连续天数
	longest = 0
	streak := 0
	var dates []string
	for date := range dateSet {
		dates = append(dates, date)
	}
	// 按日期排序
	for i := 0; i < len(dates); i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[i] > dates[j] {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}

	for i, dateStr := range dates {
		if i == 0 {
			streak = 1
		} else {
			prevDate, _ := time.Parse("2006-01-02", dates[i-1])
			currDate, _ := time.Parse("2006-01-02", dateStr)
			if currDate.Sub(prevDate).Hours() == 24 {
				streak++
			} else {
				streak = 1
			}
		}
		if streak > longest {
			longest = streak
		}
	}

	return current, longest
}

// GetStatistics 获取打卡统计
func (s *CheckinService) GetStatistics(userID uint64) (*model.CheckinStatistics, error) {
	// 获取所有活跃打卡项
	items, err := s.checkinRepo.ListItems(userID, true)
	if err != nil {
		return nil, err
	}

	totalItems := len(items)
	today := time.Now().Format("2006-01-02")

	// 统计今日应完成和已完成
	todayTotal := 0
	todayCompleted := 0

	for _, item := range items {
		if s.shouldCheckinOnDate(&item, today) {
			todayTotal++
			record, _ := s.checkinRepo.GetRecordByItemAndDate(item.ID, today)
			if record != nil {
				todayCompleted++
			}
		}
	}

	// 获取本月统计
	now := time.Now()
	year, month := now.Year(), int(now.Month())
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := now

	var monthlyStats []model.MonthlyStatItem
	for _, item := range items {
		total := 0
		done := 0

		for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
			dateStr := d.Format("2006-01-02")
			if s.shouldCheckinOnDate(&item, dateStr) {
				total++
				record, _ := s.checkinRepo.GetRecordByItemAndDate(item.ID, dateStr)
				if record != nil {
					done++
				}
			}
		}

		rate := 0.0
		if total > 0 {
			rate = float64(done) / float64(total) * 100
		}

		monthlyStats = append(monthlyStats, model.MonthlyStatItem{
			ItemID:   item.ID,
			ItemName: item.Name,
			Total:    total,
			Done:     done,
			Rate:     rate,
		})
	}

	return &model.CheckinStatistics{
		TotalItems:     totalItems,
		TodayCompleted: todayCompleted,
		TodayTotal:     todayTotal,
		MonthlyStats:   monthlyStats,
	}, nil
}

// shouldCheckinOnDate 判断某日期是否需要打卡
func (s *CheckinService) shouldCheckinOnDate(item *model.CheckinItem, dateStr string) bool {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return false
	}

	weekday := int(date.Weekday()) // 0=周日, 1=周一, ..., 6=周六

	switch item.RepeatType {
	case model.RepeatTypeDaily:
		return true

	case model.RepeatTypeWeekday:
		return weekday >= 1 && weekday <= 5

	case model.RepeatTypeWeekend:
		return weekday == 0 || weekday == 6

	case model.RepeatTypeCustom:
		// RepeatDays 格式: "1,3,5" 表示周一三五
		if item.RepeatDays == "" {
			return false
		}
		days := strings.Split(item.RepeatDays, ",")
		for _, d := range days {
			day, _ := strconv.Atoi(strings.TrimSpace(d))
			if day == weekday {
				return true
			}
		}
		return false

	case model.RepeatTypeInterval:
		// 间隔N天打卡一次，从创建日期开始计算
		if item.IntervalDays <= 0 {
			return true
		}
		createdDate := item.CreatedAt.Truncate(24 * time.Hour)
		checkDate := date.Truncate(24 * time.Hour)
		daysDiff := int(checkDate.Sub(createdDate).Hours() / 24)
		return daysDiff%item.IntervalDays == 0

	default:
		return true
	}
}
