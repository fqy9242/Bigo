package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	systemTranslationSettingID int64 = 1
	youdaoTranslationEndpoint        = "https://openapi.youdao.com/api"
	translationProviderYoudao        = "youdao"
	maxTranslationRunes              = 500
)

type cachedTranslation struct {
	result    dto.TranslationResultVO
	expiresAt time.Time
}

type TranslationService struct {
	mu            sync.RWMutex
	encryptionKey string
	client        *http.Client
	endpoint      string
	cache         map[string]cachedTranslation
}

var DefaultTranslationService = NewTranslationService()

func NewTranslationService() *TranslationService {
	return &TranslationService{
		client:   &http.Client{Timeout: 15 * time.Second},
		endpoint: youdaoTranslationEndpoint,
		cache:    make(map[string]cachedTranslation),
	}
}

func (s *TranslationService) Initialize(encryptionKey string) {
	s.mu.Lock()
	s.encryptionKey = strings.TrimSpace(encryptionKey)
	s.mu.Unlock()
}

func (s *TranslationService) GetSetting(userID int64) (*dto.TranslationSettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	setting, err := s.loadSetting()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &dto.TranslationSettingVO{Provider: translationProviderYoudao, Source: "default"}, nil
	}
	if err != nil {
		return nil, err
	}
	return translationSettingVO(setting), nil
}

func (s *TranslationService) SaveSetting(userID int64, req dto.SaveTranslationSettingRequest) (*dto.TranslationSettingVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		provider = translationProviderYoudao
	}
	if provider != translationProviderYoudao {
		return nil, errors.New("目前仅支持有道智云官方文本翻译 API")
	}
	appKey := strings.TrimSpace(req.AppKey)
	if len(appKey) > 255 {
		return nil, errors.New("应用 ID 过长")
	}

	setting, err := s.loadSetting()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		setting = &model.SystemTranslationSetting{ID: systemTranslationSettingID}
	} else if err != nil {
		return nil, err
	}
	setting.Enabled = req.Enabled
	setting.Provider = provider
	setting.AppKey = appKey
	if req.ClearAPISecret {
		setting.APISecretEncrypted = ""
	} else if strings.TrimSpace(req.APISecret) != "" {
		encrypted, encryptErr := s.encryptSecret(strings.TrimSpace(req.APISecret))
		if encryptErr != nil {
			return nil, encryptErr
		}
		setting.APISecretEncrypted = encrypted
	}
	if setting.Enabled && (setting.AppKey == "" || setting.APISecretEncrypted == "") {
		return nil, errors.New("启用翻译服务前请填写有道智云应用 ID 和应用密钥")
	}
	if err := repository.DB.Save(setting).Error; err != nil {
		return nil, err
	}
	s.clearCache()
	return translationSettingVO(setting), nil
}

func (s *TranslationService) Test(userID int64) (*dto.TranslationResultVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	return s.Translate(context.Background(), "hello", "zh-CHS")
}

func (s *TranslationService) Translate(ctx context.Context, text, targetLanguage string) (*dto.TranslationResultVO, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, errors.New("请输入要查询的单词或短语")
	}
	if utf8.RuneCountInString(text) > maxTranslationRunes {
		return nil, fmt.Errorf("单次最多翻译 %d 个字符", maxTranslationRunes)
	}
	targetLanguage, err := normalizeTranslationTarget(text, targetLanguage)
	if err != nil {
		return nil, err
	}
	setting, err := s.loadSetting()
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && !setting.Enabled) {
		return nil, errors.New("翻译服务尚未配置，请联系管理员在“翻译设置”中启用有道智云")
	}
	if err != nil {
		return nil, err
	}
	if setting.Provider != translationProviderYoudao {
		return nil, errors.New("当前翻译服务配置无效，请联系管理员检查翻译设置")
	}
	secret, err := s.decryptSecret(setting.APISecretEncrypted)
	if err != nil || setting.AppKey == "" || secret == "" {
		return nil, errors.New("翻译服务凭据不完整，请联系管理员检查翻译设置")
	}

	cacheKey := setting.AppKey + "\x00" + targetLanguage + "\x00" + text
	if cached, ok := s.getCached(cacheKey); ok {
		copy := cached
		return normalizeTranslationCollections(&copy), nil
	}
	result, err := s.translateYoudao(ctx, setting.AppKey, secret, text, targetLanguage)
	if err != nil {
		return nil, err
	}
	result = normalizeTranslationCollections(result)
	s.setCached(cacheKey, *result)
	return result, nil
}

type youdaoTranslationResponse struct {
	ErrorCode   string   `json:"errorCode"`
	Query       string   `json:"query"`
	Translation []string `json:"translation"`
	Language    string   `json:"l"`
	Basic       struct {
		Phonetic   string   `json:"phonetic"`
		USPhonetic string   `json:"us-phonetic"`
		UKPhonetic string   `json:"uk-phonetic"`
		Explains   []string `json:"explains"`
	} `json:"basic"`
}

