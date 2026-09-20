package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"gorm.io/gorm"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const systemEmailSettingID int64 = 1

type EmailSettingsService struct {
	mu         sync.RWMutex
	baseConfig config.EmailConfig
}

var DefaultEmailSettingsService = &EmailSettingsService{}

func (s *EmailSettingsService) Initialize(base config.EmailConfig) (config.EmailConfig, error) {
	s.mu.Lock()
	s.baseConfig = base
	s.mu.Unlock()
	return s.EffectiveConfig()
}

func (s *EmailSettingsService) Get(userID int64) (*dto.EmailSettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	setting, source, err := s.currentSetting()
	if err != nil {
		return nil, err
	}
	effective, err := s.configFromSetting(setting)
	if err != nil {
		return nil, err
	}
	return emailSettingVO(effective, source), nil
}

func (s *EmailSettingsService) Save(userID int64, req dto.SaveEmailSettingRequest) (*dto.EmailSettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	if err := validateEmailSetting(req); err != nil {
		return nil, err
	}
	var setting model.SystemEmailSetting
	err := repository.DB.First(&setting, systemEmailSettingID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	setting.ID = systemEmailSettingID
	setting.Enabled = req.Enabled
	setting.SMTPHost = strings.TrimSpace(req.SMTPHost)
	setting.SMTPPort = req.SMTPPort
	setting.Username = strings.TrimSpace(req.Username)
	setting.FromName = strings.TrimSpace(req.FromName)
	setting.FromAddress = strings.TrimSpace(req.FromAddress)
	setting.UseTLS = req.UseTLS
	setting.BackupEnabled = req.BackupEnabled
	setting.BackupRecipient = strings.TrimSpace(req.BackupRecipient)

	if req.ClearPassword {
		encrypted, err := s.encryptPassword("")
		if err != nil {
			return nil, err
		}
		setting.PasswordEncrypted = encrypted
	} else if req.Password != "" {
		encrypted, err := s.encryptPassword(req.Password)
		if err != nil {
			return nil, err
		}
		setting.PasswordEncrypted = encrypted
	}
	if err := repository.DB.Save(&setting).Error; err != nil {
		return nil, err
	}
	effective, err := s.configFromSetting(&setting)
	if err != nil {
		return nil, err
	}
	DefaultReminderService.ApplyConfig(effective)
	return emailSettingVO(effective, "database"), nil
}

func (s *EmailSettingsService) Test(userID int64, recipient string) error {
	if err := ensureSystemAdmin(userID); err != nil {
		return err
	}
	if !isValidEmail(strings.TrimSpace(recipient)) {
		return errors.New("请输入有效的测试收件邮箱")
	}
	return DefaultReminderService.SendTestAddress(strings.TrimSpace(recipient))
}

func (s *EmailSettingsService) EffectiveConfig() (config.EmailConfig, error) {
	setting, _, err := s.currentSetting()
	if err != nil {
		return config.EmailConfig{}, err
	}
	return s.configFromSetting(setting)
}

func (s *EmailSettingsService) currentSetting() (*model.SystemEmailSetting, string, error) {
	var setting model.SystemEmailSetting
	err := repository.DB.First(&setting, systemEmailSettingID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "environment", nil
	}
	if err != nil {
		return nil, "", err
	}
	return &setting, "database", nil
}

func (s *EmailSettingsService) configFromSetting(setting *model.SystemEmailSetting) (config.EmailConfig, error) {
	s.mu.RLock()
	base := s.baseConfig
	s.mu.RUnlock()
	if setting == nil {
		return base, nil
	}
	password := base.Password
	if setting.PasswordEncrypted != "" {
		decrypted, err := s.decryptPassword(setting.PasswordEncrypted)
		if err != nil {
			return config.EmailConfig{}, fmt.Errorf("邮件密码解密失败: %w", err)
		}
		password = decrypted
	}
	return config.EmailConfig{
		SMTPHost:        setting.SMTPHost,
		SMTPPort:        setting.SMTPPort,
		Username:        setting.Username,
		Password:        password,
		FromName:        setting.FromName,
		FromAddress:     setting.FromAddress,
		UseTLS:          setting.UseTLS,
		EncryptionKey:   base.EncryptionKey,
		BackupEnabled:   setting.BackupEnabled,
		BackupRecipient: setting.BackupRecipient,
		Disabled:        !setting.Enabled,
	}, nil
}

func (s *EmailSettingsService) encryptPassword(password string) (string, error) {
	s.mu.RLock()
	keyText := strings.TrimSpace(s.baseConfig.EncryptionKey)
	s.mu.RUnlock()
	if keyText == "" {
		return "", errors.New("服务器缺少 BIGO_SETTINGS_ENCRYPTION_KEY，无法安全保存邮件密码")
	}
	block, err := aes.NewCipher(deriveEmailSettingsKey(keyText))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(password), nil)
	return base64.RawStdEncoding.EncodeToString(ciphertext), nil
}

