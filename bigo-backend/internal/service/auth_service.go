package service

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
	"bigo-backend-go/pkg/utils"
)

type AuthService struct{}

var DefaultAuthService = &AuthService{}

func (s *AuthService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	var user model.UserAccount
	err := repository.DB.Where("account = ?", req.Account).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	if !utils.PasswordVerify(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成 Token (例如 7 天有效)
	token, err := utils.GenerateToken(user.ID, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}

	// 记录 Token 到 auth_token_session
	session := model.AuthTokenSession{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
	}
	repository.DB.Create(&session)

	return &dto.LoginResponse{
		Token:     token,
		ExpiresIn: 7 * 24 * 3600,
		User: dto.LoginUserVO{
			ID:        user.ID,
			Account:   user.Account,
			Nickname:  user.Nickname,
			AvatarUrl: user.AvatarURL,
			Roles:     []string{"ROLE_USER"}, // TODO: 查询真实角色
		},
	}, nil
}

func (s *AuthService) Register(req dto.RegisterRequest) (*dto.LoginResponse, error) {
	var count int64
	repository.DB.Model(&model.UserAccount{}).Where("account = ?", req.Account).Count(&count)
	if count > 0 {
		return nil, errors.New("账号已存在")
	}

	hashPwd, err := utils.PasswordHash(req.Password)
	if err != nil {
		return nil, err
	}

	user := model.UserAccount{
		Account:  req.Account,
		Password: hashPwd,
		Nickname: req.Nickname,
		LevelNum: 1,
	}

	if err := repository.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	// 自动登录
	return s.Login(dto.LoginRequest{
		Account:  req.Account,
		Password: req.Password, // 使用明文密码进行登录
	})
}
