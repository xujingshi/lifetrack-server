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
		CheckType:     req.CheckType,
		ContentType:   req.ContentType,
		AllowImage:    req.AllowImage,
		ValueUnit:     req.ValueUnit,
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
	if req.CheckType != nil {
		item.CheckType = *req.CheckType
	}
	if req.ContentType != nil {
		item.ContentType = *req.ContentType
	}
	if req.AllowImage != nil {
		item.AllowImage = *req.AllowImage
	}
	if req.ValueUnit != "" {
		item.ValueUnit = req.ValueUnit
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

	// 检查是否今天需要打卡（自由打卡类型不受此限制）
	if item.RepeatType != model.RepeatTypeFree && !s.shouldCheckinOnDate(item, req.CheckDate) {
		return nil, errors.New("该日期不需要打卡")
	}

	// 检查是否已打卡（自由打卡类型允许同一天多次记录 - 但目前先保持单次）
	existing, _ := s.checkinRepo.GetRecordByItemAndDate(req.ItemID, userID, req.CheckDate)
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
		ImageURL:  req.ImageURL,
		Value:     req.Value,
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
	records, err := s.checkinRepo.GetRecordsByItemAndMonth(itemID, userID, year, month)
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

	// 构建日期集合（只取日期部分，去掉可能的时间部分）
	dateSet := make(map[string]bool)
	for _, r := range records {
		// 只取前10个字符，即 "2006-01-02" 格式
		dateStr := r.CheckDate
		if len(dateStr) > 10 {
			dateStr = dateStr[:10]
		}
		dateSet[dateStr] = true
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
			// 比较天数差是否为1，而不是比较小时数
			daysDiff := int(currDate.Sub(prevDate).Hours() / 24)
			if daysDiff == 1 {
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

	// 统计今日应完成和已完成（不包含自由打卡类型）
	todayTotal := 0
	todayCompleted := 0

	for _, item := range items {
		// 自由打卡类型不计入统计
		if item.RepeatType == model.RepeatTypeFree {
			continue
		}
		if s.shouldCheckinOnDate(&item, today) {
			todayTotal++
			record, _ := s.checkinRepo.GetRecordByItemAndDate(item.ID, userID, today)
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
		// 自由打卡类型：统计本月记录次数，不计算完成率
		if item.RepeatType == model.RepeatTypeFree {
			records, _ := s.checkinRepo.GetRecordsByItemAndMonth(item.ID, userID, year, month)
			monthlyStats = append(monthlyStats, model.MonthlyStatItem{
				ItemID:   item.ID,
				ItemName: item.Name,
				Total:    0,  // 自由打卡没有应完成数
				Done:     len(records),
				Rate:     0,  // 不计算完成率
			})
			continue
		}

		total := 0
		done := 0

		for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
			dateStr := d.Format("2006-01-02")
			if s.shouldCheckinOnDate(&item, dateStr) {
				total++
				record, _ := s.checkinRepo.GetRecordByItemAndDate(item.ID, userID, dateStr)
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

// GetDetailedStatistics 获取单个打卡项的详细统计
func (s *CheckinService) GetDetailedStatistics(itemID, userID uint64, period string) (*model.DetailedStatistics, error) {
	// 检查打卡项是否存在
	item, err := s.checkinRepo.GetItemByID(itemID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("打卡项不存在")
		}
		return nil, err
	}

	now := time.Now()
	var startDate, endDate time.Time

	switch period {
	case "week":
		// 最近7天
		startDate = now.AddDate(0, 0, -6)
		endDate = now
	case "month":
		// 最近30天
		startDate = now.AddDate(0, 0, -29)
		endDate = now
	case "year":
		// 最近365天
		startDate = now.AddDate(-1, 0, 0)
		endDate = now
	default:
		startDate = now.AddDate(0, 0, -6)
		endDate = now
	}

	// 获取日期范围内的所有记录
	records, err := s.checkinRepo.GetRecordsByItemAndDateRange(itemID, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	// 构建日期->记录映射
	recordMap := make(map[string]*model.CheckinRecord)
	for i := range records {
		dateStr := records[i].CheckDate
		if len(dateStr) > 10 {
			dateStr = dateStr[:10]
		}
		recordMap[dateStr] = &records[i]
	}

	// 统计数据
	var trendData []model.TrendDataPoint
	totalDays := 0
	completedDays := 0
	weekdayCount := make(map[int]int) // 统计每个星期几的打卡次数
	var values []float64              // 收集所有数值

	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		shouldCheck := s.shouldCheckinOnDate(item, dateStr)

		var point model.TrendDataPoint
		point.Date = dateStr

		if shouldCheck {
			totalDays++
			point.Total = 1
		}

		if record, ok := recordMap[dateStr]; ok {
			completedDays++
			point.Completed = 1
			weekday := int(d.Weekday())
			weekdayCount[weekday]++

			if record.Value != nil {
				point.Value = record.Value
				values = append(values, *record.Value)
			}
		}

		trendData = append(trendData, point)
	}

	// 计算完成率
	completionRate := 0.0
	if totalDays > 0 {
		completionRate = float64(completedDays) / float64(totalDays) * 100
	}

	// 计算连续天数
	currentStreak, longestStreak := s.calculateStreaks(itemID, userID)

	// 找出最佳打卡日
	bestDay := ""
	maxCount := 0
	dayNames := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	for weekday, count := range weekdayCount {
		if count > maxCount {
			maxCount = count
			bestDay = dayNames[weekday]
		}
	}

	// 计算数值统计（仅数值型打卡）
	var avgValue, maxValue, minValue *float64
	if len(values) > 0 && item.CheckType == model.CheckTypeRecord && item.ContentType == model.ContentTypeNumber {
		sum := 0.0
		max := values[0]
		min := values[0]
		for _, v := range values {
			sum += v
			if v > max {
				max = v
			}
			if v < min {
				min = v
			}
		}
		avg := sum / float64(len(values))
		avgValue = &avg
		maxValue = &max
		minValue = &min
	}

	return &model.DetailedStatistics{
		Period:         period,
		TrendData:      trendData,
		TotalDays:      totalDays,
		CompletedDays:  completedDays,
		CompletionRate: completionRate,
		CurrentStreak:  currentStreak,
		LongestStreak:  longestStreak,
		BestDay:        bestDay,
		AvgValue:       avgValue,
		MaxValue:       maxValue,
		MinValue:       minValue,
	}, nil
}

// GetOverallStatistics 获取综合统计
func (s *CheckinService) GetOverallStatistics(userID uint64, period string) (*model.OverallStatistics, error) {
	now := time.Now()
	var startDate, endDate time.Time

	switch period {
	case "week":
		startDate = now.AddDate(0, 0, -6)
		endDate = now
	case "month":
		startDate = now.AddDate(0, 0, -29)
		endDate = now
	case "year":
		startDate = now.AddDate(-1, 0, 0)
		endDate = now
	default:
		startDate = now.AddDate(0, 0, -6)
		endDate = now
	}

	// 获取所有活跃打卡项
	items, err := s.checkinRepo.ListItems(userID, true)
	if err != nil {
		return nil, err
	}

	// 获取日期范围内的所有记录
	allRecords, err := s.checkinRepo.GetRecordsByDateRange(userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	// 统计数据
	totalCheckIns := len(allRecords)
	weekdayCount := make([]int, 7)                  // 每周各天打卡次数
	activeDaysSet := make(map[string]bool)          // 活跃天数
	dateRecordCount := make(map[string]int)         // 每天的打卡次数
	dateTotalCount := make(map[string]int)          // 每天应打卡次数
	itemRecordCount := make(map[uint64]int)         // 每个打卡项的完成次数
	itemTotalCount := make(map[uint64]int)          // 每个打卡项应完成次数

	// 统计每天应打卡次数
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		for _, item := range items {
			if item.RepeatType == model.RepeatTypeFree {
				continue // 自由打卡不计入
			}
			if s.shouldCheckinOnDate(&item, dateStr) {
				dateTotalCount[dateStr]++
				itemTotalCount[item.ID]++
			}
		}
	}

	// 统计打卡记录
	for _, record := range allRecords {
		dateStr := record.CheckDate
		if len(dateStr) > 10 {
			dateStr = dateStr[:10]
		}
		activeDaysSet[dateStr] = true
		dateRecordCount[dateStr]++
		itemRecordCount[record.ItemID]++

		// 统计星期分布
		if date, err := time.Parse("2006-01-02", dateStr); err == nil {
			weekday := int(date.Weekday())
			weekdayCount[weekday]++
		}
	}

	// 计算活跃天数
	activeDays := len(activeDaysSet)

	// 计算平均完成率
	totalRequired := 0
	totalCompleted := 0
	for dateStr, total := range dateTotalCount {
		totalRequired += total
		if completed, ok := dateRecordCount[dateStr]; ok {
			if completed > total {
				totalCompleted += total
			} else {
				totalCompleted += completed
			}
		}
	}
	completionRate := 0.0
	if totalRequired > 0 {
		completionRate = float64(totalCompleted) / float64(totalRequired)
	}

	// 计算连续天数
	currentStreak, longestStreak := s.calculateOverallStreaks(userID, allRecords, dateTotalCount)

	// 找出最佳打卡日
	bestWeekday := 0
	maxCount := 0
	for day, count := range weekdayCount {
		if count > maxCount {
			maxCount = count
			bestWeekday = day
		}
	}

	// 生成趋势数据
	var trendData []model.DailyTrend
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		trendData = append(trendData, model.DailyTrend{
			Date:      dateStr,
			Completed: dateRecordCount[dateStr],
			Total:     dateTotalCount[dateStr],
		})
	}

	// 生成打卡项排行
	var itemRankings []model.ItemRanking
	for _, item := range items {
		completed := itemRecordCount[item.ID]
		total := itemTotalCount[item.ID]
		rate := 0.0
		if total > 0 {
			rate = float64(completed) / float64(total)
		} else if item.RepeatType == model.RepeatTypeFree {
			// 自由打卡显示完成次数
			total = 0
			rate = 0
		}
		itemRankings = append(itemRankings, model.ItemRanking{
			ItemID:         item.ID,
			ItemName:       item.Name,
			CompletedCount: completed,
			TotalCount:     total,
			CompletionRate: rate,
		})
	}

	// 按完成率排序
	for i := 0; i < len(itemRankings); i++ {
		for j := i + 1; j < len(itemRankings); j++ {
			if itemRankings[i].CompletionRate < itemRankings[j].CompletionRate {
				itemRankings[i], itemRankings[j] = itemRankings[j], itemRankings[i]
			}
		}
	}

	return &model.OverallStatistics{
		TotalCheckIns:       totalCheckIns,
		ActiveDays:          activeDays,
		CompletionRate:      completionRate,
		CurrentStreak:       currentStreak,
		LongestStreak:       longestStreak,
		BestWeekday:         bestWeekday,
		WeekdayDistribution: weekdayCount,
		TrendData:           trendData,
		ItemRankings:        itemRankings,
	}, nil
}

// calculateOverallStreaks 计算综合连续天数
func (s *CheckinService) calculateOverallStreaks(userID uint64, records []model.CheckinRecord, dateTotalCount map[string]int) (current, longest int) {
	if len(records) == 0 {
		return 0, 0
	}

	// 构建日期->完成数映射
	dateCompleted := make(map[string]int)
	for _, r := range records {
		dateStr := r.CheckDate
		if len(dateStr) > 10 {
			dateStr = dateStr[:10]
		}
		dateCompleted[dateStr]++
	}

	// 判断某天是否全部完成
	isFullyCompleted := func(dateStr string) bool {
		total := dateTotalCount[dateStr]
		completed := dateCompleted[dateStr]
		return total > 0 && completed >= total
	}

	today := time.Now()
	todayStr := today.Format("2006-01-02")

	// 计算当前连续天数
	current = 0
	checkDate := today
	if !isFullyCompleted(todayStr) {
		checkDate = today.AddDate(0, 0, -1)
	}
	for {
		dateStr := checkDate.Format("2006-01-02")
		if isFullyCompleted(dateStr) {
			current++
			checkDate = checkDate.AddDate(0, 0, -1)
		} else {
			break
		}
	}

	// 计算最长连续天数
	var dates []string
	for date := range dateTotalCount {
		if isFullyCompleted(date) {
			dates = append(dates, date)
		}
	}

	// 排序
	for i := 0; i < len(dates); i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[i] > dates[j] {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}

	longest = 0
	streak := 0
	for i, dateStr := range dates {
		if i == 0 {
			streak = 1
		} else {
			prevDate, _ := time.Parse("2006-01-02", dates[i-1])
			currDate, _ := time.Parse("2006-01-02", dateStr)
			daysDiff := int(currDate.Sub(prevDate).Hours() / 24)
			if daysDiff == 1 {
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
		// RepeatDays 格式: "1,3,5" 表示周一三五（1=周一, 7=周日）
		if item.RepeatDays == "" {
			return false
		}
		days := strings.Split(item.RepeatDays, ",")
		// Go Weekday(): 0=周日, 1=周一, ..., 6=周六
		// RepeatDays: 1=周一, ..., 7=周日
		// 转换: Go 0 -> 7, Go 1-6 -> 1-6
		adjustedWeekday := weekday
		if weekday == 0 {
			adjustedWeekday = 7
		}
		for _, d := range days {
			day, _ := strconv.Atoi(strings.TrimSpace(d))
			if day == adjustedWeekday {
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

	case model.RepeatTypeFree:
		// 自由打卡类型不需要每天打卡，用户随时可以记录
		return false

	default:
		return true
	}
}
