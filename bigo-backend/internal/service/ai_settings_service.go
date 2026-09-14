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
	"net/url"
	"strings"
	"sync"

	"gorm.io/gorm"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const systemAISettingID int64 = 1

type AISettingsService struct {
	mu            sync.RWMutex
	baseConfig    config.AIConfig
	encryptionKey string
}

var DefaultAISettingsService = &AISettingsService{}

func (s *AISettingsService) Initialize(base config.AIConfig, encryptionKey string) (config.AIConfig, error) {
	s.mu.Lock()
	s.baseConfig = base
	s.encryptionKey = strings.TrimSpace(encryptionKey)
	s.mu.Unlock()
	return s.EffectiveConfig()
}

func (s *AISettingsService) Get(userID int64) (*dto.AISettingVO, error) {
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
	return aiSettingVO(effective, source), nil
}

func (s *AISettingsService) Save(userID int64, req dto.SaveAISettingRequest) (*dto.AISettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	if err := validateAIProviderSetting("文本模型", req.Chat); err != nil {
		return nil, err
	}
	if err := validateAIProviderSetting("视觉模型", req.Multimodal); err != nil {
		return nil, err
	}

	var setting model.SystemAISetting
	err := repository.DB.First(&setting, systemAISettingID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	setting.ID = systemAISettingID
	setting.ChatModel = strings.TrimSpace(req.Chat.Model)
	setting.ChatBaseURL = strings.TrimRight(strings.TrimSpace(req.Chat.BaseURL), "/")
	setting.MultimodalModel = strings.TrimSpace(req.Multimodal.Model)
	setting.MultimodalBaseURL = strings.TrimRight(strings.TrimSpace(req.Multimodal.BaseURL), "/")

	if err := s.applyAPIKey(&setting.ChatAPIKeyEncrypted, req.Chat); err != nil {
		return nil, fmt.Errorf("文本模型 API Key 保存失败: %w", err)
	}
	if err := s.applyAPIKey(&setting.MultimodalAPIKeyEncrypted, req.Multimodal); err != nil {
		return nil, fmt.Errorf("视觉模型 API Key 保存失败: %w", err)
	}

	effective, err := s.configFromSetting(&setting)
	if err != nil {
		return nil, err
	}
	runtime, err := buildAiServiceRuntime(effective)
	if err != nil {
		return nil, err
	}
	if err := repository.DB.Save(&setting).Error; err != nil {
		return nil, err
	}
	DefaultAiService.applyRuntime(runtime)
	return aiSettingVO(effective, "database"), nil
}

func (s *AISettingsService) EffectiveConfig() (config.AIConfig, error) {
	setting, _, err := s.currentSetting()
	if err != nil {
		return config.AIConfig{}, err
	}
	return s.configFromSetting(setting)
}

func (s *AISettingsService) currentSetting() (*model.SystemAISetting, string, error) {
	var setting model.SystemAISetting
	err := repository.DB.First(&setting, systemAISettingID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "environment", nil
	}
	if err != nil {
		return nil, "", err
	}
	return &setting, "database", nil
}

func (s *AISettingsService) configFromSetting(setting *model.SystemAISetting) (config.AIConfig, error) {
	s.mu.RLock()
	base := s.baseConfig
	s.mu.RUnlock()
	if setting == nil {
		return base, nil
	}
	chatKey, err := s.effectiveAPIKey(setting.ChatAPIKeyEncrypted, base.Chat.APIKey)
	if err != nil {
		return config.AIConfig{}, fmt.Errorf("文本模型 API Key 解密失败: %w", err)
	}
	multimodalKey, err := s.effectiveAPIKey(setting.MultimodalAPIKeyEncrypted, base.Multimodal.APIKey)
	if err != nil {
		return config.AIConfig{}, fmt.Errorf("视觉模型 API Key 解密失败: %w", err)
	}
	return config.AIConfig{
		Chat: config.AIProviderConfig{
			Model:   setting.ChatModel,
			BaseURL: setting.ChatBaseURL,
			APIKey:  chatKey,
		},
		Multimodal: config.AIProviderConfig{
			Model:   setting.MultimodalModel,
			BaseURL: setting.MultimodalBaseURL,
			APIKey:  multimodalKey,
		},
	}, nil
}

func (s *AISettingsService) applyAPIKey(target *string, req dto.SaveAIProviderSettingRequest) error {
	if req.ClearAPIKey {
		*target = ""
		return nil
	}
	if strings.TrimSpace(req.APIKey) == "" {
		return nil
	}
	encrypted, err := s.encryptAPIKey(strings.TrimSpace(req.APIKey))
	if err != nil {
		return err
	}
	*target = encrypted
	return nil
}

func (s *AISettingsService) effectiveAPIKey(encrypted, fallback string) (string, error) {
	if encrypted == "" {
		return fallback, nil
	}
	return s.decryptAPIKey(encrypted)
}

func (s *AISettingsService) encryptAPIKey(value string) (string, error) {
	key, err := s.settingsKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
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
	return base64.RawStdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(value), nil)), nil
}

func (s *AISettingsService) decryptAPIKey(value string) (string, error) {
	key, err := s.settingsKey()
	if err != nil {
		return "", err
	}
	data, err := base64.RawStdEncoding.DecodeString(value)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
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

func (s *AISettingsService) settingsKey() ([]byte, error) {
	s.mu.RLock()
	value := s.encryptionKey
	s.mu.RUnlock()
	if value == "" {
		return nil, errors.New("服务器缺少 BIGO_SETTINGS_ENCRYPTION_KEY，无法安全保存 API Key")
	}
	sum := sha256.Sum256([]byte("bigo-ai-settings:" + value))
	return sum[:], nil
}

func validateAIProviderSetting(label string, req dto.SaveAIProviderSettingRequest) error {
	if strings.TrimSpace(req.Model) == "" {
		return fmt.Errorf("请填写%s名称", label)
	}
	if len(req.Model) > 255 || len(req.BaseURL) > 1024 || len(req.APIKey) > 8192 {
		return fmt.Errorf("%s配置内容过长", label)
	}
	parsed, err := url.ParseRequestURI(strings.TrimSpace(req.BaseURL))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("请填写有效的%s接口地址", label)
	}
	return nil
}

func aiSettingVO(current config.AIConfig, source string) *dto.AISettingVO {
	return &dto.AISettingVO{
		Chat: dto.AIProviderSettingVO{
			Model:            current.Chat.Model,
			BaseURL:          current.Chat.BaseURL,
			APIKeyConfigured: strings.TrimSpace(current.Chat.APIKey) != "",
			MaskedAPIKey:     current.Chat.MaskedAPIKey(),
		},
		Multimodal: dto.AIProviderSettingVO{
			Model:            current.Multimodal.Model,
			BaseURL:          current.Multimodal.BaseURL,
			APIKeyConfigured: strings.TrimSpace(current.Multimodal.APIKey) != "",
			MaskedAPIKey:     current.Multimodal.MaskedAPIKey(),
		},
		Source: source,
	}
}
