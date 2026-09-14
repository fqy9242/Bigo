package service

import (
	"errors"
	"sync/atomic"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	systemDriveSettingID int64 = 1
	megabyte             int64 = 1 << 20
)

type DriveSettingsService struct {
	maxFileBytes   atomic.Int64
	userQuotaBytes atomic.Int64
}

var DefaultDriveSettingsService = &DriveSettingsService{}

func (s *DriveSettingsService) Initialize() error {
	var setting model.SystemDriveSetting
	err := repository.DB.First(&setting, systemDriveSettingID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.Apply(DefaultMaxLearningDriveFileBytes, DefaultLearningDriveQuotaBytes)
		return nil
	}
	if err != nil {
		return err
	}
	s.Apply(setting.MaxFileBytes, setting.UserQuotaBytes)
	return nil
}

func (s *DriveSettingsService) Get(userID int64) (*dto.DriveSettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	var count int64
	if err := repository.DB.Model(&model.SystemDriveSetting{}).Where("id = ?", systemDriveSettingID).Count(&count).Error; err != nil {
		return nil, err
	}
	return driveSettingVO(s.MaxFileBytes(), s.UserQuotaBytes(), map[bool]string{true: "database", false: "default"}[count > 0]), nil
}

func (s *DriveSettingsService) Save(userID int64, req dto.SaveDriveSettingRequest) (*dto.DriveSettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	if err := validateDriveSetting(req); err != nil {
		return nil, err
	}
	maxFileBytes := req.MaxFileSizeMB * megabyte
	userQuotaBytes := req.UserQuotaMB * megabyte
	setting := model.SystemDriveSetting{
		ID:             systemDriveSettingID,
		MaxFileBytes:   maxFileBytes,
		UserQuotaBytes: userQuotaBytes,
	}
	if err := repository.DB.Save(&setting).Error; err != nil {
		return nil, err
	}
	s.Apply(maxFileBytes, userQuotaBytes)
	return driveSettingVO(maxFileBytes, userQuotaBytes, "database"), nil
}

func (s *DriveSettingsService) Apply(maxFileBytes, userQuotaBytes int64) {
	if maxFileBytes <= 0 {
		maxFileBytes = DefaultMaxLearningDriveFileBytes
	}
	if userQuotaBytes <= 0 {
		userQuotaBytes = DefaultLearningDriveQuotaBytes
	}
	s.maxFileBytes.Store(maxFileBytes)
	s.userQuotaBytes.Store(userQuotaBytes)
}

func (s *DriveSettingsService) MaxFileBytes() int64 {
	if value := s.maxFileBytes.Load(); value > 0 {
		return value
	}
	return DefaultMaxLearningDriveFileBytes
}

func (s *DriveSettingsService) UserQuotaBytes() int64 {
	if value := s.userQuotaBytes.Load(); value > 0 {
		return value
	}
	return DefaultLearningDriveQuotaBytes
}

func validateDriveSetting(req dto.SaveDriveSettingRequest) error {
	if req.MaxFileSizeMB < 1 || req.MaxFileSizeMB > 2048 {
		return errors.New("单文件上传上限必须在 1MB 到 2048MB 之间")
	}
	if req.UserQuotaMB < 1 || req.UserQuotaMB > 1048576 {
		return errors.New("普通用户容量必须在 1MB 到 1TB 之间")
	}
	return nil
}

func driveSettingVO(maxFileBytes, userQuotaBytes int64, source string) *dto.DriveSettingVO {
	return &dto.DriveSettingVO{
		MaxFileSizeMB: maxFileBytes / megabyte,
		UserQuotaMB:   userQuotaBytes / megabyte,
		Source:        source,
	}
}
