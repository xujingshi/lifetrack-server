package handler

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xujingshi/lifetrack-server/internal/middleware"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/service"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login 手机号登录（验证码登录）
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.PhoneLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	resp, err := h.authService.PhoneLogin(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(model.CodeUnauthorized, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}

// Refresh 刷新 token
// POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(model.CodeUnauthorized, "未登录"))
		return
	}

	resp, err := h.authService.RefreshToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}

// UpdateProfile 更新用户资料
// PUT /api/v1/user/profile
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(model.CodeUnauthorized, "未登录"))
		return
	}

	var req model.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请求参数错误: "+err.Error()))
		return
	}

	resp, err := h.authService.UpdateProfile(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}

// UploadAvatar 上传头像
// POST /api/v1/user/avatar
func (h *AuthHandler) UploadAvatar(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(model.CodeUnauthorized, "未登录"))
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "请选择要上传的图片"))
		return
	}

	// 检查文件大小（最大5MB）
	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(model.CodeBadRequest, "图片大小不能超过5MB"))
		return
	}

	// 生成文件名
	filename := fmt.Sprintf("avatar_%d_%d.jpg", userID, time.Now().Unix())
	filepath := fmt.Sprintf("./uploads/avatar/%s", filename)

	// 确保目录存在
	os.MkdirAll("./uploads/avatar", 0755)

	// 保存文件
	if err := c.SaveUploadedFile(file, filepath); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, "保存图片失败"))
		return
	}

	// 更新用户头像URL
	avatarURL := fmt.Sprintf("/uploads/avatar/%s", filename)
	resp, err := h.authService.UpdateAvatar(userID, avatarURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(model.CodeInternalError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}
