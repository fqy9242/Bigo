package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/tmc/langchaingo/llms"
	"gorm.io/gorm"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	systemAISettingID              int64 = 1
	environmentChatProfileID       int64 = -1
	environmentMultimodalProfileID int64 = -2
	aiProfileTestTimeout                 = 30 * time.Second
)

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
	if err := s.migrateLegacySetting(); err != nil {
		return config.AIConfig{}, err
	}
	return s.EffectiveConfig()
}

func (s *AISettingsService) Get(userID int64) (*dto.AISettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	return s.overview()
}

func (s *AISettingsService) TestProfile(
	ctx context.Context,
	userID int64,
	req dto.TestAIProfileRequest,
) (*dto.AIProfileTestVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	providerRequest := dto.SaveAIProviderSettingRequest{
		Model:    req.Model,
		BaseURL:  req.BaseURL,
		ProxyURL: req.ProxyURL,
		APIKey:   req.APIKey,
	}
	if err := validateAIProviderSetting("AI 模型", providerRequest); err != nil {
		return nil, err
	}

	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" && !req.ClearAPIKey && req.ProfileID != 0 {
		stored, err := s.providerConfigForProfileID(req.ProfileID, nil)
		if err != nil {
			return nil, err
		}
		apiKey = stored.APIKey
	}
	provider := config.AIProviderConfig{
		Model:    strings.TrimSpace(req.Model),
		BaseURL:  strings.TrimRight(strings.TrimSpace(req.BaseURL), "/"),
		ProxyURL: strings.TrimSpace(req.ProxyURL),
		APIKey:   apiKey,
	}
	testContext, cancel := context.WithTimeout(ctx, aiProfileTestTimeout)
	defer cancel()
	latency, responseText, err := testAIProviderRequest(testContext, provider)
	if err != nil {
		return nil, formatAIProfileTestError(err, apiKey)
	}
	return &dto.AIProfileTestVO{
		Message:         "连接成功，模型已正常返回响应",
		LatencyMS:       max(latency.Milliseconds(), 1),
		ResponsePreview: truncateAIProfileTestMessage(strings.TrimSpace(responseText), 800),
	}, nil
}

func testAIProviderRequest(
	ctx context.Context,
	provider config.AIProviderConfig,
) (time.Duration, string, error) {
	startedAt := time.Now()
	model, modelName, err := newOpenAIModel(provider, false)
	if err != nil {
		return time.Since(startedAt), "", err
	}
	result, err := llms.GenerateFromSinglePrompt(
		ctx,
		model,
		"这是连接测试。请只回复 OK。",
		llms.WithModel(modelName),
		llms.WithTemperature(0),
		llms.WithMaxTokens(64),
	)
	latency := time.Since(startedAt)
	if err != nil {
		return latency, "", err
	}
	if strings.TrimSpace(result) == "" {
		return latency, "", errors.New("AI 返回了空响应")
	}
	return latency, result, nil
}

func formatAIProfileTestError(err error, apiKey string) error {
	if err == nil {
		return nil
	}
	message := sanitizeAIProfileTestDetail(err.Error(), apiKey)
	lower := strings.ToLower(message)
	summary := ""
	switch {
	case errors.Is(err, context.DeadlineExceeded) || strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "timeout"):
		summary = "AI 请求超时，请检查接口地址、网络或模型响应速度"
	case strings.Contains(lower, "401") || strings.Contains(lower, "unauthorized") || strings.Contains(lower, "authentication") || strings.Contains(lower, "invalid api key"):
		summary = "AI 鉴权失败，请检查 API Key 是否正确且仍然有效"
	case strings.Contains(lower, "cloudflare") || strings.Contains(lower, "attention required"):
		summary = "AI 中转站拦截了服务器网络出口，请配置代理或联系服务商放行服务器 IP"
	case strings.Contains(lower, "403") || strings.Contains(lower, "forbidden"):
		summary = "AI 服务拒绝访问，请检查 API Key、模型权限或服务器出口 IP 是否被拦截"
	case strings.Contains(lower, "404") || strings.Contains(lower, "model not found") || strings.Contains(lower, "does not exist"):
		summary = "AI 接口或模型不存在，请检查 Base URL 和模型名称"
	case strings.Contains(lower, "429") || strings.Contains(lower, "rate limit") || strings.Contains(lower, "too many requests"):
		summary = "AI 请求被限流，请检查额度或稍后重试"
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") || strings.Contains(lower, "dial tcp") || strings.Contains(lower, "tls"):
		summary = "无法连接 AI 接口，请检查 Base URL、DNS 和 TLS 配置"
	default:
		summary = "AI 请求失败"
	}
	if message == "" {
		return errors.New(summary)
	}
	return errors.New(summary + "；服务返回：" + message)
}

var aiProfileSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(authorization["']?\s*[:=]\s*["']?(?:bearer\s+)?)[^"',\s}]+`),
	regexp.MustCompile(`(?i)((?:api[_-]?key|access[_-]?token|token)["']?\s*[:=]\s*["']?)[^"',&\s}]+`),
	regexp.MustCompile(`(?i)([?&](?:api[_-]?key|access_token|token|key)=)[^&\s]+`),
}

func sanitizeAIProfileTestDetail(value string, apiKey string) string {
	message := strings.TrimSpace(value)
	if apiKey != "" {
		message = strings.ReplaceAll(message, apiKey, "****")
	}
	for _, pattern := range aiProfileSecretPatterns {
		message = pattern.ReplaceAllString(message, "${1}****")
	}
	return truncateAIProfileTestMessage(message, 500)
}

func truncateAIProfileTestMessage(value string, maxRunes int) string {
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes]) + "…"
}

func (s *AISettingsService) CreateProfile(userID int64, req dto.SaveAIProfileRequest) (*dto.AIProfileVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	if err := validateAIProfileSetting(req); err != nil {
		return nil, err
	}
	if err := ensureAIProfileNameAvailable(0, req.Name); err != nil {
		return nil, err
	}
	profile := model.SystemAIProfile{
		Name:     strings.TrimSpace(req.Name),
		Model:    strings.TrimSpace(req.Model),
		BaseURL:  strings.TrimRight(strings.TrimSpace(req.BaseURL), "/"),
		ProxyURL: strings.TrimSpace(req.ProxyURL),
	}
	if err := s.applyProfileAPIKey(&profile, req); err != nil {
		return nil, fmt.Errorf("API Key 保存失败: %w", err)
	}
	if err := repository.DB.Create(&profile).Error; err != nil {
		return nil, err
	}
	result, err := s.profileVO(profile)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *AISettingsService) UpdateProfile(userID, profileID int64, req dto.SaveAIProfileRequest) (*dto.AIProfileVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	if profileID <= 0 {
		return nil, errors.New("服务器环境变量配置不能编辑")
	}
	if err := validateAIProfileSetting(req); err != nil {
		return nil, err
	}
	if err := ensureAIProfileNameAvailable(profileID, req.Name); err != nil {
		return nil, err
	}
	var profile model.SystemAIProfile
	if err := repository.DB.First(&profile, profileID).Error; err != nil {
		return nil, errors.New("AI 配置不存在")
	}
	profile.Name = strings.TrimSpace(req.Name)
	profile.Model = strings.TrimSpace(req.Model)
	profile.BaseURL = strings.TrimRight(strings.TrimSpace(req.BaseURL), "/")
	profile.ProxyURL = strings.TrimSpace(req.ProxyURL)
	if err := s.applyProfileAPIKey(&profile, req); err != nil {
		return nil, fmt.Errorf("API Key 保存失败: %w", err)
	}

	usage, err := s.currentUsage()
	if err != nil {
		return nil, err
	}
	active := usage.ChatProfileID == profile.ID || usage.MultimodalProfileID == profile.ID
	var runtime aiServiceRuntime
	if active {
		effective, buildErr := s.configForUsage(usage, &profile)
		if buildErr != nil {
			return nil, buildErr
		}
		runtime, buildErr = buildAiServiceRuntime(effective)
		if buildErr != nil {
			return nil, buildErr
		}
	}
	if err := repository.DB.Save(&profile).Error; err != nil {
		return nil, err
	}
	if active {
		DefaultAiService.applyRuntime(runtime)
	}
	result, err := s.profileVO(profile)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *AISettingsService) DeleteProfile(userID, profileID int64) error {
	if err := ensureSystemAdmin(userID); err != nil {
		return err
	}
	if profileID <= 0 {
		return errors.New("服务器环境变量配置不能删除")
	}
	usage, err := s.currentUsage()
	if err != nil {
		return err
	}
	if usage.ChatProfileID == profileID || usage.MultimodalProfileID == profileID {
		return errors.New("该配置正在使用，请先切换用途绑定")
	}
	result := repository.DB.Delete(&model.SystemAIProfile{}, profileID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("AI 配置不存在")
	}
	return nil
}

func (s *AISettingsService) SaveUsage(userID int64, req dto.SaveAIUsageSettingRequest) (*dto.AISettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	usage := model.SystemAIUsageSetting{
		ID:                  systemAISettingID,
		ChatProfileID:       req.ChatProfileID,
		MultimodalProfileID: req.MultimodalProfileID,
	}
	effective, err := s.configForUsage(usage, nil)
	if err != nil {
		return nil, err
	}
	runtime, err := buildAiServiceRuntime(effective)
	if err != nil {
		return nil, err
	}
	if err := repository.DB.Save(&usage).Error; err != nil {
		return nil, err
	}
	DefaultAiService.applyRuntime(runtime)
	return s.overview()
}

func (s *AISettingsService) EffectiveConfig() (config.AIConfig, error) {
	usage, err := s.currentUsage()
	if err != nil {
		return config.AIConfig{}, err
	}
	return s.configForUsage(usage, nil)
}

func (s *AISettingsService) overview() (*dto.AISettingVO, error) {
	usage, err := s.currentUsage()
	if err != nil {
		return nil, err
	}
	effective, err := s.configForUsage(usage, nil)
	if err != nil {
		return nil, err
	}
	profiles, err := s.listProfiles()
	if err != nil {
		return nil, err
	}
	source := "environment"
	if usage.ChatProfileID > 0 || usage.MultimodalProfileID > 0 {
		source = "database"
	}
	return aiSettingVO(effective, profiles, usage, source), nil
}

func (s *AISettingsService) listProfiles() ([]dto.AIProfileVO, error) {
	s.mu.RLock()
	base := s.baseConfig
	s.mu.RUnlock()
	profiles := []dto.AIProfileVO{
		environmentProfileVO(environmentChatProfileID, "环境变量 · 文本模型", base.Chat),
		environmentProfileVO(environmentMultimodalProfileID, "环境变量 · 视觉模型", base.Multimodal),
	}
	var stored []model.SystemAIProfile
	if err := repository.DB.Order("updated_at DESC, id DESC").Find(&stored).Error; err != nil {
		return nil, err
	}
	for _, profile := range stored {
		item, err := s.profileVO(profile)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, item)
	}
	return profiles, nil
}

func (s *AISettingsService) currentUsage() (model.SystemAIUsageSetting, error) {
	var usage model.SystemAIUsageSetting
	err := repository.DB.First(&usage, systemAISettingID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.SystemAIUsageSetting{
			ID:                  systemAISettingID,
			ChatProfileID:       environmentChatProfileID,
			MultimodalProfileID: environmentMultimodalProfileID,
		}, nil
	}
	return usage, err
}

func (s *AISettingsService) configForUsage(usage model.SystemAIUsageSetting, override *model.SystemAIProfile) (config.AIConfig, error) {
	chat, err := s.providerConfigForProfileID(usage.ChatProfileID, override)
	if err != nil {
		return config.AIConfig{}, fmt.Errorf("对话用途配置无效: %w", err)
	}
	multimodal, err := s.providerConfigForProfileID(usage.MultimodalProfileID, override)
	if err != nil {
		return config.AIConfig{}, fmt.Errorf("识图与阅卷用途配置无效: %w", err)
	}
	return config.AIConfig{Chat: chat, Multimodal: multimodal}, nil
}

func (s *AISettingsService) providerConfigForProfileID(profileID int64, override *model.SystemAIProfile) (config.AIProviderConfig, error) {
	s.mu.RLock()
	base := s.baseConfig
	s.mu.RUnlock()
	switch profileID {
	case environmentChatProfileID:
		return base.Chat, nil
	case environmentMultimodalProfileID:
		return base.Multimodal, nil
	}
	if profileID <= 0 {
		return config.AIProviderConfig{}, errors.New("请选择有效的 AI 配置")
	}
	var profile model.SystemAIProfile
	if override != nil && override.ID == profileID {
		profile = *override
	} else if err := repository.DB.First(&profile, profileID).Error; err != nil {
		return config.AIProviderConfig{}, errors.New("所选 AI 配置不存在")
	}
	apiKey, err := s.profileAPIKey(profile)
	if err != nil {
		return config.AIProviderConfig{}, fmt.Errorf("API Key 解密失败: %w", err)
	}
	return config.AIProviderConfig{
		Model:    profile.Model,
		BaseURL:  profile.BaseURL,
		ProxyURL: profile.ProxyURL,
		APIKey:   apiKey,
	}, nil
}

func (s *AISettingsService) profileVO(profile model.SystemAIProfile) (dto.AIProfileVO, error) {
	apiKey, err := s.profileAPIKey(profile)
	if err != nil {
		return dto.AIProfileVO{}, fmt.Errorf("配置 %s 的 API Key 解密失败: %w", profile.Name, err)
	}
	provider := config.AIProviderConfig{
		Model:    profile.Model,
		BaseURL:  profile.BaseURL,
		ProxyURL: profile.ProxyURL,
		APIKey:   apiKey,
	}
	return dto.AIProfileVO{
		ID:               profile.ID,
		Name:             profile.Name,
		Model:            profile.Model,
		BaseURL:          profile.BaseURL,
		ProxyURL:         profile.ProxyURL,
		APIKeyConfigured: strings.TrimSpace(apiKey) != "",
		MaskedAPIKey:     provider.MaskedAPIKey(),
		Source:           "database",
		Editable:         true,
	}, nil
}

func environmentProfileVO(id int64, name string, provider config.AIProviderConfig) dto.AIProfileVO {
	return dto.AIProfileVO{
		ID:               id,
		Name:             name,
		Model:            provider.Model,
		BaseURL:          provider.BaseURL,
		ProxyURL:         provider.ProxyURL,
		APIKeyConfigured: strings.TrimSpace(provider.APIKey) != "",
		MaskedAPIKey:     provider.MaskedAPIKey(),
		Source:           "environment",
		Editable:         false,
	}
}

func (s *AISettingsService) migrateLegacySetting() error {
	s.mu.RLock()
	base := s.baseConfig
	s.mu.RUnlock()
	var usage model.SystemAIUsageSetting
	if err := repository.DB.First(&usage, systemAISettingID).Error; err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	var profileCount int64
	if err := repository.DB.Model(&model.SystemAIProfile{}).Count(&profileCount).Error; err != nil {
		return err
	}
	if profileCount > 0 {
		return nil
	}
	var legacy model.SystemAISetting
	if err := repository.DB.First(&legacy, systemAISettingID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		chat := model.SystemAIProfile{
			Name:            "原文本模型配置",
			Model:           legacy.ChatModel,
			BaseURL:         legacy.ChatBaseURL,
			ProxyURL:        base.Chat.ProxyURL,
			APIKeyEncrypted: legacy.ChatAPIKeyEncrypted,
			APIKeyFallback:  "chat",
		}
		if err := tx.Create(&chat).Error; err != nil {
			return err
		}
		multimodal := model.SystemAIProfile{
			Name:            "原视觉模型配置",
			Model:           legacy.MultimodalModel,
			BaseURL:         legacy.MultimodalBaseURL,
			ProxyURL:        base.Multimodal.ProxyURL,
			APIKeyEncrypted: legacy.MultimodalAPIKeyEncrypted,
			APIKeyFallback:  "multimodal",
		}
		if err := tx.Create(&multimodal).Error; err != nil {
			return err
		}
		return tx.Create(&model.SystemAIUsageSetting{
			ID:                  systemAISettingID,
			ChatProfileID:       chat.ID,
			MultimodalProfileID: multimodal.ID,
		}).Error
	})
}

func (s *AISettingsService) applyProfileAPIKey(profile *model.SystemAIProfile, req dto.SaveAIProfileRequest) error {
	if req.ClearAPIKey {
		profile.APIKeyEncrypted = ""
		profile.APIKeyFallback = ""
		return nil
	}
	if strings.TrimSpace(req.APIKey) == "" {
		return nil
	}
	encrypted, err := s.encryptAPIKey(strings.TrimSpace(req.APIKey))
	if err != nil {
		return err
	}
	profile.APIKeyEncrypted = encrypted
	profile.APIKeyFallback = ""
	return nil
}

func (s *AISettingsService) profileAPIKey(profile model.SystemAIProfile) (string, error) {
	if profile.APIKeyEncrypted != "" {
		return s.decryptAPIKey(profile.APIKeyEncrypted)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	switch profile.APIKeyFallback {
	case "chat":
		return s.baseConfig.Chat.APIKey, nil
	case "multimodal":
		return s.baseConfig.Multimodal.APIKey, nil
	default:
		return "", nil
	}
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

func validateAIProfileSetting(req dto.SaveAIProfileRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return errors.New("请填写配置名称")
	}
	if len(req.Name) > 64 {
		return errors.New("配置名称不能超过 64 个字符")
	}
	return validateAIProviderSetting("AI 模型", dto.SaveAIProviderSettingRequest{
		Model: req.Model, BaseURL: req.BaseURL, ProxyURL: req.ProxyURL, APIKey: req.APIKey,
	})
}

func ensureAIProfileNameAvailable(profileID int64, name string) error {
	var count int64
	query := repository.DB.Model(&model.SystemAIProfile{}).Where("name = ?", strings.TrimSpace(name))
	if profileID > 0 {
		query = query.Where("id <> ?", profileID)
	}
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("已存在同名 AI 配置")
	}
	return nil
}

func validateAIProviderSetting(label string, req dto.SaveAIProviderSettingRequest) error {
	if strings.TrimSpace(req.Model) == "" {
		return fmt.Errorf("请填写%s名称", label)
	}
	if len(req.Model) > 255 || len(req.BaseURL) > 1024 || len(req.ProxyURL) > 1024 || len(req.APIKey) > 8192 {
		return fmt.Errorf("%s配置内容过长", label)
	}
	parsed, err := url.ParseRequestURI(strings.TrimSpace(req.BaseURL))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("请填写有效的%s接口地址", label)
	}
	if _, err := parseAIProxyURL(req.ProxyURL); err != nil {
		return err
	}
	return nil
}

func aiSettingVO(current config.AIConfig, profiles []dto.AIProfileVO, usage model.SystemAIUsageSetting, source string) *dto.AISettingVO {
	return &dto.AISettingVO{
		Chat: dto.AIProviderSettingVO{
			Model:            current.Chat.Model,
			BaseURL:          current.Chat.BaseURL,
			ProxyURL:         current.Chat.ProxyURL,
			APIKeyConfigured: strings.TrimSpace(current.Chat.APIKey) != "",
			MaskedAPIKey:     current.Chat.MaskedAPIKey(),
		},
		Multimodal: dto.AIProviderSettingVO{
			Model:            current.Multimodal.Model,
			BaseURL:          current.Multimodal.BaseURL,
			ProxyURL:         current.Multimodal.ProxyURL,
			APIKeyConfigured: strings.TrimSpace(current.Multimodal.APIKey) != "",
			MaskedAPIKey:     current.Multimodal.MaskedAPIKey(),
		},
		Source:              source,
		Profiles:            profiles,
		ChatProfileID:       usage.ChatProfileID,
		MultimodalProfileID: usage.MultimodalProfileID,
	}
}
