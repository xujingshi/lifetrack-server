package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xujingshi/lifetrack-server/internal/middleware"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/service"
)

// PlanHandler 规划处理器
type PlanHandler struct {
	planService *service.PlanService
}

// NewPlanHandler 创建规划处理器
func NewPlanHandler(planService *service.PlanService) *PlanHandler {
	return &PlanHandler{planService: planService}
}

// Create 创建规划
// POST /api/v1/plans
func (h *PlanHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	plan, err := h.planService.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(plan))
}

// List 获取规划列表
// GET /api/v1/plans
func (h *PlanHandler) List(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.PlanListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	plans, total, err := h.planService.List(userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.PagedDataResponse(plans, total, query.Page, query.PageSize))
}

// Update 更新规划
// PUT /api/v1/plans/:id
func (h *PlanHandler) Update(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	var req model.UpdatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	plan, err := h.planService.Update(planID, userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(plan))
}

// Delete 删除规划
// DELETE /api/v1/plans/:id
func (h *PlanHandler) Delete(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	if err := h.planService.Delete(planID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// UpdateStatus 更新规划状态
// PATCH /api/v1/plans/:id/status
func (h *PlanHandler) UpdateStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "无效的ID"))
		return
	}

	var req model.UpdatePlanStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	if err := h.planService.UpdateStatus(planID, userID, req.Status); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}
