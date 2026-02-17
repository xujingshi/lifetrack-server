package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xujingshi/lifetrack-server/internal/config"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/repository"
	"github.com/yanyiwu/gojieba"
	"gorm.io/gorm"
)

// DiaryService 日记服务
type DiaryService struct {
	diaryRepo *repository.DiaryRepository
	config    *config.Config
	jieba     *gojieba.Jieba
}

// NewDiaryService 创建日记服务
func NewDiaryService(diaryRepo *repository.DiaryRepository, cfg *config.Config) *DiaryService {
	return &DiaryService{
		diaryRepo: diaryRepo,
		config:    cfg,
		jieba:     gojieba.NewJieba(),
	}
}

// Close 关闭资源
func (s *DiaryService) Close() {
	if s.jieba != nil {
		s.jieba.Free()
	}
}

// ========== 日记相关 ==========

// Create 创建日记
func (s *DiaryService) Create(userID uint64, req *model.CreateDiaryRequest) (*model.Diary, error) {
	// 中文分词
	tokens := s.tokenize(req.Content)

	diary := &model.Diary{
		UserID:        userID,
		Title:         req.Title,
		Content:       req.Content,
		ContentTokens: tokens,
		Mood:          req.Mood,
		Weather:       req.Weather,
		DiaryDate:     req.DiaryDate,
	}

	if err := s.diaryRepo.Create(diary); err != nil {
		return nil, err
	}

	return diary, nil
}

// GetByID 获取日记详情
func (s *DiaryService) GetByID(id, userID uint64) (*model.Diary, error) {
	diary, err := s.diaryRepo.GetByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("日记不存在")
		}
		return nil, err
	}
	return diary, nil
}

// Update 更新日记
func (s *DiaryService) Update(id, userID uint64, req *model.UpdateDiaryRequest) (*model.Diary, error) {
	diary, err := s.diaryRepo.GetByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("日记不存在")
		}
		return nil, err
	}

	// 更新字段
	if req.Title != nil {
		diary.Title = *req.Title
	}
	if req.Content != nil && *req.Content != "" {
		diary.Content = *req.Content
		diary.ContentTokens = s.tokenize(*req.Content)
	}
	// mood 和 weather 直接赋值，允许设置为 nil
	diary.Mood = req.Mood
	diary.Weather = req.Weather

	if req.DiaryDate != nil && *req.DiaryDate != "" {
		diary.DiaryDate = *req.DiaryDate
	}

	if err := s.diaryRepo.Update(diary); err != nil {
		return nil, err
	}

	return diary, nil
}

// Delete 删除日记
func (s *DiaryService) Delete(id, userID uint64) error {
	diary, err := s.diaryRepo.GetByID(id, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("日记不存在")
		}
		return err
	}

	// 删除关联的图片文件
	for _, img := range diary.Images {
		_ = os.Remove(img.ImagePath)
	}

	return s.diaryRepo.Delete(id, userID)
}

// List 获取日记列表
func (s *DiaryService) List(userID uint64, query *model.DiaryListQuery) ([]model.Diary, int64, error) {
	// 参数校验
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 20
	}

	return s.diaryRepo.List(userID, query)
}

// Search 搜索日记
func (s *DiaryService) Search(userID uint64, query *model.DiarySearchQuery) ([]model.Diary, int64, error) {
	// 参数校验
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 20
	}

	// 对搜索关键词进行分词
	tokens := s.tokenize(query.Keyword)
	if tokens == "" {
		// 如果分词结果为空，使用 LIKE 搜索
		return s.diaryRepo.SearchByKeyword(userID, query.Keyword, query.Page, query.PageSize)
	}

	return s.diaryRepo.Search(userID, tokens, query.Page, query.PageSize)
}

// ========== 图片相关 ==========

// UploadImage 上传图片
func (s *DiaryService) UploadImage(diaryID, userID uint64, file *multipart.FileHeader) (*model.DiaryImage, error) {
	// 检查日记是否存在
	diary, err := s.diaryRepo.GetByID(diaryID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("日记不存在")
		}
		return nil, err
	}

	// 检查文件大小
	if file.Size > s.config.Upload.MaxSize*1024*1024 {
		return nil, fmt.Errorf("文件大小超过限制(%dMB)", s.config.Upload.MaxSize)
	}

	// 检查文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	if !allowedExts[ext] {
		return nil, errors.New("不支持的图片格式")
	}

	// 生成文件名
	filename := fmt.Sprintf("%d_%d_%d%s", userID, diaryID, time.Now().UnixNano(), ext)
	filePath := filepath.Join(s.config.Upload.Path, filename)

	// 确保上传目录存在
	if err := os.MkdirAll(s.config.Upload.Path, 0755); err != nil {
		return nil, err
	}

	// 打开上传的文件
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// 创建目标文件
	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	// 复制文件内容
	if _, err := io.Copy(dst, src); err != nil {
		return nil, err
	}

	// 获取当前图片数量作为排序序号
	count, _ := s.diaryRepo.CountImagesByDiaryID(diary.ID)

	// 保存图片记录
	image := &model.DiaryImage{
		DiaryID:   diaryID,
		ImagePath: filePath,
		SortOrder: int(count),
	}

	if err := s.diaryRepo.CreateImage(image); err != nil {
		// 删除已上传的文件
		_ = os.Remove(filePath)
		return nil, err
	}

	return image, nil
}

// DeleteImage 删除图片
func (s *DiaryService) DeleteImage(diaryID, imageID, userID uint64) error {
	// 检查日记是否存在且属于该用户
	_, err := s.diaryRepo.GetByID(diaryID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("日记不存在")
		}
		return err
	}

	// 获取图片信息（已通过 userID 验证）
	image, err := s.diaryRepo.GetImageByID(imageID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("图片不存在")
		}
		return err
	}

	// 检查图片是否属于该日记
	if image.DiaryID != diaryID {
		return errors.New("图片不属于该日记")
	}

	// 删除文件
	_ = os.Remove(image.ImagePath)

	// 删除记录
	return s.diaryRepo.DeleteImage(imageID, userID)
}

// tokenize 中文分词
func (s *DiaryService) tokenize(text string) string {
	if s.jieba == nil {
		return ""
	}

	// 使用搜索引擎模式分词
	words := s.jieba.CutForSearch(text, true)

	// 过滤停用词和单字符
	var filtered []string
	for _, word := range words {
		word = strings.TrimSpace(word)
		if len(word) > 3 { // UTF-8 中文字符至少3字节
			filtered = append(filtered, word)
		}
	}

	return strings.Join(filtered, " ")
}
