package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xujingshi/lifetrack-server/internal/middleware"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/service"
)

// CheckinHandler 打卡处理器
type CheckinHandler struct {
	checkinService *service.CheckinService
}

// NewCheckinHandler 创建打卡处理器
func NewCheckinHandler(checkinService *service.CheckinService) *CheckinHandler {
	return &CheckinHandler{checkinService: checkinService}
}

// ========== 打卡项相关 ==========

// CreateItem 创建打卡项
// POST /api/v1/checkin/items
func (h *CheckinHandler) CreateItem(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.CreateCheckinItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	item, err := h.checkinService.CreateItem(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(item))
}

// ListItems 获取打卡项列表
// GET /api/v1/checkin/items
func (h *CheckinHandler) ListItems(c *gin.Context) {
	userID := middleware.GetUserID(c)
	activeOnly := c.Query("active_only") == "true"

	items, err := h.checkinService.ListItems(userID, activeOnly)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(items))
}

// UpdateItem 更新打卡项
// PUT /api/v1/checkin/items/:id
func (h *CheckinHandler) UpdateItem(c *gin.Context) {
	userID := middleware.GetUserID(c)
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	var req model.UpdateCheckinItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	item, err := h.checkinService.UpdateItem(itemID, userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(item))
}

// DeleteItem 删除打卡项
// DELETE /api/v1/checkin/items/:id
func (h *CheckinHandler) DeleteItem(c *gin.Context) {
	userID := middleware.GetUserID(c)
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	if err := h.checkinService.DeleteItem(itemID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// ========== 打卡记录相关 ==========

// CreateRecord 打卡
// POST /api/v1/checkin/records
func (h *CheckinHandler) CreateRecord(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.CreateCheckinRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	record, err := h.checkinService.CreateRecord(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(record))
}

// DeleteRecord 取消打卡
// DELETE /api/v1/checkin/records/:id
func (h *CheckinHandler) DeleteRecord(c *gin.Context) {
	userID := middleware.GetUserID(c)
	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	if err := h.checkinService.DeleteRecord(recordID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// ListRecords 获取打卡记录列表
// GET /api/v1/checkin/records
func (h *CheckinHandler) ListRecords(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.CheckinRecordQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	records, total, err := h.checkinService.ListRecords(userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.PagedDataResponse(records, total, query.Page, query.PageSize))
}

// GetCalendar 获取打卡日历
// GET /api/v1/checkin/items/:id/calendar
func (h *CheckinHandler) GetCalendar(c *gin.Context) {
	userID := middleware.GetUserID(c)
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	var query model.CalendarQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	calendar, err := h.checkinService.GetCalendar(itemID, userID, query.Year, query.Month)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(calendar))
}

// GetStatistics 获取打卡统计
// GET /api/v1/checkin/statistics
func (h *CheckinHandler) GetStatistics(c *gin.Context) {
	userID := middleware.GetUserID(c)

	stats, err := h.checkinService.GetStatistics(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// GetDetailedStatistics 获取单个打卡项的详细统计
// GET /api/v1/checkin/items/:id/statistics
func (h *CheckinHandler) GetDetailedStatistics(c *gin.Context) {
	userID := middleware.GetUserID(c)
	itemID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	var query model.DetailedStatisticsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	stats, err := h.checkinService.GetDetailedStatistics(itemID, userID, query.Period)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// GetOverallStatistics 获取综合统计
// GET /api/v1/checkin/statistics/overall
func (h *CheckinHandler) GetOverallStatistics(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.OverallStatisticsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	stats, err := h.checkinService.GetOverallStatistics(userID, query.Period)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(stats))
}

// UploadImage 上传打卡图片
// POST /api/v1/checkin/upload
func (h *CheckinHandler) UploadImage(c *gin.Context) {
	userID := middleware.GetUserID(c)

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请选择图片"))
		return
	}

	// 检查文件大小（最大 10MB）
	if file.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "图片大小不能超过10MB"))
		return
	}

	// 检查文件类型
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "不支持的图片格式"))
		return
	}

	// 创建上传目录
	uploadDir := "uploads/checkin"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, "创建目录失败"))
		return
	}

	// 生成文件名
	filename := fmt.Sprintf("checkin_%d_%d%s", userID, time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, filename)

	// 保存文件
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, "保存图片失败"))
		return
	}

	// 返回图片URL
	imageURL := "/" + filePath
	c.JSON(http.StatusOK, model.SuccessResponse(model.UploadImageResponse{
		ImageURL: imageURL,
	}))
}
