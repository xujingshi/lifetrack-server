package repository

import (
	"github.com/xujingshi/lifetrack-server/internal/model"
	"gorm.io/gorm"
)

// QuickNoteRepository 快速笔记仓库
type QuickNoteRepository struct {
	db *gorm.DB
}

// NewQuickNoteRepository 创建快速笔记仓库
func NewQuickNoteRepository(db *gorm.DB) *QuickNoteRepository {
	return &QuickNoteRepository{db: db}
}

// Create 创建快速笔记
func (r *QuickNoteRepository) Create(note *model.QuickNote) error {
	return r.db.Create(note).Error
}

// List 获取用户的快速笔记列表
func (r *QuickNoteRepository) List(userID uint64, page, pageSize int, keyword string) ([]model.QuickNote, int64, error) {
	var notes []model.QuickNote
	var total int64

	query := r.db.Model(&model.QuickNote{}).Where("user_id = ?", userID)

	// 添加搜索条件
	if keyword != "" {
		query = query.Where("content LIKE ?", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询，按创建时间倒序
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&notes).Error; err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

// Delete 删除快速笔记
func (r *QuickNoteRepository) Delete(id, userID uint64) error {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.QuickNote{})
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

// GetByID 根据 ID 获取快速笔记
func (r *QuickNoteRepository) GetByID(id, userID uint64) (*model.QuickNote, error) {
	var note model.QuickNote
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&note).Error; err != nil {
		return nil, err
	}
	return &note, nil
}

// Update 更新快速笔记
func (r *QuickNoteRepository) Update(id, userID uint64, content string) (*model.QuickNote, error) {
	var note model.QuickNote
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&note).Error; err != nil {
		return nil, err
	}
	note.Content = content
	if err := r.db.Save(&note).Error; err != nil {
		return nil, err
	}
	return &note, nil
}
