package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Phone        string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"phone"`
	Email        string    `gorm:"type:varchar(100)" json:"email"`                // 可选字段
	AvatarURL    string    `gorm:"type:varchar(500)" json:"avatar_url"`           // 头像URL
	PasswordHash string    `gorm:"type:varchar(255)" json:"-"`                    // 手机号登录不需要密码
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// UserRegisterRequest 注册请求（保留兼容性，但不再使用）
type UserRegisterRequest struct {
	Username string `json:"username" binding:"required,min=2,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=50"`
}

// UserLoginRequest 登录请求（保留旧接口兼容性）
type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// PhoneLoginRequest 手机号登录请求
type PhoneLoginRequest struct {
	Phone string `json:"phone" binding:"required,len=11"` // 手机号，11位
	Code  string `json:"code" binding:"required,len=6"`   // 验证码，6位
}

// UserResponse 用户响应
type UserResponse struct {
	ID        uint64 `json:"id"`
	Username  string `json:"username"`
	Phone     string `json:"phone"`
	AvatarURL string `json:"avatar_url"`
}

// TokenResponse Token响应
type TokenResponse struct {
	Token     string       `json:"token"`
	ExpiresAt int64        `json:"expires_at"`
	User      UserResponse `json:"user"`
}

// UpdateProfileRequest 更新用户资料请求
type UpdateProfileRequest struct {
	Username string `json:"username" binding:"required,min=2,max=50"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required,min=6,max=50"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=50"`
}

// MessageResponse 消息响应
type MessageResponse struct {
	Message string `json:"message"`
}
