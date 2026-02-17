package repository

import (
	"github.com/xujingshi/lifetrack-server/internal/model"
	"gorm.io/gorm"
)

// DiaryRepository 日记数据访问
type DiaryRepository struct {
	db *gorm.DB
}

// NewDiaryRepository 创建日记仓库
func NewDiaryRepository(db *gorm.DB) *DiaryRepository {
	return &DiaryRepository{db: db}
}

// ========== 日记相关 ==========

// Create 创建日记
func (r *DiaryRepository) Create(diary *model.Diary) error {
	return r.db.Create(diary).Error
}

// GetByID 根据ID获取日记
func (r *DiaryRepository) GetByID(id, userID uint64) (*model.Diary, error) {
	var diary model.Diary
	err := r.db.Preload("Images").Where("id = ? AND user_id = ?", id, userID).First(&diary).Error
	if err != nil {
		return nil, err
	}
	return &diary, nil
}

// Update 更新日记
func (r *DiaryRepository) Update(diary *model.Diary) error {
	// 使用 Select 确保 mood 和 weather 即使为 nil 也能被更新
	return r.db.Model(diary).Select("title", "content", "content_tokens", "mood", "weather", "diary_date", "updated_at").Updates(diary).Error
}

// Delete 删除日记
func (r *DiaryRepository) Delete(id, userID uint64) error {
	// 由于设置了 ON DELETE CASCADE，删除日记会自动删除关联图片
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Diary{}).Error
}

// List 获取日记列表
func (r *DiaryRepository) List(userID uint64, query *model.DiaryListQuery) ([]model.Diary, int64, error) {
	var diaries []model.Diary
	var total int64

	db := r.db.Model(&model.Diary{}).Where("user_id = ?", userID)

	// 过滤条件
	if query.StartDate != "" {
		db = db.Where("diary_date >= ?", query.StartDate)
	}
	if query.EndDate != "" {
		db = db.Where("diary_date <= ?", query.EndDate)
	}
	if query.Mood != nil {
		db = db.Where("mood = ?", *query.Mood)
	}

	// 获取总数
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询，预加载图片
	offset := (query.Page - 1) * query.PageSize
	err = db.Preload("Images").Order("diary_date DESC, created_at DESC").Offset(offset).Limit(query.PageSize).Find(&diaries).Error
	if err != nil {
		return nil, 0, err
	}

	return diaries, total, nil
}

// Search 搜索日记（使用分词后的内容）
func (r *DiaryRepository) Search(userID uint64, tokens string, page, pageSize int) ([]model.Diary, int64, error) {
	var diaries []model.Diary
	var total int64

	// 使用 LIKE 搜索（兼容 SQLite）
	// 对分词结果中的每个词进行模糊匹配
	db := r.db.Model(&model.Diary{}).Where("user_id = ?", userID)

	// 搜索标题、内容和分词结果
	db = db.Where("title LIKE ? OR content LIKE ? OR content_tokens LIKE ?",
		"%"+tokens+"%", "%"+tokens+"%", "%"+tokens+"%")

	// 获取总数
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = db.Preload("Images").Order("diary_date DESC").Offset(offset).Limit(pageSize).Find(&diaries).Error
	if err != nil {
		return nil, 0, err
	}

	return diaries, total, nil
}

// SearchByKeyword 使用 LIKE 搜索（备选方案）
func (r *DiaryRepository) SearchByKeyword(userID uint64, keyword string, page, pageSize int) ([]model.Diary, int64, error) {
	var diaries []model.Diary
	var total int64

	db := r.db.Model(&model.Diary{}).
		Where("user_id = ?", userID).
		Where("title LIKE ? OR content LIKE ?", "%"+keyword+"%", "%"+keyword+"%")

	// 获取总数
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = db.Preload("Images").Order("diary_date DESC").Offset(offset).Limit(pageSize).Find(&diaries).Error
	if err != nil {
		return nil, 0, err
	}

	return diaries, total, nil
}

// ========== 图片相关 ==========

// CreateImage 创建日记图片
func (r *DiaryRepository) CreateImage(image *model.DiaryImage) error {
	return r.db.Create(image).Error
}

// GetImageByID 根据ID获取图片（通过关联日记验证用户权限）
func (r *DiaryRepository) GetImageByID(id, userID uint64) (*model.DiaryImage, error) {
	var image model.DiaryImage
	// 通过 JOIN diary 表验证 user_id
	err := r.db.Joins("JOIN diaries ON diaries.id = diary_images.diary_id").
		Where("diary_images.id = ? AND diaries.user_id = ?", id, userID).
		First(&image).Error
	if err != nil {
		return nil, err
	}
	return &image, nil
}

// DeleteImage 删除图片（通过关联日记验证用户权限）
func (r *DiaryRepository) DeleteImage(id, userID uint64) error {
	// 先验证图片属于该用户
	var count int64
	err := r.db.Model(&model.DiaryImage{}).
		Joins("JOIN diaries ON diaries.id = diary_images.diary_id").
		Where("diary_images.id = ? AND diaries.user_id = ?", id, userID).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	return r.db.Delete(&model.DiaryImage{}, id).Error
}

// GetImagesByDiaryID 获取日记的所有图片
func (r *DiaryRepository) GetImagesByDiaryID(diaryID uint64) ([]model.DiaryImage, error) {
	var images []model.DiaryImage
	err := r.db.Where("diary_id = ?", diaryID).Order("sort_order ASC").Find(&images).Error
	return images, err
}

// CountImagesByDiaryID 统计日记图片数量
func (r *DiaryRepository) CountImagesByDiaryID(diaryID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&model.DiaryImage{}).Where("diary_id = ?", diaryID).Count(&count).Error
	return count, err
}
