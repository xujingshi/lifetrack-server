package repository

import (
	"time"

	"github.com/xujingshi/lifetrack-server/internal/model"
	"gorm.io/gorm"
)

// CheckinRepository 打卡数据访问
type CheckinRepository struct {
	db *gorm.DB
}

// NewCheckinRepository 创建打卡仓库
func NewCheckinRepository(db *gorm.DB) *CheckinRepository {
	return &CheckinRepository{db: db}
}

// ========== 打卡项相关 ==========

// CreateItem 创建打卡项
func (r *CheckinRepository) CreateItem(item *model.CheckinItem) error {
	return r.db.Create(item).Error
}

// GetItemByID 根据ID获取打卡项
func (r *CheckinRepository) GetItemByID(id, userID uint64) (*model.CheckinItem, error) {
	var item model.CheckinItem
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateItem 更新打卡项
func (r *CheckinRepository) UpdateItem(item *model.CheckinItem) error {
	return r.db.Save(item).Error
}

// DeleteItem 删除打卡项
func (r *CheckinRepository) DeleteItem(id, userID uint64) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.CheckinItem{}).Error
}

// ListItems 获取打卡项列表
func (r *CheckinRepository) ListItems(userID uint64, activeOnly bool) ([]model.CheckinItem, error) {
	var items []model.CheckinItem
	db := r.db.Debug().Where("user_id = ?", userID)
	if activeOnly {
		db = db.Where("is_active = ?", true)
	}
	err := db.Order("created_at ASC").Find(&items).Error
	// 调试输出
	for i, item := range items {
		println("DEBUG ListItems: item", i, "name:", item.Name, "check_type:", int(item.CheckType), "value_unit:", item.ValueUnit)
	}
	return items, err
}

// CountActiveItems 统计活跃打卡项数量
func (r *CheckinRepository) CountActiveItems(userID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&model.CheckinItem{}).Where("user_id = ? AND is_active = ?", userID, true).Count(&count).Error
	return count, err
}

// ========== 打卡记录相关 ==========

// CreateRecord 创建打卡记录
func (r *CheckinRepository) CreateRecord(record *model.CheckinRecord) error {
	return r.db.Create(record).Error
}

// GetRecordByID 根据ID获取打卡记录
func (r *CheckinRepository) GetRecordByID(id, userID uint64) (*model.CheckinRecord, error) {
	var record model.CheckinRecord
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// DeleteRecord 删除打卡记录
func (r *CheckinRepository) DeleteRecord(id, userID uint64) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.CheckinRecord{}).Error
}

// GetRecordByItemAndDate 根据打卡项和日期获取记录
func (r *CheckinRepository) GetRecordByItemAndDate(itemID, userID uint64, checkDate string) (*model.CheckinRecord, error) {
	var record model.CheckinRecord
	err := r.db.Where("item_id = ? AND user_id = ? AND check_date = ?", itemID, userID, checkDate).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// ListRecords 获取打卡记录列表
func (r *CheckinRepository) ListRecords(userID uint64, query *model.CheckinRecordQuery) ([]model.CheckinRecord, int64, error) {
	var records []model.CheckinRecord
	var total int64

	db := r.db.Model(&model.CheckinRecord{}).Where("user_id = ?", userID)

	// 过滤条件
	if query.ItemID > 0 {
		db = db.Where("item_id = ?", query.ItemID)
	}
	if query.StartDate != "" {
		db = db.Where("check_date >= ?", query.StartDate)
	}
	if query.EndDate != "" {
		db = db.Where("check_date <= ?", query.EndDate)
	}

	// 获取总数
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询，预加载关联
	offset := (query.Page - 1) * query.PageSize
	err = db.Preload("Item").Order("check_date DESC, checked_at DESC").Offset(offset).Limit(query.PageSize).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// GetRecordsByItemAndMonth 获取某打卡项某月的所有记录
func (r *CheckinRepository) GetRecordsByItemAndMonth(itemID, userID uint64, year, month int) ([]model.CheckinRecord, error) {
	var records []model.CheckinRecord

	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, -1)

	err := r.db.Where("item_id = ? AND user_id = ? AND check_date >= ? AND check_date <= ?",
		itemID, userID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).
		Order("check_date ASC").Find(&records).Error

	return records, err
}

// CountTodayRecords 统计今日打卡数量
func (r *CheckinRepository) CountTodayRecords(userID uint64) (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := r.db.Model(&model.CheckinRecord{}).Where("user_id = ? AND check_date = ?", userID, today).Count(&count).Error
	return count, err
}

// GetRecordsByDateRange 获取日期范围内的打卡记录
func (r *CheckinRepository) GetRecordsByDateRange(userID uint64, startDate, endDate string) ([]model.CheckinRecord, error) {
	var records []model.CheckinRecord
	err := r.db.Where("user_id = ? AND check_date >= ? AND check_date <= ?", userID, startDate, endDate).
		Preload("Item").Find(&records).Error
	return records, err
}

// GetAllRecordsByItem 获取某打卡项的所有历史记录
func (r *CheckinRepository) GetAllRecordsByItem(itemID, userID uint64) ([]model.CheckinRecord, error) {
	var records []model.CheckinRecord
	err := r.db.Where("item_id = ? AND user_id = ?", itemID, userID).
		Order("check_date ASC").Find(&records).Error
	return records, err
}

// GetRecordsByItemAndDateRange 获取某打卡项在日期范围内的记录
func (r *CheckinRepository) GetRecordsByItemAndDateRange(itemID, userID uint64, startDate, endDate string) ([]model.CheckinRecord, error) {
	var records []model.CheckinRecord
	err := r.db.Where("item_id = ? AND user_id = ? AND check_date >= ? AND check_date <= ?", itemID, userID, startDate, endDate).
		Order("check_date ASC").Find(&records).Error
	return records, err
}
