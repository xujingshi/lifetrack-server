package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xujingshi/lifetrack-server/internal/middleware"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/service"
)

// QuickNoteHandler 快速笔记处理器
type QuickNoteHandler struct {
	service *service.QuickNoteService
}

// NewQuickNoteHandler 创建快速笔记处理器
func NewQuickNoteHandler(service *service.QuickNoteService) *QuickNoteHandler {
	return &QuickNoteHandler{service: service}
}

// Create 创建快速笔记
func (h *QuickNoteHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.CreateQuickNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "参数错误: "+err.Error()))
		return
	}

	note, err := h.service.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(http.StatusInternalServerError, "创建失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(note))
}

// List 获取快速笔记列表
func (h *QuickNoteHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.QuickNoteListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "参数错误: "+err.Error()))
		return
	}

	notes, total, err := h.service.List(userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(http.StatusInternalServerError, "查询失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"list":  notes,
		"total": total,
		"page":  query.Page,
	}))
}

// Delete 删除快速笔记
func (h *QuickNoteHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	if err := h.service.Delete(id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(http.StatusInternalServerError, "删除失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// Update 更新快速笔记
func (h *QuickNoteHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	var req model.UpdateQuickNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "参数错误: "+err.Error()))
		return
	}

	note, err := h.service.Update(id, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(http.StatusInternalServerError, "更新失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(note))
}