func (s *TranslationService) translateYoudao(ctx context.Context, appKey, secret, text, targetLanguage string) (*dto.TranslationResultVO, error) {
	salt, err := randomTranslationSalt()
	if err != nil {
		return nil, errors.New("生成翻译请求签名失败")
	}
	curtime := strconv.FormatInt(time.Now().Unix(), 10)
	values := url.Values{
		"q":        {text},
		"from":     {"auto"},
		"to":       {targetLanguage},
		"appKey":   {appKey},
		"salt":     {salt},
		"sign":     {youdaoSign(appKey, secret, text, salt, curtime)},
		"signType": {"v3"},
		"curtime":  {curtime},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errors.New("翻译服务响应超时，请稍后重试")
		}
		return nil, errors.New("暂时无法连接翻译服务，请稍后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("翻译服务暂时不可用（HTTP %d）", resp.StatusCode)
	}
	var payload youdaoTranslationResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return nil, errors.New("翻译服务返回了无法识别的数据")
	}
	if payload.ErrorCode != "0" {
		return nil, youdaoError(payload.ErrorCode)
	}
	sourceLanguage := "auto"
	if parts := strings.SplitN(payload.Language, "2", 2); len(parts) == 2 && parts[0] != "" {
		sourceLanguage = parts[0]
	}
	return normalizeTranslationCollections(&dto.TranslationResultVO{
		SourceText:          text,
		SourceLanguage:      sourceLanguage,
		TargetLanguage:      targetLanguage,
		Translations:        payload.Translation,
		Phonetic:            payload.Basic.Phonetic,
		USPhonetic:          payload.Basic.USPhonetic,
		UKPhonetic:          payload.Basic.UKPhonetic,
		Explains:            payload.Basic.Explains,
		Provider:            translationProviderYoudao,
		ProviderAttribution: "翻译结果由有道智云提供",
	}), nil
}

func normalizeTranslationCollections(result *dto.TranslationResultVO) *dto.TranslationResultVO {
	if result == nil {
		return result
	}
	if result.Translations == nil {
		result.Translations = []string{}
	}
	if result.Explains == nil {
		result.Explains = []string{}
	}
	return result
}

func normalizeTranslationTarget(text, target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" || target == "auto" {
		for _, r := range text {
			if unicode.Is(unicode.Han, r) {
				return "en", nil
			}
		}
		return "zh-CHS", nil
	}
	switch target {
	case "zh-CHS", "en", "ja", "ko", "fr", "de", "es", "ru":
		return target, nil
	default:
		return "", errors.New("暂不支持所选目标语言")
	}
}

func youdaoSign(appKey, secret, text, salt, curtime string) string {
	sum := sha256.Sum256([]byte(appKey + truncateYoudaoInput(text) + salt + curtime + secret))
	return hex.EncodeToString(sum[:])
}

func truncateYoudaoInput(value string) string {
	runes := []rune(value)
	if len(runes) <= 20 {
		return value
	}
	return string(runes[:10]) + strconv.Itoa(len(runes)) + string(runes[len(runes)-10:])
}

func randomTranslationSalt() (string, error) {
	data := make([]byte, 16)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(data), nil
}

func (s *TranslationService) loadSetting() (*model.SystemTranslationSetting, error) {
	var setting model.SystemTranslationSetting
	if err := repository.DB.First(&setting, systemTranslationSettingID).Error; err != nil {
		return nil, err
	}
	return &setting, nil
}

func (s *TranslationService) encryptSecret(secret string) (string, error) {
	keyText := s.currentEncryptionKey()
	if keyText == "" {
		return "", errors.New("服务器缺少 BIGO_SETTINGS_ENCRYPTION_KEY，无法安全保存翻译密钥")
	}
	block, err := aes.NewCipher(deriveTranslationSettingsKey(keyText))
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
	return base64.RawStdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(secret), nil)), nil
}

func (s *TranslationService) decryptSecret(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	keyText := s.currentEncryptionKey()
	if keyText == "" {
		return "", errors.New("服务器缺少翻译配置加密密钥")
	}
	data, err := base64.RawStdEncoding.DecodeString(value)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(deriveTranslationSettingsKey(keyText))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("翻译密钥格式错误")
	}
	plain, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *TranslationService) currentEncryptionKey() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.encryptionKey
}

func deriveTranslationSettingsKey(value string) []byte {
	sum := sha256.Sum256([]byte("bigo-translation-settings\x00" + value))
	return sum[:]
}

func (s *TranslationService) getCached(key string) (dto.TranslationResultVO, bool) {
	s.mu.RLock()
	cached, ok := s.cache[key]
	s.mu.RUnlock()
	if !ok || time.Now().After(cached.expiresAt) {
		return dto.TranslationResultVO{}, false
	}
	return cached.result, true
}

func (s *TranslationService) setCached(key string, result dto.TranslationResultVO) {
	s.mu.Lock()
	if len(s.cache) >= 1000 {
		s.cache = make(map[string]cachedTranslation)
	}
	s.cache[key] = cachedTranslation{result: result, expiresAt: time.Now().Add(6 * time.Hour)}
	s.mu.Unlock()
}

func (s *TranslationService) clearCache() {
	s.mu.Lock()
	s.cache = make(map[string]cachedTranslation)
	s.mu.Unlock()
}

func translationSettingVO(setting *model.SystemTranslationSetting) *dto.TranslationSettingVO {
	return &dto.TranslationSettingVO{
		Enabled:             setting.Enabled,
		Provider:            setting.Provider,
		AppKey:              setting.AppKey,
		APISecretConfigured: setting.APISecretEncrypted != "",
		Source:              "database",
	}
}

func youdaoError(code string) error {
	messages := map[string]string{
		"101": "翻译服务缺少必要参数，请联系管理员检查配置",
		"102": "翻译服务暂不支持该语言方向",
		"103": "输入内容超过翻译服务长度限制",
		"108": "有道智云应用 ID 无效，请联系管理员检查翻译设置",
		"110": "有道智云应用未绑定文本翻译服务",
		"111": "有道智云开发者账号无效",
		"202": "有道智云签名校验失败，请联系管理员检查应用密钥",
		"401": "有道智云账户余额不足",
	}
	if message, ok := messages[code]; ok {
		return errors.New(message)
	}
	return fmt.Errorf("翻译服务返回错误（%s）", code)
}
