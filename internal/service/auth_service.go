package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/xujingshi/lifetrack-server/internal/config"
	"github.com/xujingshi/lifetrack-server/internal/middleware"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/repository"
	"gorm.io/gorm"
)

// 临时验证码（正式环境应接入真实短信服务）
const tempVerificationCode = "000000"

// AuthService 认证服务
type AuthService struct {
	userRepo *repository.UserRepository
	config   *config.Config
}

// NewAuthService 创建认证服务
func NewAuthService(userRepo *repository.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		config:   cfg,
	}
}

// PhoneLogin 手机号登录（无账号则自动创建）
func (s *AuthService) PhoneLogin(req *model.PhoneLoginRequest) (*model.TokenResponse, error) {
	// 验证验证码（临时使用固定验证码）
	if req.Code != tempVerificationCode {
		return nil, errors.New("验证码错误")
	}

	// 尝试查找用户
	user, err := s.userRepo.GetByPhone(req.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 用户不存在，自动创建账号
			user, err = s.createUserByPhone(req.Phone)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	// 生成 token
	return s.generateTokenResponse(user)
}

// createUserByPhone 根据手机号创建用户
func (s *AuthService) createUserByPhone(phone string) (*model.User, error) {
	// 使用手机号后4位 + 随机数作为用户名
	username := fmt.Sprintf("用户%s", phone[len(phone)-4:])

	// 检查用户名是否已存在，如果存在则添加随机后缀
	exists, _ := s.userRepo.ExistsByUsername(username)
	if exists {
		username = fmt.Sprintf("用户%s%d", phone[len(phone)-4:], time.Now().UnixNano()%10000)
	}

	user := &model.User{
		Username: username,
		Phone:    phone,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// RefreshToken 刷新 token
func (s *AuthService) RefreshToken(userID uint64) (*model.TokenResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	return s.generateTokenResponse(user)
}

// generateTokenResponse 生成 token 响应
func (s *AuthService) generateTokenResponse(user *model.User) (*model.TokenResponse, error) {
	expireTime := time.Now().Add(time.Duration(s.config.JWT.ExpireHour) * time.Hour)

	claims := &middleware.JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "lifetrack",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.JWT.Secret))
	if err != nil {
		return nil, err
	}

	return &model.TokenResponse{
		Token:     tokenString,
		ExpiresAt: expireTime.Unix(),
		User: model.UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Phone:     user.Phone,
			AvatarURL: user.AvatarURL,
		},
	}, nil
}

// UpdateProfile 更新用户资料
func (s *AuthService) UpdateProfile(userID uint64, req *model.UpdateProfileRequest) (*model.UserResponse, error) {
	// 获取用户
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 检查用户名是否已被使用
	exists, err := s.userRepo.ExistsByUsernameExcept(req.Username, userID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("用户名已被使用")
	}

	// 更新用户名
	user.Username = req.Username
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Phone:     user.Phone,
		AvatarURL: user.AvatarURL,
	}, nil
}

// UpdateAvatar 更新头像
func (s *AuthService) UpdateAvatar(userID uint64, avatarURL string) (*model.UserResponse, error) {
	// 获取用户
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 更新头像URL
	user.AvatarURL = avatarURL
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Phone:     user.Phone,
		AvatarURL: user.AvatarURL,
	}, nil
}
