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

// ========== Plan 相关 ==========

// CreatePlan 创建规划
// POST /api/v1/plans
func (h *PlanHandler) CreatePlan(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	plan, err := h.planService.CreatePlan(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(plan))
}

// ListPlans 获取规划列表
// GET /api/v1/plans
func (h *PlanHandler) ListPlans(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.PlanListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	plans, err := h.planService.ListPlans(userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(plans))
}

// GetPlan 获取规划详情（含任务）
// GET /api/v1/plans/:id
func (h *PlanHandler) GetPlan(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	plan, err := h.planService.GetPlanWithTasks(planID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(plan))
}

// UpdatePlan 更新规划
// PUT /api/v1/plans/:id
func (h *PlanHandler) UpdatePlan(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	var req model.UpdatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	plan, err := h.planService.UpdatePlan(planID, userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(plan))
}

// DeletePlan 删除规划
// DELETE /api/v1/plans/:id
func (h *PlanHandler) DeletePlan(c *gin.Context) {
	userID := middleware.GetUserID(c)
	planID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	if err := h.planService.DeletePlan(planID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// ========== Task 相关 ==========

// CreateTask 创建任务
// POST /api/v1/tasks
func (h *PlanHandler) CreateTask(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req model.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	task, err := h.planService.CreateTask(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(task))
}

// ListTasks 获取任务列表
// GET /api/v1/tasks
func (h *PlanHandler) ListTasks(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var query model.TaskListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	tasks, err := h.planService.ListTasks(userID, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(tasks))
}

// GetTask 获取任务详情
// GET /api/v1/tasks/:id
func (h *PlanHandler) GetTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	task, err := h.planService.GetTaskByID(taskID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(task))
}

// UpdateTask 更新任务
// PUT /api/v1/tasks/:id
func (h *PlanHandler) UpdateTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	var req model.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	task, err := h.planService.UpdateTask(taskID, userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(task))
}

// UpdateTaskStatus 更新任务状态
// PATCH /api/v1/tasks/:id/status
func (h *PlanHandler) UpdateTaskStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	var req model.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	if err := h.planService.UpdateTaskStatus(taskID, userID, req.Status); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// DeleteTask 删除任务
// DELETE /api/v1/tasks/:id
func (h *PlanHandler) DeleteTask(c *gin.Context) {
	userID := middleware.GetUserID(c)
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, "无效的ID"))
		return
	}

	if err := h.planService.DeleteTask(taskID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}
