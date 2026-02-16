package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xujingshi/lifetrack-server/internal/middleware"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/service"
)

// DiaryHandler 日记处理器
type DiaryHandler struct {
	diaryService *service.DiaryService
}

// NewDiaryHandler 创建日记处理器
func NewDiaryHandler(diaryService *service.DiaryService) *DiaryHandler {
	return &DiaryHandler{diaryService: diaryService}
}

// Create 创建日记
// POST /api/v1/diaries
func (h *DiaryHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.CreateDiaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	diary, err := h.diaryService.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(diary))
}

// List 获取日记列表
// GET /api/v1/diaries
func (h *DiaryHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.DiaryListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	diaries, total, err := h.diaryService.List(userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.PagedDataResponse(diaries, total, query.Page, query.PageSize))
}

// GetByID 获取日记详情
// GET /api/v1/diaries/:id
func (h *DiaryHandler) GetByID(c *gin.Context) {
	userID := middleware.GetUserID(c)
	diaryID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	diary, err := h.diaryService.GetByID(diaryID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(diary))
}

// Update 更新日记
// PUT /api/v1/diaries/:id
func (h *DiaryHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	diaryID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	var req model.UpdateDiaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	diary, err := h.diaryService.Update(diaryID, userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(diary))
}

// Delete 删除日记
// DELETE /api/v1/diaries/:id
func (h *DiaryHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	diaryID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	if err := h.diaryService.Delete(diaryID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// Search 搜索日记
// GET /api/v1/diaries/search
func (h *DiaryHandler) Search(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.DiarySearchQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	diaries, total, err := h.diaryService.Search(userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.PagedDataResponse(diaries, total, query.Page, query.PageSize))
}

// UploadImage 上传日记图片
// POST /api/v1/diaries/:id/images
func (h *DiaryHandler) UploadImage(c *gin.Context) {
	userID := middleware.GetUserID(c)
	diaryID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请选择要上传的图片"))
		return
	}

	image, err := h.diaryService.UploadImage(diaryID, userID, file)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(image))
}

// DeleteImage 删除日记图片
// DELETE /api/v1/diaries/:id/images/:imageId
func (h *DiaryHandler) DeleteImage(c *gin.Context) {
	userID := middleware.GetUserID(c)
	diaryID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的日记ID"))
		return
	}

	imageID, err := strconv.ParseUint(c.Param("imageId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的图片ID"))
		return
	}

	if err := h.diaryService.DeleteImage(diaryID, imageID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}
