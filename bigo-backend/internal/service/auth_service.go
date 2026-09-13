package service

import (
	"errors"
	"sort"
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

	loginUser, err := s.buildLoginUser(user)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token:     token,
		ExpiresIn: 7 * 24 * 3600,
		User:      *loginUser,
	}, nil
}

func (s *AuthService) CurrentUser(userID int64) (*dto.LoginUserVO, error) {
	var user model.UserAccount
	if err := repository.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	return s.buildLoginUser(user)
}

func (s *AuthService) buildLoginUser(user model.UserAccount) (*dto.LoginUserVO, error) {
	roles := make([]string, 0)
	err := repository.DB.Table("sys_role AS r").
		Distinct("r.role_code").
		Joins("JOIN sys_user_role AS ur ON ur.role_id = r.id AND ur.deleted_at IS NULL").
		Where("ur.user_id = ? AND r.enabled = ? AND r.deleted_at IS NULL", user.ID, true).
		Pluck("r.role_code", &roles).Error
	if err != nil {
		return nil, err
	}
	roles = effectiveRoles(user.Account, roles)

	permissions := make([]string, 0)
	err = repository.DB.Table("sys_permission AS p").
		Distinct("p.permission_code").
		Joins("JOIN sys_role_permission AS rp ON rp.permission_id = p.id AND rp.deleted_at IS NULL").
		Joins("JOIN sys_user_role AS ur ON ur.role_id = rp.role_id AND ur.deleted_at IS NULL").
		Joins("JOIN sys_role AS r ON r.id = ur.role_id AND r.deleted_at IS NULL AND r.enabled = ?", true).
		Where("ur.user_id = ? AND p.deleted_at IS NULL", user.ID).
		Pluck("p.permission_code", &permissions).Error
	if err != nil {
		return nil, err
	}
	sort.Strings(permissions)
	return &dto.LoginUserVO{
		ID:          user.ID,
		Account:     user.Account,
		Name:        user.Nickname,
		Nickname:    user.Nickname,
		Avatar:      user.AvatarURL,
		AvatarURL:   user.AvatarURL,
		Roles:       roles,
		Permissions: permissions,
	}, nil
}

func defaultRoleForAccount(account string) string {
	switch account {
	case "admin":
		return "R_ADMIN"
	case "root":
		return "R_SUPER"
	default:
		return "R_USER"
	}
}

func effectiveRoles(account string, assigned []string) []string {
	roleSet := make(map[string]struct{}, len(assigned)+1)
	for _, role := range assigned {
		if role != "" {
			roleSet[role] = struct{}{}
		}
	}
	if len(roleSet) == 0 {
		roleSet[defaultRoleForAccount(account)] = struct{}{}
	}
	if _, isAdmin := roleSet["R_ADMIN"]; isAdmin {
		roleSet["R_USER"] = struct{}{}
	}
	if _, isSuper := roleSet["R_SUPER"]; isSuper {
		roleSet["R_USER"] = struct{}{}
	}

	roles := make([]string, 0, len(roleSet))
	for role := range roleSet {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	return roles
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
	var role model.SysRole
	if err := repository.DB.Where("role_code = ? AND enabled = ?", "R_USER", true).First(&role).Error; err == nil {
		_ = repository.DB.Create(&model.SysUserRole{UserID: user.ID, RoleID: role.ID}).Error
	}

	// 自动登录
	return s.Login(dto.LoginRequest{
		Account:  req.Account,
		Password: req.Password, // 使用明文密码进行登录
	})
}
