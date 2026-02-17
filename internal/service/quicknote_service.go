package service

import (
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/repository"
)

// QuickNoteService 快速笔记服务
type QuickNoteService struct {
	repo *repository.QuickNoteRepository
}

// NewQuickNoteService 创建快速笔记服务
func NewQuickNoteService(repo *repository.QuickNoteRepository) *QuickNoteService {
	return &QuickNoteService{repo: repo}
}

// Create 创建快速笔记
func (s *QuickNoteService) Create(userID uint64, req *model.CreateQuickNoteRequest) (*model.QuickNote, error) {
	note := &model.QuickNote{
		UserID:  userID,
		Content: req.Content,
		IsVoice: req.IsVoice,
	}

	if err := s.repo.Create(note); err != nil {
		return nil, err
	}

	return note, nil
}

// List 获取快速笔记列表
func (s *QuickNoteService) List(userID uint64, query *model.QuickNoteListQuery) ([]model.QuickNote, int64, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 50
	}

	return s.repo.List(userID, query.Page, query.PageSize, query.Keyword)
}

// Delete 删除快速笔记
func (s *QuickNoteService) Delete(id, userID uint64) error {
	return s.repo.Delete(id, userID)
}

// Update 更新快速笔记
func (s *QuickNoteService) Update(id, userID uint64, req *model.UpdateQuickNoteRequest) (*model.QuickNote, error) {
	return s.repo.Update(id, userID, req.Content)
}
