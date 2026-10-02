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
	"regexp"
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
	youdaoDictionaryEndpoint         = "https://openapi.youdao.com/v2/dict"
	youdaoSuggestionEndpoint         = "https://dict.youdao.com/suggest"
	translationProviderYoudao        = "youdao"
	maxTranslationRunes              = 500
)

type cachedTranslation struct {
	result    dto.TranslationResultVO
	expiresAt time.Time
}

type TranslationService struct {
	mu                 sync.RWMutex
	encryptionKey      string
	client             *http.Client
	endpoint           string
	dictionaryEndpoint string
	suggestionEndpoint string
	cache              map[string]cachedTranslation
}

var DefaultTranslationService = NewTranslationService()

func NewTranslationService() *TranslationService {
	return &TranslationService{
		client:             &http.Client{Timeout: 15 * time.Second},
		endpoint:           youdaoTranslationEndpoint,
		dictionaryEndpoint: youdaoDictionaryEndpoint,
		suggestionEndpoint: youdaoSuggestionEndpoint,
		cache:              make(map[string]cachedTranslation),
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
	requestedTarget := strings.TrimSpace(targetLanguage)
	automaticDirection := requestedTarget == "" || requestedTarget == "auto"
	targetLanguage, err := normalizeTranslationTarget(text, requestedTarget)
	if err != nil {
		return nil, err
	}
	sourceLanguage := "auto"
	if automaticDirection {
		sourceLanguage = inferAutomaticTranslationSource(text)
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

	cacheKey := setting.AppKey + "\x00" + sourceLanguage + "\x00" + targetLanguage + "\x00" + text
	if cached, ok := s.getCached(cacheKey); ok {
		result := cloneTranslationResult(cached)
		return s.enrichDictionaryResult(ctx, setting.AppKey, secret, result), nil
	}
	result, err := s.translateYoudao(ctx, setting.AppKey, secret, text, sourceLanguage, targetLanguage)
	if err != nil {
		return nil, err
	}
	result = normalizeTranslationCollections(result)
	s.setCached(cacheKey, *result)
	return s.enrichDictionaryResult(ctx, setting.AppKey, secret, result), nil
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

func (s *TranslationService) translateYoudao(ctx context.Context, appKey, secret, text, sourceLanguage, targetLanguage string) (*dto.TranslationResultVO, error) {
	salt, err := randomTranslationSalt()
	if err != nil {
		return nil, errors.New("生成翻译请求签名失败")
	}
	curtime := strconv.FormatInt(time.Now().Unix(), 10)
	values := url.Values{
		"q":        {text},
		"from":     {sourceLanguage},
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
	resolvedSourceLanguage := sourceLanguage
	if parts := strings.SplitN(payload.Language, "2", 2); len(parts) == 2 && parts[0] != "" {
		resolvedSourceLanguage = parts[0]
	}
	return normalizeTranslationCollections(&dto.TranslationResultVO{
		SourceText:          text,
		SourceLanguage:      resolvedSourceLanguage,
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

type youdaoDictionaryDetails struct {
	Phonetic   string
	USPhonetic string
	UKPhonetic string
	Explains   []string
}

type youdaoDictionaryResponse struct {
	ErrorCode string          `json:"errorCode"`
	Result    json.RawMessage `json:"result"`
}

type youdaoSuggestionResponse struct {
	Data struct {
		Entries []struct {
			Entry   string `json:"entry"`
			Explain string `json:"explain"`
		} `json:"entries"`
	} `json:"data"`
}

var dictionaryPOSBoundary = regexp.MustCompile(`(?i)[;；]\s*((?:vt|vi|adj|adv|prep|pron|conj|num|art|aux|modal|abbr|phr|int|det|n|v)\.)\s*`)

func (s *TranslationService) enrichDictionaryResult(
	ctx context.Context,
	appKey string,
	secret string,
	result *dto.TranslationResultVO,
) *dto.TranslationResultVO {
	if result == nil || !shouldLookupDictionary(result.SourceText, result.SourceLanguage, result.TargetLanguage) {
		return normalizeTranslationCollections(result)
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	details, err := s.lookupYoudaoDictionary(
		lookupCtx,
		appKey,
		secret,
		result.SourceText,
		result.SourceLanguage,
		result.TargetLanguage,
	)
	cancel()
	if err != nil || len(details.Explains) == 0 {
		lookupCtx, cancel = context.WithTimeout(ctx, 3*time.Second)
		details, _ = s.lookupYoudaoSuggestion(lookupCtx, result.SourceText)
		cancel()
	}
	if len(details.Explains) == 0 && details.Phonetic == "" && details.USPhonetic == "" && details.UKPhonetic == "" {
		return normalizeTranslationCollections(result)
	}

	mergeDictionaryDetails(result, details)
	result.ProviderAttribution = "翻译与词典释义由有道提供"
	return normalizeTranslationCollections(result)
}

func shouldLookupDictionary(text, sourceLanguage, targetLanguage string) bool {
	if sourceLanguage != "en" || targetLanguage != "zh-CHS" {
		return false
	}
	fields := strings.Fields(text)
	if len(fields) == 0 || len(fields) > 4 || utf8.RuneCountInString(text) > 80 {
		return false
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsSpace(r) || r == '-' || r == '\'' {
			continue
		}
		return false
	}
	return true
}

func (s *TranslationService) lookupYoudaoDictionary(
	ctx context.Context,
	appKey string,
	secret string,
	text string,
	sourceLanguage string,
	targetLanguage string,
) (youdaoDictionaryDetails, error) {
	dictionaryName := youdaoDictionaryName(sourceLanguage, targetLanguage)
	if dictionaryName == "" {
		return youdaoDictionaryDetails{}, errors.New("unsupported dictionary direction")
	}
	salt, err := randomTranslationSalt()
	if err != nil {
		return youdaoDictionaryDetails{}, err
	}
	curtime := strconv.FormatInt(time.Now().Unix(), 10)
	values := url.Values{
		"q":        {text},
		"langType": {sourceLanguage},
		"appKey":   {appKey},
		"dicts":    {dictionaryName},
		"salt":     {salt},
		"sign":     {youdaoSign(appKey, secret, text, salt, curtime)},
		"signType": {"v3"},
		"curtime":  {curtime},
		"docType":  {"json"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.dictionaryEndpoint, strings.NewReader(values.Encode()))
	if err != nil {
		return youdaoDictionaryDetails{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return youdaoDictionaryDetails{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return youdaoDictionaryDetails{}, fmt.Errorf("dictionary HTTP %d", resp.StatusCode)
	}
	var payload youdaoDictionaryResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
		return youdaoDictionaryDetails{}, err
	}
	if payload.ErrorCode != "0" {
		return youdaoDictionaryDetails{}, fmt.Errorf("dictionary error %s", payload.ErrorCode)
	}
	details := decodeYoudaoDictionaryDetails(payload.Result)
	if len(details.Explains) == 0 {
		return details, errors.New("dictionary returned no explanations")
	}
	return details, nil
}

func (s *TranslationService) lookupYoudaoSuggestion(ctx context.Context, text string) (youdaoDictionaryDetails, error) {
	endpoint, err := url.Parse(s.suggestionEndpoint)
	if err != nil {
		return youdaoDictionaryDetails{}, err
	}
	query := endpoint.Query()
	query.Set("q", text)
	query.Set("le", "eng")
	query.Set("num", "5")
	query.Set("doctype", "json")
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return youdaoDictionaryDetails{}, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return youdaoDictionaryDetails{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return youdaoDictionaryDetails{}, fmt.Errorf("dictionary suggestion HTTP %d", resp.StatusCode)
	}
	var payload youdaoSuggestionResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return youdaoDictionaryDetails{}, err
	}
	for _, entry := range payload.Data.Entries {
		if strings.EqualFold(strings.TrimSpace(entry.Entry), strings.TrimSpace(text)) {
			explains := splitDictionaryExplains(entry.Explain)
			if len(explains) > 0 {
				return youdaoDictionaryDetails{Explains: explains}, nil
			}
		}
	}
	return youdaoDictionaryDetails{}, errors.New("dictionary suggestion has no exact match")
}

func youdaoDictionaryName(sourceLanguage, targetLanguage string) string {
	switch sourceLanguage + "2" + targetLanguage {
	case "en2zh-CHS":
		return "ec"
	case "zh-CHS2en":
		return "ce"
	case "ja2zh-CHS":
		return "jc"
	case "zh-CHS2ja":
		return "cj"
	case "ko2zh-CHS":
		return "kc"
	case "zh-CHS2ko":
		return "ck"
	default:
		return ""
	}
}

func decodeYoudaoDictionaryDetails(raw json.RawMessage) youdaoDictionaryDetails {
	if len(raw) == 0 {
		return youdaoDictionaryDetails{}
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return youdaoDictionaryDetails{}
	}
	details := youdaoDictionaryDetails{}
	walkYoudaoDictionaryValue(value, &details)
	details.Explains = uniqueNonEmptyStrings(details.Explains)
	return details
}

func walkYoudaoDictionaryValue(value any, details *youdaoDictionaryDetails) {
	switch current := value.(type) {
	case []any:
		for _, item := range current {
			walkYoudaoDictionaryValue(item, details)
		}
	case map[string]any:
		if basic, ok := current["basic"].(map[string]any); ok {
			mergeDictionaryBasic(details, basic)
		}
		for key, child := range current {
			if key != "basic" {
				walkYoudaoDictionaryValue(child, details)
			}
		}
	}
}

func mergeDictionaryBasic(details *youdaoDictionaryDetails, basic map[string]any) {
	if details.Phonetic == "" {
		details.Phonetic = firstDictionaryString(basic, "phonetic")
	}
	if details.USPhonetic == "" {
		details.USPhonetic = firstDictionaryString(basic, "usPhonetic", "us-phonetic")
	}
	if details.UKPhonetic == "" {
		details.UKPhonetic = firstDictionaryString(basic, "ukPhonetic", "uk-phonetic")
	}
	for _, key := range []string{"explains", "explain"} {
		switch value := basic[key].(type) {
		case string:
			details.Explains = append(details.Explains, splitDictionaryExplains(value)...)
		case []any:
			for _, item := range value {
				if text, ok := item.(string); ok {
					details.Explains = append(details.Explains, splitDictionaryExplains(text)...)
				}
			}
		}
	}
}

func firstDictionaryString(values map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := values[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func splitDictionaryExplains(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	value = dictionaryPOSBoundary.ReplaceAllString(value, "\n$1 ")
	return uniqueNonEmptyStrings(strings.Split(value, "\n"))
}

func uniqueNonEmptyStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result
}

func mergeDictionaryDetails(result *dto.TranslationResultVO, details youdaoDictionaryDetails) {
	if result.Phonetic == "" {
		result.Phonetic = details.Phonetic
	}
	if result.USPhonetic == "" {
		result.USPhonetic = details.USPhonetic
	}
	if result.UKPhonetic == "" {
		result.UKPhonetic = details.UKPhonetic
	}
	result.Explains = uniqueNonEmptyStrings(append(result.Explains, details.Explains...))
}

func cloneTranslationResult(result dto.TranslationResultVO) *dto.TranslationResultVO {
	result.Translations = append([]string(nil), result.Translations...)
	result.Explains = append([]string(nil), result.Explains...)
	return &result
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

func inferAutomaticTranslationSource(text string) string {
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			return "zh-CHS"
		}
	}
	return "en"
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