func (s *EmailSettingsService) decryptPassword(value string) (string, error) {
	s.mu.RLock()
	keyText := strings.TrimSpace(s.baseConfig.EncryptionKey)
	s.mu.RUnlock()
	if keyText == "" {
		return "", errors.New("服务器缺少邮件配置加密密钥")
	}
	data, err := base64.RawStdEncoding.DecodeString(value)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(deriveEmailSettingsKey(keyText))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("密文格式错误")
	}
	plain, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func deriveEmailSettingsKey(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

func validateEmailSetting(req dto.SaveEmailSettingRequest) error {
	if req.SMTPPort <= 0 || req.SMTPPort > 65535 {
		return errors.New("SMTP 端口必须在 1 到 65535 之间")
	}
	if len(req.SMTPHost) > 255 || len(req.Username) > 255 || len(req.FromAddress) > 255 || len(req.FromName) > 128 {
		return errors.New("邮件配置内容过长")
	}
	if req.Enabled {
		if strings.TrimSpace(req.SMTPHost) == "" {
			return errors.New("启用邮件服务前请填写 SMTP 服务器")
		}
		if !isValidEmail(strings.TrimSpace(req.FromAddress)) {
			return errors.New("启用邮件服务前请填写有效的发件邮箱")
		}
	}
	if req.BackupEnabled {
		if !req.Enabled {
			return errors.New("启用自动备份前请先启用邮件服务")
		}
		if !isValidEmail(strings.TrimSpace(req.BackupRecipient)) {
			return errors.New("请输入有效的备份收件邮箱")
		}
	}
	return nil
}

func ensureSystemAdmin(userID int64) error {
	var user model.UserAccount
	if err := repository.DB.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}
	if user.Account == "admin" || user.Account == "root" {
		return nil
	}
	var count int64
	err := repository.DB.Table("sys_user_role AS ur").
		Joins("JOIN sys_role AS r ON r.id = ur.role_id AND r.deleted_at IS NULL").
		Where("ur.user_id = ? AND ur.deleted_at IS NULL AND r.enabled = ? AND r.role_code IN ?", userID, true, []string{"R_ADMIN", "R_SUPER"}).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("仅管理员可以修改系统配置")
	}
	return nil
}

func emailSettingVO(current config.EmailConfig, source string) *dto.EmailSettingVO {
	return &dto.EmailSettingVO{
		Enabled:            current.Enabled(),
		SMTPHost:           current.SMTPHost,
		SMTPPort:           current.SMTPPort,
		Username:           current.Username,
		FromName:           current.FromName,
		FromAddress:        current.FromAddress,
		UseTLS:             current.UseTLS,
		PasswordConfigured: current.Password != "",
		Source:             source,
		BackupEnabled:      current.BackupEnabled,
		BackupRecipient:    current.BackupRecipient,
	}
}
