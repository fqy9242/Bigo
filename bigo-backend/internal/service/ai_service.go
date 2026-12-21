package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/schema"
	"gorm.io/gorm"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type AiService struct {
	mu                   sync.RWMutex
	chatLLM              llms.Model
	chatModel            string
	imageChatLLM         llms.Model
	imageChatModel       string
	multimodalLLM        llms.Model
	multimodalModel      string
	multimodalConfig     config.AIProviderConfig
	multimodalHTTPClient *http.Client
}

var DefaultAiService = &AiService{}

type aiServiceRuntime struct {
	chatLLM              llms.Model
	chatModel            string
	imageChatLLM         llms.Model
	imageChatModel       string
	multimodalLLM        llms.Model
	multimodalModel      string
	multimodalConfig     config.AIProviderConfig
	multimodalHTTPClient *http.Client
}

const (
	aiImportQuestionFilesPerBatch = 4
	aiImportQuestionBatchOverlap  = 1
	aiImportMaxConcurrentBatches  = 3
	aiImportMaxTokens             = 12000
	aiAnswerTextQuestionsPerBatch = 8
	aiAnswerMaxImagesPerQuestion  = 8
	aiAnswerChoiceBaseMaxTokens   = 256
	aiAnswerChoiceTokensPerItem   = 64
	aiAnswerOpenMaxTokens         = 12000
	aiOpenQuestionPassingScore    = 80
	aiPaperGradeQuestionsPerBatch = 25
	aiPaperGradeMaxTokens         = 7000
	aiPaperGradeQuestionImages    = 12
	aiPaperGradeAttemptTimeout    = 2 * time.Minute
	aiChatMemoryMessageLimit      = 24
	aiChatMemoryMessageMaxRunes   = 8000
	aiChatScopeBank               = "bank"
	aiChatScopeDaily              = "daily"
)

var aiChatLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

type aiChatScope struct {
	ScopeType     string
	ScopeKey      string
	Title         string
	ContextBankID *int64
}

type aiImportFilePart struct {
	Name    string
	Kind    string
	MIME    string
	Text    string
	DataURL string
	Data    []byte
}

type aiQuestionImportBatch struct {
	QuestionParts []aiImportFilePart
	AnswerParts   []aiImportFilePart
}

type aiQuestionParsePayload struct {
	Questions []dto.AIQuestionDraftVO `json:"questions"`
	Warnings  []string                `json:"warnings"`
}

type aiQuestionImportBatchResult struct {
	Questions []dto.AIQuestionDraftVO
	Warnings  []string
	Raw       string
	Err       error
}

type aiOpenQuestionGradePayload struct {
	Score    int    `json:"score"`
	Correct  bool   `json:"correct"`
	Feedback string `json:"feedback"`
}

type aiPaperQuestion struct {
	ID              int64
	Index           int
	Type            string
	Title           string
	Options         []string
	ReferenceAnswer string
	Analysis        string
	SubQuestions    []dto.OpenSubQuestionVO
	MaxScore        float64
	GradingRules    []appliedGradingRule
}

type aiPaperGradeItem struct {
	QuestionID       int64   `json:"questionId"`
	RecognizedAnswer string  `json:"recognizedAnswer"`
	Score            float64 `json:"score"`
	Correct          bool    `json:"correct"`
	Confidence       int     `json:"confidence"`
	Feedback         string  `json:"feedback"`
}

type aiPaperGradePayload struct {
	Summary string             `json:"summary"`
	Items   []aiPaperGradeItem `json:"items"`
}

type aiAnswerQuestion struct {
	ID           int64
	Title        string
	Type         string
	Chapter      string
	Options      []string
	SubQuestions []dto.OpenSubQuestionVO
}

type aiAnswerSuggestion struct {
	QuestionID int64  `json:"questionId"`
	Answer     string `json:"answer"`
	Reason     string `json:"reason"`
}

type aiAnswerPayload struct {
	Answers []aiAnswerSuggestion `json:"answers"`
}

type aiAnswerBatch struct {
	Questions []aiAnswerQuestion
	HasImages bool
}

func InitAiService(cfg config.AIConfig) error {
	runtime, err := buildAiServiceRuntime(cfg)
	if err != nil {
		return err
	}
	DefaultAiService.applyRuntime(runtime)
	return nil
}

func buildAiServiceRuntime(cfg config.AIConfig) (aiServiceRuntime, error) {
	chatLLM, chatModel, err := newOpenAIModel(cfg.Chat, false)
	if err != nil {
		return aiServiceRuntime{}, fmt.Errorf("init chat AI model: %w", err)
	}

	imageChatLLM, imageChatModel, err := newOpenAIModel(cfg.Multimodal, false)
	if err != nil {
		return aiServiceRuntime{}, fmt.Errorf("init image chat AI model: %w", err)
	}

	multimodalLLM, multimodalModel, err := newOpenAIModel(cfg.Multimodal, true)
	if err != nil {
		return aiServiceRuntime{}, fmt.Errorf("init multimodal AI model: %w", err)
	}

	multimodalHTTPClient, err := newAIHTTPClient(cfg.Multimodal, false)
	if err != nil {
		return aiServiceRuntime{}, fmt.Errorf("init direct multimodal AI client: %w", err)
	}

	return aiServiceRuntime{
		chatLLM:              chatLLM,
		chatModel:            chatModel,
		imageChatLLM:         imageChatLLM,
		imageChatModel:       imageChatModel,
		multimodalLLM:        multimodalLLM,
		multimodalModel:      multimodalModel,
		multimodalConfig:     cfg.Multimodal,
		multimodalHTTPClient: multimodalHTTPClient,
	}, nil
}

func (s *AiService) applyRuntime(runtime aiServiceRuntime) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chatLLM = runtime.chatLLM
	s.chatModel = runtime.chatModel
	s.imageChatLLM = runtime.imageChatLLM
	s.imageChatModel = runtime.imageChatModel
	s.multimodalLLM = runtime.multimodalLLM
	s.multimodalModel = runtime.multimodalModel
	s.multimodalConfig = runtime.multimodalConfig
	s.multimodalHTTPClient = runtime.multimodalHTTPClient
}

func (s *AiService) chatRuntime() (llms.Model, string) {
	if s == nil {
		return nil, ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.chatLLM, s.chatModel
}

func (s *AiService) imageChatRuntime() (llms.Model, string) {
	if s == nil {
		return nil, ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.imageChatLLM, s.imageChatModel
}

func (s *AiService) multimodalRuntime() (llms.Model, string, config.AIProviderConfig, *http.Client) {
	if s == nil {
		return nil, "", config.AIProviderConfig{}, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.multimodalLLM, s.multimodalModel, s.multimodalConfig, s.multimodalHTTPClient
}

func newOpenAIModel(cfg config.AIProviderConfig, structuredOutput bool) (llms.Model, string, error) {
	modelName := firstNonEmpty(
		cfg.Model,
		"gpt-4o-mini",
	)

	httpClient, err := newAIHTTPClient(cfg, structuredOutput)
	if err != nil {
		return nil, "", err
	}
	opts := []openai.Option{openai.WithModel(modelName), openai.WithHTTPClient(httpClient)}
	if token := strings.TrimSpace(cfg.APIKey); token != "" {
		opts = append(opts, openai.WithToken(token))
	}
	if baseURL := strings.TrimSpace(cfg.BaseURL); baseURL != "" {
		opts = append(opts, openai.WithBaseURL(baseURL))
	}

	llm, err := openai.New(opts...)
	if err != nil {
		return nil, "", err
	}
	return llm, modelName, nil
}

func newAIHTTPClient(cfg config.AIProviderConfig, structuredOutput bool) (*http.Client, error) {
	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, errors.New("默认 HTTP 传输配置不可用")
	}
	transport := defaultTransport.Clone()
	proxyURL, err := parseAIProxyURL(cfg.ProxyURL)
	if err != nil {
		return nil, err
	}
	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	return &http.Client{
		Timeout: 5 * time.Minute,
		Transport: &aiRequestTransport{
			base:                transport,
			disableThinking:     structuredOutput && shouldDisableThinking(cfg),
			forceJSONObjectMode: structuredOutput && shouldForceJSONObjectMode(cfg),
		},
	}, nil
}

func parseAIProxyURL(value string) (*url.URL, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || parsed.Hostname() == "" {
		return nil, errors.New("请填写有效的网络代理地址")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, errors.New("网络代理仅支持 http、https、socks5 或 socks5h")
	}
	if parsed.User != nil {
		return nil, errors.New("网络代理地址不能包含用户名或密码")
	}
	if (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("网络代理地址不能包含路径、查询参数或片段")
	}
	return parsed, nil
}

func shouldDisableThinking(cfg config.AIProviderConfig) bool {
	baseURL := strings.ToLower(cfg.BaseURL)
	modelName := strings.ToLower(cfg.Model)
	return strings.Contains(baseURL, "siliconflow") &&
		strings.Contains(modelName, "qwen3") &&
		!strings.Contains(modelName, "instruct") &&
		!strings.Contains(modelName, "thinking")
}

func shouldForceJSONObjectMode(cfg config.AIProviderConfig) bool {
	return strings.Contains(strings.ToLower(cfg.BaseURL), "siliconflow") &&
		strings.Contains(strings.ToLower(cfg.Model), "qwen3")
}

type aiRequestTransport struct {
	base                http.RoundTripper
	disableThinking     bool
	forceJSONObjectMode bool
}

func (t *aiRequestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	if (!t.disableThinking && !t.forceJSONObjectMode) || req.Body == nil || req.Method == http.MethodGet {
		return base.RoundTrip(req)
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	_ = req.Body.Close()
	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		req.Body = io.NopCloser(bytes.NewReader(body))
		return base.RoundTrip(req)
	}
	if t.disableThinking {
		payload["enable_thinking"] = false
	}
	if t.forceJSONObjectMode {
		payload["response_format"] = map[string]interface{}{"type": "json_object"}
	}
	updatedBody, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	cloned := req.Clone(req.Context())
	cloned.Body = io.NopCloser(bytes.NewReader(updatedBody))
	cloned.ContentLength = int64(len(updatedBody))
	cloned.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(updatedBody)), nil
	}
	return base.RoundTrip(cloned)
}

func (s *AiService) Chat(ctx context.Context, userID int64, req dto.AiChatRequest) (*dto.AiChatResponse, error) {
	return s.chat(ctx, userID, req, nil)
}

func (s *AiService) ChatStream(
	ctx context.Context,
	userID int64,
	req dto.AiChatRequest,
	onDelta func(context.Context, string) error,
) (*dto.AiChatResponse, error) {
	if onDelta == nil {
		return nil, errors.New("流式回调不能为空")
	}
	return s.chat(ctx, userID, req, onDelta)
}

func (s *AiService) chat(
	ctx context.Context,
	userID int64,
	req dto.AiChatRequest,
	onDelta func(context.Context, string) error,
) (*dto.AiChatResponse, error) {
	chatLLM, chatModel := s.chatRuntime()
	if chatLLM == nil {
		return nil, errors.New("AI 服务未初始化")
	}
	message := strings.TrimSpace(req.Message)
	imageURL := strings.TrimSpace(req.ImageURL)
	if message == "" && imageURL == "" {
		return nil, errors.New("请输入问题或上传图片")
	}
	if message == "" {
		message = "请分析这张图片，并清楚回答其中的问题。"
	}

	scope, session, err := s.resolveChatTarget(userID, req, time.Now())
	if err != nil {
		return nil, err
	}

	history, err := loadRecentChatMessages(session.ID, aiChatMemoryMessageLimit)
	if err != nil {
		return nil, err
	}
	useImageModel := imageURL != "" || chatHistoryHasImages(history)
	if useImageModel {
		imageChatLLM, imageChatModel := s.imageChatRuntime()
		if imageChatLLM == nil {
			return nil, errors.New("图片聊天 AI 服务未初始化")
		}
		chatLLM, chatModel = imageChatLLM, imageChatModel
	}
	messages := buildChatMemoryMessages(scope, history, req.Context, message, useImageModel, imageURL)
	callOptions := []llms.CallOption{llms.WithModel(chatModel)}
	var streamed strings.Builder
	if onDelta != nil {
		callOptions = append(callOptions, llms.WithStreamingFunc(func(streamCtx context.Context, chunk []byte) error {
			delta := string(chunk)
			if delta == "" {
				return nil
			}
			streamed.WriteString(delta)
			return onDelta(streamCtx, delta)
		}))
	}
	result, err := chatLLM.GenerateContent(ctx, messages, callOptions...)
	if err != nil {
		return nil, err
	}
	if result == nil || len(result.Choices) == 0 || result.Choices[0] == nil {
		if streamed.Len() == 0 {
			return nil, errors.New("AI 未返回有效内容")
		}
	}
	completion := strings.TrimSpace(streamed.String())
	if result != nil && len(result.Choices) > 0 && result.Choices[0] != nil {
		completion = strings.TrimSpace(result.Choices[0].Content)
	}
	if completion == "" {
		completion = strings.TrimSpace(streamed.String())
	}
	if completion == "" {
		return nil, errors.New("AI 未返回有效内容")
	}

	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		userMessage := model.AiChatMessage{
			SessionID: session.ID,
			RoleType:  model.RoleUser,
			Content:   message,
			ImageURL:  imageURL,
		}
		if err := tx.Create(&userMessage).Error; err != nil {
			return err
		}
		assistantMessage := model.AiChatMessage{
			SessionID: session.ID,
			RoleType:  model.RoleAssistant,
			Content:   completion,
		}
		if err := tx.Create(&assistantMessage).Error; err != nil {
			return err
		}
		return tx.Model(&session).Update("updated_at", assistantMessage.CreatedAt).Error
	})
	if err != nil {
		return nil, err
	}

	return &dto.AiChatResponse{
		SessionID: session.ID,
		Title:     session.Title,
		ScopeType: scope.ScopeType,
		ScopeKey:  scope.ScopeKey,
		Reply:     completion,
	}, nil
}

func (s *AiService) resolveChatScope(userID int64, contextBankID *int64, now time.Time) (aiChatScope, error) {
	if contextBankID != nil {
		if *contextBankID <= 0 {
			return aiChatScope{}, errors.New("题库参数错误")
		}
		bank, err := DefaultBankService.ensureBankReadable(userID, *contextBankID)
		if err != nil {
			return aiChatScope{}, err
		}
		return buildBankChatScope(bank.ID, bank.Name), nil
	}
	return buildDailyChatScope(now), nil
}

func (s *AiService) resolveChatTarget(
	userID int64,
	req dto.AiChatRequest,
	now time.Time,
) (aiChatScope, *model.AiChatSession, error) {
	if req.SessionID != nil {
		if *req.SessionID <= 0 {
			return aiChatScope{}, nil, errors.New("会话参数错误")
		}
		if _, err := s.resolveChatScope(userID, req.ContextBankID, now); err != nil {
			return aiChatScope{}, nil, err
		}
		var session model.AiChatSession
		if err := repository.DB.Where(
			"id = ? AND user_id = ?",
			*req.SessionID,
			userID,
		).First(&session).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return aiChatScope{}, nil, errors.New("会话不存在或已失效")
			}
			return aiChatScope{}, nil, err
		}
		if !chatSessionMatchesContext(session, req.ContextBankID) {
			return aiChatScope{}, nil, errors.New("该会话不属于当前 AI 助教入口")
		}
		scope := aiChatScope{
			ScopeType:     session.ScopeType,
			ScopeKey:      chatScopeKey(session.ScopeKey),
			Title:         session.Title,
			ContextBankID: session.ContextBankID,
		}
		return scope, &session, nil
	}

	scope, err := s.resolveChatScope(userID, req.ContextBankID, now)
	if err != nil {
		return aiChatScope{}, nil, err
	}
	session, err := findOrCreateScopedChatSession(userID, scope)
	if err != nil {
		return aiChatScope{}, nil, err
	}
	return scope, session, nil
}

func chatSessionMatchesContext(session model.AiChatSession, contextBankID *int64) bool {
	if contextBankID == nil {
		return session.ContextBankID == nil && session.ScopeType != aiChatScopeBank
	}
	return session.ContextBankID != nil && *session.ContextBankID == *contextBankID && session.ScopeType != aiChatScopeDaily
}

func buildBankChatScope(bankID int64, bankName string) aiChatScope {
	name := strings.TrimSpace(bankName)
	if name == "" {
		name = "当前题库"
	}
	return aiChatScope{
		ScopeType:     aiChatScopeBank,
		ScopeKey:      fmt.Sprintf("bank:%d", bankID),
		Title:         name + " · 刷题问答",
		ContextBankID: &bankID,
	}
}

func buildDailyChatScope(now time.Time) aiChatScope {
	day := now.In(aiChatLocation).Format("2006-01-02")
	return aiChatScope{
		ScopeType: aiChatScopeDaily,
		ScopeKey:  "daily:" + day,
		Title:     "AI 助教 · " + day,
	}
}

func findOrCreateScopedChatSession(userID int64, scope aiChatScope) (*model.AiChatSession, error) {
	var session model.AiChatSession
	query := repository.DB.Where(
		"user_id = ? AND scope_type = ? AND scope_key = ?",
		userID,
		scope.ScopeType,
		scope.ScopeKey,
	)
	if err := query.First(&session).Error; err == nil {
		return &session, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	scopeKey := scope.ScopeKey
	session = model.AiChatSession{
		UserID:        userID,
		Title:         scope.Title,
		ContextBankID: scope.ContextBankID,
		ScopeType:     scope.ScopeType,
		ScopeKey:      &scopeKey,
	}
	if err := repository.DB.Create(&session).Error; err == nil {
		return &session, nil
	} else if retryErr := query.First(&session).Error; retryErr != nil {
		return nil, err
	}
	return &session, nil
}

func loadRecentChatMessages(sessionID int64, limit int) ([]model.AiChatMessage, error) {
	var messages []model.AiChatMessage
	if err := repository.DB.
		Where("session_id = ?", sessionID).
		Order("id desc").
		Limit(limit).
		Find(&messages).Error; err != nil {
		return nil, err
	}
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return messages, nil
}

func buildChatMemoryMessages(
	scope aiChatScope,
	history []model.AiChatMessage,
	currentContext string,
	currentMessage string,
	includeImages bool,
	currentImageURL string,
) []llms.MessageContent {
	scopeDescription := "今天站内的独立会话"
	if scope.ScopeType == aiChatScopeBank {
		scopeDescription = "题库“" + strings.TrimSuffix(scope.Title, " · 刷题问答") + "”的刷题会话"
	}
	messages := []llms.MessageContent{llms.TextParts(
		schema.ChatMessageTypeSystem,
		"你是 Bigo 学习平台的 AI 助教。请使用中文清晰、准确地回答，并结合本会话已有对话保持上下文连贯。当前是"+scopeDescription+"。不要声称看到了未提供的信息。",
	)}
	for _, item := range history {
		role, ok := chatMessageRole(item.RoleType)
		if !ok {
			continue
		}
		content := truncateChatMemoryText(item.Content)
		if includeImages && isSupportedAIImageURL(item.ImageURL) {
			messages = append(messages, llms.MessageContent{
				Role:  role,
				Parts: []llms.ContentPart{llms.TextContent{Text: content}, llms.ImageURLPart(item.ImageURL)},
			})
			continue
		}
		messages = append(messages, llms.TextParts(role, content))
	}

	userPrompt := strings.TrimSpace(currentMessage)
	if contextText := strings.TrimSpace(currentContext); contextText != "" {
		userPrompt = "【当前题目上下文】\n" + truncateChatMemoryText(contextText) + "\n\n【用户问题】\n" + userPrompt
	}
	if userPrompt == "" {
		userPrompt = "请分析这张图片，并清楚回答其中的问题。"
	}
	currentParts := []llms.ContentPart{llms.TextContent{Text: truncateChatMemoryText(userPrompt)}}
	if includeImages && isSupportedAIImageURL(currentImageURL) {
		currentParts = append(currentParts, llms.ImageURLPart(strings.TrimSpace(currentImageURL)))
	}
	messages = append(messages, llms.MessageContent{
		Role:  schema.ChatMessageTypeHuman,
		Parts: currentParts,
	})
	return messages
}

func chatHistoryHasImages(history []model.AiChatMessage) bool {
	for _, item := range history {
		if isSupportedAIImageURL(item.ImageURL) {
			return true
		}
	}
	return false
}

func chatMessageRole(role model.ChatRoleEnum) (schema.ChatMessageType, bool) {
	switch role {
	case model.RoleSystem:
		return schema.ChatMessageTypeSystem, true
	case model.RoleUser:
		return schema.ChatMessageTypeHuman, true
	case model.RoleAssistant:
		return schema.ChatMessageTypeAI, true
	default:
		return "", false
	}
}

func truncateChatMemoryText(value string) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= aiChatMemoryMessageMaxRunes {
		return string(runes)
	}
	return string(runes[:aiChatMemoryMessageMaxRunes]) + "…"
}

func (s *AiService) GenerateQuestionExplanation(ctx context.Context, prompt string) (string, error) {
	chatLLM, chatModel := s.chatRuntime()
	if chatLLM == nil {
		return "", errors.New("AI 服务未初始化")
	}
	return llms.GenerateFromSinglePrompt(ctx, chatLLM, prompt, llms.WithModel(chatModel))
}

func (s *AiService) GenerateMissingAnswers(
	ctx context.Context,
	questions []aiAnswerQuestion,
) ([]aiAnswerSuggestion, []string, error) {
	multimodalLLM, _, _, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return nil, nil, errors.New("AI 服务未初始化")
	}

	suggestions := make([]aiAnswerSuggestion, 0, len(questions))
	failures := make([]string, 0)
	for _, batch := range buildAIAnswerBatches(questions) {
		if err := ctx.Err(); err != nil {
			return suggestions, failures, err
		}

		batchSuggestions, err := s.generateMissingAnswerBatch(ctx, batch)
		if err != nil {
			for _, question := range batch.Questions {
				failures = append(failures, fmt.Sprintf("题目 %d：%s", question.ID, err.Error()))
			}
			continue
		}

		byID := make(map[int64]aiAnswerSuggestion, len(batchSuggestions))
		for _, suggestion := range batchSuggestions {
			byID[suggestion.QuestionID] = suggestion
		}
		for _, question := range batch.Questions {
			suggestion, ok := byID[question.ID]
			if !ok {
				failures = append(failures, fmt.Sprintf("题目 %d：AI 未返回答案", question.ID))
				continue
			}
			answer, err := normalizeGeneratedAnswer(question, suggestion.Answer)
			if err != nil {
				failures = append(failures, fmt.Sprintf("题目 %d：%s", question.ID, err.Error()))
				continue
			}
			suggestion.Answer = answer
			suggestions = append(suggestions, suggestion)
		}
	}
	return suggestions, failures, nil
}

func (s *AiService) generateMissingAnswerBatch(
	ctx context.Context,
	batch aiAnswerBatch,
) ([]aiAnswerSuggestion, error) {
	multimodalLLM, multimodalModel, multimodalConfig, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return nil, errors.New("AI 服务未初始化")
	}
	if shouldForceJSONObjectMode(multimodalConfig) {
		return s.generateMissingAnswerBatchDirect(ctx, batch)
	}

	parts := []llms.ContentPart{llms.TextPart(buildMissingAnswerPrompt(batch.Questions))}
	if batch.HasImages && len(batch.Questions) == 1 {
		parts = append(parts, markdownImageParts(batch.Questions[0].Title, aiAnswerMaxImagesPerQuestion)...)
	}

	response, err := multimodalLLM.GenerateContent(
		ctx,
		[]llms.MessageContent{
			{
				Role: schema.ChatMessageTypeSystem,
				Parts: []llms.ContentPart{
					llms.TextPart("你是严谨的题库答案生成助手。只返回合法 JSON，不输出 Markdown 代码块。"),
				},
			},
			{Role: schema.ChatMessageTypeHuman, Parts: parts},
		},
		llms.WithModel(multimodalModel),
		llms.WithTemperature(0),
		llms.WithMaxTokens(answerBatchMaxTokens(batch)),
	)
	if err != nil {
		return nil, err
	}
	if len(response.Choices) == 0 {
		return nil, errors.New("AI 未返回答案")
	}

	payload, err := parseAIAnswerPayload(response.Choices[0].Content)
	if err != nil {
		return nil, fmt.Errorf("AI 答案格式错误: %w", err)
	}
	return payload.Answers, nil
}

type directChatMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type directChatRequest struct {
	Model          string              `json:"model"`
	Messages       []directChatMessage `json:"messages"`
	Temperature    float64             `json:"temperature"`
	MaxTokens      int                 `json:"max_tokens"`
	ResponseFormat map[string]string   `json:"response_format"`
}

type directChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

func (s *AiService) generateMissingAnswerBatchDirect(
	ctx context.Context,
	batch aiAnswerBatch,
) ([]aiAnswerSuggestion, error) {
	_, multimodalModel, multimodalConfig, multimodalHTTPClient := s.multimodalRuntime()
	prompt := buildMissingAnswerPrompt(batch.Questions)
	var userContent interface{} = prompt
	if batch.HasImages && len(batch.Questions) == 1 {
		parts := []map[string]interface{}{{"type": "text", "text": prompt}}
		for _, imageURL := range markdownImageURLs(batch.Questions[0].Title, aiAnswerMaxImagesPerQuestion) {
			parts = append(parts, map[string]interface{}{
				"type":      "image_url",
				"image_url": map[string]string{"url": imageURL},
			})
		}
		userContent = parts
	}

	payload := directChatRequest{
		Model: multimodalModel,
		Messages: []directChatMessage{
			{Role: "system", Content: "你是严谨的题库答案生成助手。只返回合法 JSON，不输出 Markdown 代码块。"},
			{Role: "user", Content: userContent},
		},
		Temperature:    0,
		MaxTokens:      answerBatchMaxTokens(batch),
		ResponseFormat: map[string]string{"type": "json_object"},
	}
	requestBody, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(strings.TrimSpace(multimodalConfig.BaseURL), "/") + "/chat/completions"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if apiKey := strings.TrimSpace(multimodalConfig.APIKey); apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+apiKey)
	}
	client := multimodalHTTPClient
	if client == nil {
		client, err = newAIHTTPClient(multimodalConfig, false)
		if err != nil {
			return nil, err
		}
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return nil, fmt.Errorf("API returned unexpected status code: %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}

	var decoded directChatResponse
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		return nil, err
	}
	if len(decoded.Choices) == 0 {
		return nil, errors.New("AI 未返回答案")
	}
	content := decoded.Choices[0].Message.Content
	parsed, err := parseAIAnswerPayload(content)
	if err != nil {
		return nil, fmt.Errorf(
			"AI 答案格式错误（finish_reason=%s，字符数=%d）: %w",
			decoded.Choices[0].FinishReason,
			len([]rune(content)),
			err,
		)
	}
	return parsed.Answers, nil
}

func (s *AiService) History(userID int64, page, limit int, contextBankID *int64) (*dto.AiChatHistoryVO, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	var sessions []model.AiChatSession
	var total int64
	since := time.Now().Add(-7 * 24 * time.Hour)
	if _, err := s.resolveChatScope(userID, contextBankID, time.Now()); err != nil {
		return nil, err
	}

	if err := filterChatHistoryByContext(
		repository.DB.Model(&model.AiChatSession{}).
			Where("user_id = ? AND updated_at >= ?", userID, since),
		contextBankID,
	).
		Count(&total).Error; err != nil {
		return nil, err
	}
	if err := filterChatHistoryByContext(
		repository.DB.Where("user_id = ? AND updated_at >= ?", userID, since),
		contextBankID,
	).
		Order("updated_at desc").
		Offset(offset).
		Limit(limit).
		Find(&sessions).Error; err != nil {
		return nil, err
	}

	sessionVOs := make([]dto.AiChatSessionVO, 0, len(sessions))
	for _, sess := range sessions {
		sessionVO, err := buildChatSessionVO(sess)
		if err != nil {
			return nil, err
		}
		sessionVOs = append(sessionVOs, *sessionVO)
	}

	return &dto.AiChatHistoryVO{
		Sessions: sessionVOs,
		Total:    total,
	}, nil
}

func filterChatHistoryByContext(query *gorm.DB, contextBankID *int64) *gorm.DB {
	if contextBankID == nil {
		return query.Where("context_bank_id IS NULL")
	}
	return query.Where("context_bank_id = ?", *contextBankID)
}

func (s *AiService) CurrentSession(userID int64, contextBankID *int64) (*dto.AiChatSessionVO, error) {
	scope, err := s.resolveChatScope(userID, contextBankID, time.Now())
	if err != nil {
		return nil, err
	}

	var session model.AiChatSession
	if err := repository.DB.Where(
		"user_id = ? AND scope_type = ? AND scope_key = ?",
		userID,
		scope.ScopeType,
		scope.ScopeKey,
	).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return buildChatSessionVO(session)
}

func buildChatSessionVO(session model.AiChatSession) (*dto.AiChatSessionVO, error) {
	var messages []model.AiChatMessage
	if err := repository.DB.
		Where("session_id = ?", session.ID).
		Order("created_at asc, id asc").
		Find(&messages).Error; err != nil {
		return nil, err
	}

	messageVOs := make([]dto.AiChatMessageVO, 0, len(messages))
	for _, message := range messages {
		messageVOs = append(messageVOs, dto.AiChatMessageVO{
			ID:        message.ID,
			Role:      clientChatRole(message.RoleType),
			Content:   message.Content,
			ImageURL:  message.ImageURL,
			CreatedAt: message.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &dto.AiChatSessionVO{
		SessionID:     session.ID,
		Title:         session.Title,
		ScopeType:     session.ScopeType,
		ScopeKey:      chatScopeKey(session.ScopeKey),
		ContextBankID: session.ContextBankID,
		Messages:      messageVOs,
		UpdatedAt:     session.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func chatScopeKey(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func clientChatRole(role model.ChatRoleEnum) string {
	switch role {
	case model.RoleUser:
		return "user"
	case model.RoleAssistant:
		return "assistant"
	case model.RoleSystem:
		return "system"
	default:
		return strings.ToLower(strings.TrimSpace(string(role)))
	}
}

func (s *AiService) GradeOpenQuestion(
	ctx context.Context,
	questionMarkdown string,
	referenceAnswer string,
	analysis string,
	userAnswer string,
) (int, bool, string, error) {
	multimodalLLM, multimodalModel, _, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return 0, false, "", errors.New("AI 服务未初始化")
	}

	parts := []llms.ContentPart{
		llms.TextPart(buildOpenQuestionGradePrompt(questionMarkdown, referenceAnswer, analysis, userAnswer)),
	}
	parts = append(parts, markdownImageParts(questionMarkdown, 8)...)
	parts = append(parts, markdownImageParts(userAnswer, 8)...)

	response, err := multimodalLLM.GenerateContent(
		ctx,
		[]llms.MessageContent{
			{
				Role: schema.ChatMessageTypeSystem,
				Parts: []llms.ContentPart{
					llms.TextPart("你是严格但公允的开放题阅卷员。只返回合法 JSON，不输出 Markdown。"),
				},
			},
			{
				Role:  schema.ChatMessageTypeHuman,
				Parts: parts,
			},
		},
		llms.WithModel(multimodalModel),
		llms.WithTemperature(0),
		llms.WithMaxTokens(1024),
	)
	if err != nil {
		return 0, false, "", err
	}
	if len(response.Choices) == 0 {
		return 0, false, "", errors.New("AI 未返回判分结果")
	}

	payload, err := parseOpenQuestionGradePayload(response.Choices[0].Content)
	if err != nil {
		return 0, false, "", err
	}

	score := payload.Score
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	correct := openQuestionScoreIsCorrect(score)
	feedback := strings.TrimSpace(payload.Feedback)
	if !correct {
		feedback = fmt.Sprintf("得分低于 %d 分，按错题处理。%s", aiOpenQuestionPassingScore, feedback)
	}
	return score, correct, feedback, nil
}

func openQuestionScoreIsCorrect(score int) bool {
	return score >= aiOpenQuestionPassingScore
}

func (s *AiService) GradePaperImages(
	ctx context.Context,
	questions []aiPaperQuestion,
	answerImages []aiImportFilePart,
	enhancedAnswerImages []aiImportFilePart,
) (aiPaperGradePayload, error) {
	multimodalLLM, _, _, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return aiPaperGradePayload{}, errors.New("AI 服务未初始化")
	}
	if len(questions) == 0 {
		return aiPaperGradePayload{}, errors.New("试卷中没有可阅卷题目")
	}
	if len(answerImages) == 0 {
		return aiPaperGradePayload{}, errors.New("请至少上传一张答卷图片")
	}

	combined := aiPaperGradePayload{Items: make([]aiPaperGradeItem, 0, len(questions))}
	summaries := make([]string, 0)
	for start := 0; start < len(questions); start += aiPaperGradeQuestionsPerBatch {
		end := minInt(start+aiPaperGradeQuestionsPerBatch, len(questions))
		payload, err := s.gradePaperImageBatch(ctx, questions[start:end], answerImages, enhancedAnswerImages)
		if err != nil {
			return aiPaperGradePayload{}, fmt.Errorf("第 %d-%d 题 AI 阅卷失败: %w", start+1, end, err)
		}
		combined.Items = append(combined.Items, payload.Items...)
		if summary := strings.TrimSpace(payload.Summary); summary != "" {
			summaries = append(summaries, summary)
		}
	}
	combined.Summary = strings.Join(summaries, "；")
	return combined, nil
}

func (s *AiService) gradePaperImageBatch(
	ctx context.Context,
	questions []aiPaperQuestion,
	answerImages []aiImportFilePart,
	enhancedAnswerImages []aiImportFilePart,
) (aiPaperGradePayload, error) {
	optimizedImages := selectPaperGradeAnswerImages(answerImages, enhancedAnswerImages)
	payload, err := s.gradePaperImageAttempt(
		ctx,
		questions,
		optimizedImages,
		"学生答卷图像（按上传顺序排列；系统优先提供扫描增强图，增强不可用时使用原图）",
	)
	if err == nil {
		return payload, nil
	}
	if ctx.Err() != nil {
		return aiPaperGradePayload{}, ctx.Err()
	}

	log.Printf("paper grade optimized-image attempt failed, retrying with originals: %v", err)
	retryPayload, retryErr := s.gradePaperImageAttempt(
		ctx,
		questions,
		answerImages,
		"学生答卷原图（扫描增强识别失败后的重试，按上传顺序排列）",
	)
	if retryErr != nil {
		return aiPaperGradePayload{}, fmt.Errorf("AI 阅卷连续两次失败（首次: %v；原图重试: %w）", err, retryErr)
	}
	return retryPayload, nil
}

func selectPaperGradeAnswerImages(
	answerImages []aiImportFilePart,
	enhancedAnswerImages []aiImportFilePart,
) []aiImportFilePart {
	selected := make([]aiImportFilePart, 0, len(answerImages))
	for index, original := range answerImages {
		if index < len(enhancedAnswerImages) && enhancedAnswerImages[index].DataURL != "" {
			selected = append(selected, enhancedAnswerImages[index])
			continue
		}
		selected = append(selected, original)
	}
	return selected
}

func (s *AiService) gradePaperImageAttempt(
	ctx context.Context,
	questions []aiPaperQuestion,
	answerImages []aiImportFilePart,
	answerImageLabel string,
) (aiPaperGradePayload, error) {
	multimodalLLM, multimodalModel, _, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return aiPaperGradePayload{}, errors.New("AI 服务未初始化")
	}
	parts := []llms.ContentPart{llms.TextPart(buildPaperGradePrompt(questions))}
	parts = append(parts, buildImportContentParts(answerImageLabel, answerImages)...)
	questionImageCount := 0
	for _, question := range questions {
		if questionImageCount >= aiPaperGradeQuestionImages {
			break
		}
		questionImageMarkdown := question.Title + "\n" + question.ReferenceAnswer + "\n" + question.Analysis
		for _, subQuestion := range question.SubQuestions {
			questionImageMarkdown += "\n" + subQuestion.Title + "\n" + subQuestion.Answer + "\n" + subQuestion.Analysis
		}
		questionImages := markdownImageParts(
			questionImageMarkdown,
			minInt(4, aiPaperGradeQuestionImages-questionImageCount),
		)
		if len(questionImages) == 0 {
			continue
		}
		parts = append(parts, llms.TextPart(fmt.Sprintf("\n[第 %d 题题目或参考答案图片]\n", question.Index)))
		parts = append(parts, questionImages...)
		questionImageCount += len(questionImages)
	}

	attemptContext, cancel := context.WithTimeout(ctx, aiPaperGradeAttemptTimeout)
	defer cancel()
	response, err := multimodalLLM.GenerateContent(
		attemptContext,
		[]llms.MessageContent{
			{
				Role: schema.ChatMessageTypeSystem,
				Parts: []llms.ContentPart{
					llms.TextPart("你是严格、公允的中文试卷阅卷员，负责识别手写答卷并按给定标准判分。只返回合法 JSON，不输出 Markdown。"),
				},
			},
			{
				Role:  schema.ChatMessageTypeHuman,
				Parts: parts,
			},
		},
		llms.WithModel(multimodalModel),
		llms.WithTemperature(0),
		llms.WithMaxTokens(aiPaperGradeMaxTokens),
	)
	if err != nil {
		return aiPaperGradePayload{}, err
	}
	if len(response.Choices) == 0 {
		return aiPaperGradePayload{}, errors.New("AI 未返回阅卷结果")
	}
	return parsePaperGradePayload(response.Choices[0].Content)
}

func (s *AiService) ParseQuestionImport(
	ctx context.Context,
	questionParts []aiImportFilePart,
	answerParts []aiImportFilePart,
	fileWarnings []string,
) (*dto.AIQuestionParseResultVO, error) {
	multimodalLLM, _, _, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return nil, errors.New("AI 服务未初始化")
	}

	batches := buildQuestionImportBatches(questionParts, answerParts)
	if len(batches) > 1 {
		return s.parseQuestionImportBatches(ctx, batches, fileWarnings)
	}

	payload, raw, err := s.parseQuestionImportBatch(ctx, questionParts, answerParts)
	if err != nil {
		return nil, err
	}

	return buildAIQuestionParseResult(payload.Questions, raw, append(fileWarnings, payload.Warnings...)), nil
}

func (s *AiService) ParseWrongBookQuestions(
	ctx context.Context,
	message string,
	imageParts []aiImportFilePart,
	history []model.WrongBookAIMessage,
) ([]dto.AIQuestionDraftVO, error) {
	multimodalLLM, multimodalModel, _, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return nil, errors.New("AI 服务未初始化")
	}

	messages := []llms.MessageContent{llms.TextParts(
		schema.ChatMessageTypeSystem,
		`你是 Bigo 的错题录入助手。请只根据用户本次发送的文字和题图提取需要收录的题目；历史对话仅用于理解用户的补充说明，不得重复提取历史题目。
必须返回 JSON 对象：{"questions":[{"title":"题干 Markdown","type":"single|multi|judge|blank|open","chapter":"章节，可空","options":["A. ..."],"answer":"答案，可空","analysis":"解析，可空","subQuestions":[],"useOriginalImage":false,"imageRegions":[{"imageIndex":0,"x":0,"y":0,"width":1000,"height":1000}]}],"warnings":[]}。questions 数组中的每一项必须是 JSON 对象，禁止返回字符串。
OCR 文本是最高优先级：必须先尽最大可能把题干、公式、表格和全部选项完整转写为 Markdown/LaTeX，useOriginalImage 默认且优先为 false。复杂公式能够用 LaTeX 表达时不得因为排版复杂而改用图片；表格能够用 Markdown/HTML 表格表达时也不得改用图片。LaTeX 必须使用 $...$、$$...$$、\\(...\\) 或 \\[...\\] 定界。
只有两种情况允许 useOriginalImage=true：一是关键文字或公式确实模糊到无法可靠辨认，导致题目不完整；二是题目本身依赖无法用文本完整表达的图形信息，例如拓扑图、电路图、流程图、波形图或示意图。轻微不确定应继续转写并写入 warnings，不能直接整题退化为图片。
useOriginalImage=true 时必须返回 imageRegions，只框选该题所需的题干、选项和图形区域，不得把同页其他题目包含进去。imageIndex 是本次上传题图从 0 开始的编号；x、y、width、height 是相对图片宽高的 0-1000 整数坐标，并应保留少量边距。若一道题跨图，可返回多个区域；整张图只有这一道题时才允许使用 0,0,1000,1000。
图片中有多道题时全部提取；看不清的内容应在 warnings 说明，不得臆造。即使用户只描述了一道错题，也要整理为一条 question。不要输出 JSON 之外的文字。`,
	)}
	for _, historyMessage := range history {
		role := schema.ChatMessageTypeHuman
		if strings.EqualFold(historyMessage.RoleType, "assistant") {
			role = schema.ChatMessageTypeAI
		}
		messages = append(messages, llms.TextParts(role, truncateChatMemoryText(historyMessage.Content)))
	}

	currentParts := []llms.ContentPart{llms.TextPart("本次用户说明：\n" + strings.TrimSpace(message))}
	for index, part := range imageParts {
		if part.DataURL != "" {
			currentParts = append(currentParts, llms.TextPart(fmt.Sprintf("下面是题图 imageIndex=%d：", index)))
			currentParts = append(currentParts, llms.ImageURLPart(part.DataURL))
		}
	}
	messages = append(messages, llms.MessageContent{Role: schema.ChatMessageTypeHuman, Parts: currentParts})
	response, err := multimodalLLM.GenerateContent(
		ctx,
		messages,
		llms.WithModel(multimodalModel),
		llms.WithTemperature(0),
		llms.WithMaxTokens(6000),
	)
	if err != nil {
		return nil, err
	}
	if response == nil || len(response.Choices) == 0 || response.Choices[0] == nil {
		return nil, errors.New("AI 未返回错题识别结果")
	}
	payload, err := parseAIQuestionPayload(response.Choices[0].Content)
	if err != nil {
		payload, err = retryWrongBookQuestionPayload(
			ctx,
			multimodalLLM,
			multimodalModel,
			messages,
			response.Choices[0].Content,
		)
		if err != nil {
			return nil, fmt.Errorf("AI 错题格式错误，自动修复后仍无法解析: %w", err)
		}
	}
	questions := normalizeAIQuestionDrafts(payload.Questions)
	if len(questions) == 0 {
		return nil, errors.New("没有识别到可以收录的题目，请补充题干或上传更清晰的题图")
	}
	return questions, nil
}

func retryWrongBookQuestionPayload(
	ctx context.Context,
	model llms.Model,
	modelName string,
	baseMessages []llms.MessageContent,
	invalidOutput string,
) (aiQuestionParsePayload, error) {
	messages := append([]llms.MessageContent(nil), baseMessages...)
	if output := strings.TrimSpace(invalidOutput); output != "" {
		messages = append(messages, llms.TextParts(
			schema.ChatMessageTypeAI,
			truncateRunes(output, 12000),
		))
	}
	messages = append(messages, llms.TextParts(
		schema.ChatMessageTypeHuman,
		"上一条结果不是合法 JSON。请保留已经识别出的题目内容，只修正 JSON 结构并重新完整输出。所有对象字段名和字符串必须使用双引号，禁止尾随逗号、注释、Markdown 代码块或额外说明。顶层必须是包含 questions 和 warnings 的 JSON 对象。",
	))

	response, err := model.GenerateContent(
		ctx,
		messages,
		llms.WithModel(modelName),
		llms.WithTemperature(0),
		llms.WithMaxTokens(6000),
	)
	if err != nil {
		return aiQuestionParsePayload{}, err
	}
	if response == nil || len(response.Choices) == 0 || response.Choices[0] == nil {
		return aiQuestionParsePayload{}, errors.New("AI 自动修复未返回结果")
	}
	return parseAIQuestionPayload(response.Choices[0].Content)
}

func (s *AiService) parseQuestionImportBatches(
	ctx context.Context,
	batches []aiQuestionImportBatch,
	fileWarnings []string,
) (*dto.AIQuestionParseResultVO, error) {
	results := s.parseQuestionImportBatchesConcurrently(ctx, batches)

	allQuestions := make([]dto.AIQuestionDraftVO, 0)
	warnings := append([]string{}, fileWarnings...)
	warnings = append(warnings, "上传材料较多，已按上传顺序分批并带相邻页上下文解析；请重点核对跨页题目、选项和答案是否完整。")
	rawParts := make([]string, 0, len(batches))
	batchErrors := make([]string, 0)

	for index, result := range results {
		if result.Err != nil {
			batchErrors = append(batchErrors, fmt.Sprintf("第 %d 批解析失败: %s", index+1, result.Err.Error()))
			continue
		}

		allQuestions = append(allQuestions, result.Questions...)
		warnings = append(warnings, result.Warnings...)
		if result.Raw != "" {
			rawParts = append(rawParts, fmt.Sprintf("[Batch %d]\n%s", index+1, result.Raw))
		}
	}

	if len(allQuestions) == 0 && len(batchErrors) > 0 {
		return nil, fmt.Errorf("AI 分批解析失败: %s", strings.Join(batchErrors, "；"))
	}

	warnings = append(warnings, batchErrors...)
	return buildAIQuestionParseResult(allQuestions, strings.Join(rawParts, "\n\n"), warnings), nil
}

func (s *AiService) parseQuestionImportBatchesConcurrently(
	ctx context.Context,
	batches []aiQuestionImportBatch,
) []aiQuestionImportBatchResult {
	results := make([]aiQuestionImportBatchResult, len(batches))
	workers := minInt(aiImportMaxConcurrentBatches, len(batches))
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for index, batch := range batches {
		if ctx.Err() != nil {
			results[index].Err = ctx.Err()
			continue
		}

		sem <- struct{}{}
		wg.Add(1)
		go func(index int, batch aiQuestionImportBatch) {
			defer wg.Done()
			defer func() { <-sem }()

			payload, raw, err := s.parseQuestionImportBatch(ctx, batch.QuestionParts, batch.AnswerParts)
			if err != nil {
				results[index].Err = err
				return
			}

			results[index] = aiQuestionImportBatchResult{
				Questions: payload.Questions,
				Warnings:  payload.Warnings,
				Raw:       raw,
			}
		}(index, batch)
	}

	wg.Wait()
	return results
}

func (s *AiService) parseQuestionImportBatch(
	ctx context.Context,
	questionParts []aiImportFilePart,
	answerParts []aiImportFilePart,
) (aiQuestionParsePayload, string, error) {
	multimodalLLM, multimodalModel, _, _ := s.multimodalRuntime()
	if multimodalLLM == nil {
		return aiQuestionParsePayload{}, "", errors.New("AI 服务未初始化")
	}
	parts := []llms.ContentPart{
		llms.TextPart(buildQuestionImportPrompt()),
	}
	parts = append(parts, buildImportContentParts("题目材料", questionParts)...)
	parts = append(parts, buildImportContentParts("答案材料（可空）", answerParts)...)

	response, err := multimodalLLM.GenerateContent(
		ctx,
		[]llms.MessageContent{
			{
				Role: schema.ChatMessageTypeSystem,
				Parts: []llms.ContentPart{
					llms.TextPart("你是严谨的题库解析智能体，只负责从用户上传材料中抽取可导入题目。必须返回合法 JSON。"),
				},
			},
			{
				Role:  schema.ChatMessageTypeHuman,
				Parts: parts,
			},
		},
		llms.WithModel(multimodalModel),
		llms.WithTemperature(0.1),
		llms.WithMaxTokens(aiImportMaxTokens),
	)
	if err != nil {
		return aiQuestionParsePayload{}, "", err
	}
	if len(response.Choices) == 0 {
		return aiQuestionParsePayload{}, "", errors.New("AI 未返回解析结果")
	}

	raw := strings.TrimSpace(response.Choices[0].Content)
	payload, err := parseAIQuestionPayload(raw)
	if err != nil {
		return aiQuestionParsePayload{}, raw, fmt.Errorf("AI 返回内容不是合法题目 JSON: %w", err)
	}
	return payload, raw, nil
}

func buildAIQuestionParseResult(
	drafts []dto.AIQuestionDraftVO,
	raw string,
	warnings []string,
) *dto.AIQuestionParseResultVO {
	questions := normalizeAIQuestionDrafts(mergeAIQuestionDrafts(drafts))
	if len(questions) == 0 {
		warnings = append(warnings, "AI 未识别到可导入题目，请检查题目图片是否清晰或补充答案材料")
	}

	return &dto.AIQuestionParseResultVO{
		Questions: questions,
		RawText:   raw,
		Warnings:  uniqueStrings(warnings),
	}
}

func mergeAIQuestionDrafts(items []dto.AIQuestionDraftVO) []dto.AIQuestionDraftVO {
	results := make([]dto.AIQuestionDraftVO, 0, len(items))
	indexByKey := make(map[string]int)

	for _, item := range items {
		if strings.TrimSpace(item.Title) == "" {
			continue
		}

		key := aiQuestionDraftMergeKey(item)
		if key == "" {
			results = append(results, item)
			continue
		}

		if existingIndex, ok := indexByKey[key]; ok {
			results[existingIndex] = mergeAIQuestionDraft(results[existingIndex], item)
			continue
		}

		indexByKey[key] = len(results)
		results = append(results, item)
	}
	return results
}

func mergeAIQuestionDraft(existing dto.AIQuestionDraftVO, incoming dto.AIQuestionDraftVO) dto.AIQuestionDraftVO {
	if len([]rune(strings.TrimSpace(incoming.Title))) > len([]rune(strings.TrimSpace(existing.Title))) {
		existing.Title = incoming.Title
	}

	existingType := normalizeQuestionType(existing.Type)
	incomingType := normalizeQuestionType(incoming.Type)
	if strings.TrimSpace(existing.Type) == "" || (existingType == "single" && incomingType != "single") {
		existing.Type = incoming.Type
	}

	if strings.TrimSpace(existing.Chapter) == "" {
		existing.Chapter = incoming.Chapter
	}

	existingOptions := cleanOptionList(existing.Options)
	incomingOptions := cleanOptionList(incoming.Options)
	existingOptionText := strings.Join(existingOptions, "")
	incomingOptionText := strings.Join(incomingOptions, "")
	if len(incomingOptions) > len(existingOptions) ||
		(len(incomingOptions) == len(existingOptions) && incomingOptionText != "" && len(incomingOptionText) > len(existingOptionText)) {
		existing.Options = incoming.Options
	}

	if shouldPreferIncomingText(existing.Answer, incoming.Answer) {
		existing.Answer = incoming.Answer
	}
	if shouldPreferIncomingText(existing.Analysis, incoming.Analysis) {
		existing.Analysis = incoming.Analysis
	}
	if len(incoming.SubQuestions) > len(existing.SubQuestions) {
		existing.SubQuestions = incoming.SubQuestions
	}
	if incoming.UseOriginalImage != nil &&
		(existing.UseOriginalImage == nil || *incoming.UseOriginalImage) {
		existing.UseOriginalImage = incoming.UseOriginalImage
	}
	if len(incoming.ImageRegions) > 0 && len(existing.ImageRegions) == 0 {
		existing.ImageRegions = append([]dto.AIQuestionImageRegionVO(nil), incoming.ImageRegions...)
	}

	return existing
}

func shouldPreferIncomingText(existing string, incoming string) bool {
	existing = strings.TrimSpace(existing)
	incoming = strings.TrimSpace(incoming)
	return incoming != "" && (existing == "" || len([]rune(incoming)) > len([]rune(existing)))
}

func aiQuestionDraftMergeKey(item dto.AIQuestionDraftVO) string {
	titleKey := normalizeAIQuestionDraftTextKey(item.Title)
	if titleKey == "" {
		return ""
	}

	key := titleKey
	if len([]rune(titleKey)) < 8 {
		key += "|" + normalizeAIQuestionDraftTextKey(item.Answer)
	}
	return key
}

func normalizeAIQuestionDraftTextKey(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = regexp.MustCompile(`(?m)^\s*(第?\s*\d+\s*[题、.．)]?|\d+\s*[、.．)])\s*`).ReplaceAllString(value, "")
	value = regexp.MustCompile(`\s+`).ReplaceAllString(value, "")
	return value
}

func buildQuestionImportBatches(
	questionParts []aiImportFilePart,
	answerParts []aiImportFilePart,
) []aiQuestionImportBatch {
	if len(questionParts) == 0 {
		return nil
	}
	if len(questionParts) <= aiImportQuestionFilesPerBatch && len(answerParts) <= aiImportQuestionFilesPerBatch {
		return []aiQuestionImportBatch{{
			QuestionParts: questionParts,
			AnswerParts:   answerParts,
		}}
	}

	batches := make([]aiQuestionImportBatch, 0, (len(questionParts)+aiImportQuestionFilesPerBatch-1)/aiImportQuestionFilesPerBatch)
	for start := 0; start < len(questionParts); {
		end := minInt(start+aiImportQuestionFilesPerBatch, len(questionParts))
		batches = append(batches, aiQuestionImportBatch{
			QuestionParts: questionParts[start:end],
			AnswerParts:   selectAnswerPartsForBatch(answerParts, len(questionParts), start, end),
		})
		if end >= len(questionParts) {
			break
		}

		nextStart := end - aiImportQuestionBatchOverlap
		if nextStart <= start {
			nextStart = end
		}
		start = nextStart
	}
	return batches
}

func selectAnswerPartsForBatch(
	answerParts []aiImportFilePart,
	totalQuestionParts int,
	questionStart int,
	questionEnd int,
) []aiImportFilePart {
	if len(answerParts) == 0 {
		return nil
	}
	if len(answerParts) == 1 {
		return answerParts
	}
	if len(answerParts) == totalQuestionParts {
		return answerParts[questionStart:questionEnd]
	}
	if totalQuestionParts <= 0 {
		return answerParts
	}

	answerStart := questionStart * len(answerParts) / totalQuestionParts
	answerEnd := questionEnd * len(answerParts) / totalQuestionParts
	if answerEnd <= answerStart {
		answerEnd = answerStart + 1
	}
	answerStart = minInt(answerStart, len(answerParts)-1)
	answerEnd = minInt(answerEnd, len(answerParts))
	return answerParts[answerStart:answerEnd]
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func buildQuestionImportPrompt() string {
	return strings.TrimSpace(`
请从后续“题目材料”和“答案材料”中抽取题库题目。题目材料可能已经包含解析；答案材料可能为空，也可能包含答案与解析。

请严格输出一个 JSON 对象，不要输出 Markdown、解释文字或代码块。格式如下：
{
  "questions": [
    {
      "title": "完整题干",
      "type": "single|multi|judge|blank|open",
      "options": ["选项A内容", "选项B内容"],
      "answer": "答案。选择题使用 A 或 A,B；判断题使用 A/B；填空题使用文本答案",
      "analysis": "解析，可空",
      "subQuestions": [
        {
          "id": "sub-1",
          "title": "开放题小问题干，可空",
          "answer": "该小问参考答案，可空",
          "analysis": "该小问解析，可空"
        }
      ]
    }
  ],
  "warnings": ["无法确定答案的题目请说明"]
}

规则：
1. 单选题 type=single，多选题 type=multi，判断题 type=judge，填空题 type=blank，问答/开放题 type=open。
2. 选择题 options 不要带 A./B. 前缀，只保留选项正文。
3. 判断题如材料未给选项，options 返回 ["正确","错误"]，答案 A 表示正确，B 表示错误。
4. 不要编造题目；无法确认答案时 answer 可留空，并在 warnings 说明。
5. 合并题目材料与答案材料，尽量补齐 answer 和 analysis。
6. 不需要抽取章节；章节使用当前题库所属章节。
7. 如果题目材料与答案材料按页或按图上传，优先按上传顺序和相同序号匹配；同一批里的图片/文件是连续页面。
8. 当前请求可能是大批量上传的一部分，并且可能包含相邻批次的重叠页。跨页题目必须合并：题干在上一页、选项或解析在下一页时，只输出一个完整题目。
9. 选择题的 A/B/C/D 等选项可能跨到下一张图；必须尽量收齐所有选项后再输出，不要把续页选项当成新题。
10. 如果因为重叠页看到同一道题，只输出信息更完整的一份。
11. 问答/开放题如果包含多个小问，主问题放 title，小问按顺序放 subQuestions；没有小问时 subQuestions 返回空数组或省略。
`)
}

func buildOpenQuestionGradePrompt(
	questionMarkdown string,
	referenceAnswer string,
	analysis string,
	userAnswer string,
) string {
	return strings.TrimSpace(fmt.Sprintf(`
请根据开放题题干、参考答案和学生作答进行判分。

输出要求：只返回 JSON 对象，格式如下：
{
  "score": 0-100 的整数,
  "correct": true 或 false,
  "feedback": "给学生看的简短反馈，说明得分依据和主要缺漏"
}

判分规则：
1. 参考答案只是评分参考，不要求逐字一致。
2. 题干和学生作答可能是 Markdown，图片内容如已附带图片，请结合图片理解。
3. 只依据题干、参考答案、解析和学生作答判分，不要编造额外标准。
4. 分数 >= 80 视为 correct=true；分数 < 80 必须返回 correct=false，并按错题处理。
5. feedback 使用中文，控制在 120 字内。

[题干 Markdown]
%s

[参考答案]
%s

[题目解析]
%s

[学生作答]
%s
`, questionMarkdown, referenceAnswer, analysis, userAnswer))
}

func buildPaperGradePrompt(questions []aiPaperQuestion) string {
	var builder strings.Builder
	builder.WriteString(`请识别学生答卷图片中的作答，并按下方试卷题目逐题判分。

只返回一个 JSON 对象，格式如下：
{
  "summary": "给学生的中文总体评价，控制在 160 字内",
  "items": [
    {
      "questionId": 123,
      "recognizedAnswer": "从答卷中识别出的答案；未作答或无法识别时为空字符串",
      "score": 0,
      "correct": false,
      "confidence": 0,
      "feedback": "本题简短得失分说明"
    }
  ]
}

规则：
1. 必须为下列每个 questionId 返回且只返回一条结果，不得改写、编造或省略 questionId。
2. 先依据答卷上的题号匹配作答；答卷图像按上传页码排列。不要把印刷题干误认为学生答案。
3. 系统会优先提供扫描增强图，增强不可用或重试时会提供原图。不得把阴影、纸张纹理或增强伪影当成作答；遇到看不清或可能因增强而丢失的浅色笔迹时不要猜，应降低 confidence 并提示人工核对。
4. single、multi、judge 有参考答案时按参考答案严格判定；选择题 recognizedAnswer 只填选项字母（如 D 或 A,C），不要附带选项内容。D 与参考答案 D. 4 表示同一个选项。open、blank 可按语义和关键步骤给部分分。
5. 客观题参考答案标记为 [未设置] 时，必须根据题干和选项独立求解后判断学生答案；feedback 必须明确这是 AI 独立判断，不得声称学生作答符合参考答案，并建议人工核对。
6. score 必须在 0 到该题 maxScore 之间；maxScore=0 的题不计分，score 必须为 0，但仍需识别答案。
7. 参考答案只是开放题的评分参考，不要求逐字一致；不得引入题目以外的评分标准。
8. confidence 是答卷识别置信度整数 0-100；看不清时不要猜，recognizedAnswer 留空并在 feedback 提醒人工核对。
9. feedback 使用中文，控制在 100 字内；不要输出 JSON 之外的内容。

`)

	for _, question := range questions {
		builder.WriteString(fmt.Sprintf("[questionId=%d, 试卷题号=%d]\n", question.ID, question.Index))
		builder.WriteString("题型：" + normalizeQuestionType(question.Type) + "\n")
		builder.WriteString("满分：" + formatPaperScore(question.MaxScore) + "\n")
		builder.WriteString("题干：" + truncateRunes(stripPaperText(question.Title), 3000) + "\n")
		for index, option := range question.Options {
			builder.WriteString(fmt.Sprintf("%s. %s\n", string(rune('A'+index)), strings.TrimSpace(stripPaperText(option))))
		}
		referenceAnswer := truncateRunes(stripPaperText(question.ReferenceAnswer), 2000)
		if strings.TrimSpace(referenceAnswer) == "" {
			referenceAnswer = "[未设置]"
		}
		builder.WriteString("参考答案：" + referenceAnswer + "\n")
		if analysis := strings.TrimSpace(stripPaperText(question.Analysis)); analysis != "" {
			builder.WriteString("解析：" + truncateRunes(analysis, 2000) + "\n")
		}
		for index, subQuestion := range question.SubQuestions {
			builder.WriteString(fmt.Sprintf("小问 %d：%s\n", index+1, truncateRunes(stripPaperText(subQuestion.Title), 1500)))
			builder.WriteString(fmt.Sprintf("小问 %d 参考答案：%s\n", index+1, truncateRunes(stripPaperText(subQuestion.Answer), 1500)))
			if analysis := strings.TrimSpace(stripPaperText(subQuestion.Analysis)); analysis != "" {
				builder.WriteString(fmt.Sprintf("小问 %d 解析：%s\n", index+1, truncateRunes(analysis, 1500)))
			}
		}
		if len(question.GradingRules) > 0 {
			builder.WriteString("本题适用的阅卷规则（已由系统按科目、题库、题型、题干和满分自动匹配）：\n")
			for _, rule := range question.GradingRules {
				builder.WriteString(fmt.Sprintf(
					"- [优先级 %d] %s：%s\n",
					rule.Priority,
					truncateRunes(stripPaperText(rule.Name), 120),
					truncateRunes(stripPaperText(rule.Instruction), 2000),
				))
			}
			builder.WriteString("如规则之间存在冲突，以优先级更高、匹配条件更具体的规则为准。条件式规则仅在学生作答满足其条件时使用。\n")
		}
		builder.WriteString("\n")
	}
	return strings.TrimSpace(builder.String())
}

func buildAIAnswerBatches(questions []aiAnswerQuestion) []aiAnswerBatch {
	batches := make([]aiAnswerBatch, 0)
	textQuestions := make([]aiAnswerQuestion, 0, aiAnswerTextQuestionsPerBatch)
	flushTextQuestions := func() {
		if len(textQuestions) == 0 {
			return
		}
		copied := append([]aiAnswerQuestion(nil), textQuestions...)
		batches = append(batches, aiAnswerBatch{Questions: copied})
		textQuestions = textQuestions[:0]
	}

	for _, question := range questions {
		if len(markdownImageParts(question.Title, 1)) > 0 {
			flushTextQuestions()
			batches = append(batches, aiAnswerBatch{
				Questions: []aiAnswerQuestion{question},
				HasImages: true,
			})
			continue
		}
		if !isCompactAnswerQuestion(question) {
			flushTextQuestions()
			batches = append(batches, aiAnswerBatch{Questions: []aiAnswerQuestion{question}})
			continue
		}

		textQuestions = append(textQuestions, question)
		if len(textQuestions) >= aiAnswerTextQuestionsPerBatch {
			flushTextQuestions()
		}
	}
	flushTextQuestions()
	return batches
}

func isCompactAnswerQuestion(question aiAnswerQuestion) bool {
	switch normalizeQuestionType(question.Type) {
	case "single", "multi", "judge":
		return true
	default:
		return false
	}
}

func answerBatchMaxTokens(batch aiAnswerBatch) int {
	for _, question := range batch.Questions {
		if !isCompactAnswerQuestion(question) {
			return aiAnswerOpenMaxTokens
		}
	}
	return aiAnswerChoiceBaseMaxTokens + len(batch.Questions)*aiAnswerChoiceTokensPerItem
}

func buildMissingAnswerPrompt(questions []aiAnswerQuestion) string {
	if len(questions) == 1 && !isCompactAnswerQuestion(questions[0]) {
		return buildDetailedAnswerPrompt(questions[0])
	}

	var builder strings.Builder
	builder.WriteString(`请分析下列题目并生成参考答案。

只返回一个 JSON 对象，格式：
{"answers":[{"questionId":123,"answer":"B","reason":""}]}

规则：
1. 必须为每个 questionId 返回一条答案，不得修改或省略 questionId。
2. single/judge 只返回一个选项字母；multi 返回按字母排序并以英文逗号分隔的选项字母。
3. reason 必须为空字符串；不要输出解析正文、Markdown 代码块或 JSON 以外的内容。

`)

	for _, question := range questions {
		builder.WriteString(fmt.Sprintf("[questionId=%d]\n", question.ID))
		builder.WriteString("题型：" + normalizeQuestionType(question.Type) + "\n")
		if strings.TrimSpace(question.Chapter) != "" {
			builder.WriteString("章节：" + strings.TrimSpace(question.Chapter) + "\n")
		}
		builder.WriteString("题干：" + stripMarkdownImagesForPrompt(question.Title) + "\n")
		for index, option := range question.Options {
			builder.WriteString(fmt.Sprintf("%s. %s\n", string(rune('A'+index)), strings.TrimSpace(option)))
		}
		for index, subQuestion := range question.SubQuestions {
			builder.WriteString(fmt.Sprintf("小问 %d：%s\n", index+1, strings.TrimSpace(subQuestion.Title)))
		}
		builder.WriteString("\n")
	}
	return strings.TrimSpace(builder.String())
}

func buildDetailedAnswerPrompt(question aiAnswerQuestion) string {
	var builder strings.Builder
	builder.WriteString("请分析下列题目并生成参考答案。\n")
	builder.WriteString(fmt.Sprintf(
		"只返回 JSON 对象：{\"answers\":[{\"questionId\":%d,\"answer\":\"完整但简洁的参考答案\",\"reason\":\"\"}]}\n",
		question.ID,
	))
	builder.WriteString("必须只返回这一条记录；reason 必须为空字符串；答案控制在 1200 个汉字以内。只写最终结论和必要计算式，严禁复述题干、长篇解释或重复内容。\n")
	builder.WriteString("题型：" + normalizeQuestionType(question.Type) + "\n")
	if strings.TrimSpace(question.Chapter) != "" {
		builder.WriteString("章节：" + strings.TrimSpace(question.Chapter) + "\n")
	}
	builder.WriteString("题干：" + stripMarkdownImagesForPrompt(question.Title) + "\n")
	for index, subQuestion := range question.SubQuestions {
		builder.WriteString(fmt.Sprintf("小问 %d：%s\n", index+1, strings.TrimSpace(subQuestion.Title)))
	}
	return strings.TrimSpace(builder.String())
}

func stripMarkdownImagesForPrompt(value string) string {
	cleaned := regexp.MustCompile(`!\[[^\]]*\]\([^)]+\)`).ReplaceAllString(value, "[题图已附]")
	return strings.TrimSpace(cleaned)
}

func parseAIAnswerPayload(raw string) (aiAnswerPayload, error) {
	var payload aiAnswerPayload
	jsonText, ok := extractJSONObject(raw)
	if !ok {
		return payload, errors.New("未找到完整 JSON 对象")
	}
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return payload, err
	}
	return payload, nil
}

func normalizeGeneratedAnswer(question aiAnswerQuestion, value string) (string, error) {
	answer := strings.TrimSpace(value)
	if answer == "" {
		return "", errors.New("AI 返回了空答案")
	}

	questionType := normalizeQuestionType(question.Type)
	if questionType != "single" && questionType != "multi" && questionType != "judge" {
		return answer, nil
	}

	normalized := normalizeChoiceAnswer(answer)
	labels := strings.Split(normalized, ",")
	if normalized == "" || (questionType != "multi" && len(labels) != 1) {
		return "", errors.New("AI 返回的选择题答案格式无效")
	}
	for _, label := range labels {
		if len(label) != 1 || label[0] < 'A' || int(label[0]-'A') >= len(question.Options) {
			return "", errors.New("AI 返回的选项超出题目范围")
		}
	}
	return normalized, nil
}

func buildImportContentParts(label string, files []aiImportFilePart) []llms.ContentPart {
	if len(files) == 0 {
		return []llms.ContentPart{llms.TextPart(fmt.Sprintf("\n[%s]\n无\n", label))}
	}

	parts := make([]llms.ContentPart, 0, len(files)*2)
	for index, file := range files {
		parts = append(parts, llms.TextPart(fmt.Sprintf("\n[%s %d: %s]\n", label, index+1, file.Name)))
		if file.Text != "" {
			parts = append(parts, llms.TextPart(truncateForPrompt(file.Text, 12000)))
		}
		if file.DataURL != "" {
			parts = append(parts, llms.ImageURLPart(file.DataURL))
		}
	}
	return parts
}

func parseAIQuestionPayload(raw string) (aiQuestionParsePayload, error) {
	jsonText, ok := extractJSONObject(raw)
	if !ok {
		var payload aiQuestionParsePayload
		if strings.TrimSpace(raw) == "" {
			return payload, errors.New("返回内容为空")
		}
		return payload, errors.New("未找到完整 JSON 对象，模型输出可能被截断")
	}
	payload, err := decodeAIQuestionPayloadJSON(jsonText)
	if err == nil {
		return payload, nil
	}

	repaired, changed := repairCommonAIJSON(jsonText)
	if !changed {
		return aiQuestionParsePayload{}, err
	}
	repairedPayload, repairedErr := decodeAIQuestionPayloadJSON(repaired)
	if repairedErr != nil {
		return aiQuestionParsePayload{}, fmt.Errorf("%v；常见格式修复后仍失败: %w", err, repairedErr)
	}
	return repairedPayload, nil
}

func decodeAIQuestionPayloadJSON(jsonText string) (aiQuestionParsePayload, error) {
	var payload aiQuestionParsePayload
	var envelope struct {
		Questions json.RawMessage `json:"questions"`
		Warnings  []string        `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(jsonText), &envelope); err != nil {
		return payload, err
	}
	questions, err := decodeAIQuestionDrafts(envelope.Questions, 0)
	if err != nil {
		return payload, err
	}
	payload.Questions = questions
	payload.Warnings = envelope.Warnings
	return payload, nil
}

func repairCommonAIJSON(value string) (string, bool) {
	quoted, quotedKeys := quoteUnquotedJSONKeys(value)
	cleaned, removedCommas := removeTrailingJSONCommas(quoted)
	return cleaned, quotedKeys || removedCommas
}

func quoteUnquotedJSONKeys(value string) (string, bool) {
	var builder strings.Builder
	builder.Grow(len(value) + 32)
	changed := false
	inString := false
	escaped := false

	for index := 0; index < len(value); {
		char := value[index]
		if inString {
			builder.WriteByte(char)
			index++
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
			} else if char == '"' {
				inString = false
			}
			continue
		}
		if char == '"' {
			inString = true
			builder.WriteByte(char)
			index++
			continue
		}
		if char != '{' && char != ',' {
			builder.WriteByte(char)
			index++
			continue
		}

		builder.WriteByte(char)
		index++
		for index < len(value) && isJSONWhitespace(value[index]) {
			builder.WriteByte(value[index])
			index++
		}
		keyStart := index
		if keyStart >= len(value) || !isJSONIdentifierStart(value[keyStart]) {
			continue
		}
		keyEnd := keyStart + 1
		for keyEnd < len(value) && isJSONIdentifierPart(value[keyEnd]) {
			keyEnd++
		}
		colon := keyEnd
		for colon < len(value) && isJSONWhitespace(value[colon]) {
			colon++
		}
		if colon >= len(value) || value[colon] != ':' {
			continue
		}
		builder.WriteByte('"')
		builder.WriteString(value[keyStart:keyEnd])
		builder.WriteByte('"')
		builder.WriteString(value[keyEnd : colon+1])
		index = colon + 1
		changed = true
	}
	return builder.String(), changed
}

func removeTrailingJSONCommas(value string) (string, bool) {
	var builder strings.Builder
	builder.Grow(len(value))
	changed := false
	inString := false
	escaped := false

	for index := 0; index < len(value); index++ {
		char := value[index]
		if inString {
			builder.WriteByte(char)
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
			} else if char == '"' {
				inString = false
			}
			continue
		}
		if char == '"' {
			inString = true
			builder.WriteByte(char)
			continue
		}
		if char == ',' {
			next := index + 1
			for next < len(value) && isJSONWhitespace(value[next]) {
				next++
			}
			if next < len(value) && (value[next] == '}' || value[next] == ']') {
				changed = true
				continue
			}
		}
		builder.WriteByte(char)
	}
	return builder.String(), changed
}

func isJSONWhitespace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\r' || value == '\n'
}

func isJSONIdentifierStart(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
}

func isJSONIdentifierPart(value byte) bool {
	return isJSONIdentifierStart(value) || value >= '0' && value <= '9'
}

func decodeAIQuestionDrafts(raw json.RawMessage, depth int) ([]dto.AIQuestionDraftVO, error) {
	if depth > 4 {
		return nil, errors.New("questions 字段嵌套层级过深")
	}
	value := bytes.TrimSpace(raw)
	if len(value) == 0 || bytes.Equal(value, []byte("null")) {
		return nil, nil
	}

	switch value[0] {
	case '[':
		var items []json.RawMessage
		if err := json.Unmarshal(value, &items); err != nil {
			return nil, err
		}
		questions := make([]dto.AIQuestionDraftVO, 0, len(items))
		for _, item := range items {
			decoded, err := decodeAIQuestionDrafts(item, depth+1)
			if err != nil {
				return nil, err
			}
			questions = append(questions, decoded...)
		}
		return questions, nil
	case '{':
		var object map[string]json.RawMessage
		if err := json.Unmarshal(value, &object); err != nil {
			return nil, err
		}
		if nested, ok := object["questions"]; ok {
			if _, hasTitle := object["title"]; !hasTitle {
				return decodeAIQuestionDrafts(nested, depth+1)
			}
		}
		var question dto.AIQuestionDraftVO
		if err := json.Unmarshal(value, &question); err != nil {
			return nil, err
		}
		return []dto.AIQuestionDraftVO{question}, nil
	case '"':
		var text string
		if err := json.Unmarshal(value, &text); err != nil {
			return nil, err
		}
		text = strings.TrimSpace(text)
		if text == "" {
			return nil, nil
		}
		nested := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(text, "```json"), "```"))
		nested = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(nested, "```"), "```"))
		if json.Valid([]byte(nested)) {
			return decodeAIQuestionDrafts(json.RawMessage(nested), depth+1)
		}
		return []dto.AIQuestionDraftVO{{Title: text, Type: "open"}}, nil
	default:
		return nil, errors.New("questions 字段必须是题目对象、数组或题目文字")
	}
}

func parseOpenQuestionGradePayload(raw string) (aiOpenQuestionGradePayload, error) {
	var payload aiOpenQuestionGradePayload
	jsonText, ok := extractJSONObject(raw)
	if !ok {
		return payload, errors.New("AI 判分结果不是合法 JSON")
	}
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return payload, err
	}
	return payload, nil
}

func parsePaperGradePayload(raw string) (aiPaperGradePayload, error) {
	var payload aiPaperGradePayload
	jsonText, ok := extractJSONObject(raw)
	if !ok {
		return payload, errors.New("AI 阅卷结果不是合法 JSON")
	}
	if err := json.Unmarshal([]byte(jsonText), &payload); err != nil {
		return payload, err
	}
	if payload.Items == nil {
		payload.Items = []aiPaperGradeItem{}
	}
	return payload, nil
}

func markdownImageParts(markdown string, limit int) []llms.ContentPart {
	urls := markdownImageURLs(markdown, limit)
	parts := make([]llms.ContentPart, 0, len(urls))
	for _, url := range urls {
		parts = append(parts, llms.ImageURLPart(url))
	}
	return parts
}

func markdownImageURLs(markdown string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	matches := regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`).FindAllStringSubmatch(markdown, -1)
	urls := make([]string, 0, minInt(len(matches), limit))
	seen := make(map[string]bool)
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		url := strings.TrimSpace(match[1])
		if !isSupportedAIImageURL(url) || seen[url] {
			continue
		}
		seen[url] = true
		urls = append(urls, url)
		if len(urls) >= limit {
			break
		}
	}
	return urls
}

func isSupportedAIImageURL(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "data:image/")
}

func extractJSONObject(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	if strings.HasPrefix(value, "```") {
		value = strings.TrimPrefix(value, "```json")
		value = strings.TrimPrefix(value, "```")
		value = strings.TrimSuffix(value, "```")
		value = strings.TrimSpace(value)
	}

	start := strings.Index(value, "{")
	end := strings.LastIndex(value, "}")
	if start >= 0 && end >= start {
		return value[start : end+1], true
	}
	return "", false
}

func normalizeAIQuestionDrafts(items []dto.AIQuestionDraftVO) []dto.AIQuestionDraftVO {
	results := make([]dto.AIQuestionDraftVO, 0, len(items))
	for _, item := range items {
		title := strings.TrimSpace(item.Title)
		if title == "" {
			continue
		}

		questionType := normalizeQuestionType(item.Type)
		options := cleanOptionList(item.Options)
		if questionType == "judge" && len(options) == 0 {
			options = []string{"正确", "错误"}
		}
		if questionType == "blank" {
			options = []string{}
		}
		if questionType == "open" {
			options = []string{}
		}
		subQuestions := []dto.OpenSubQuestionVO{}
		if questionType == "open" {
			subQuestions = cleanOpenSubQuestions(item.SubQuestions)
		}

		results = append(results, dto.AIQuestionDraftVO{
			TempID:           fmt.Sprintf("ai-%d", len(results)+1),
			Title:            title,
			Type:             questionType,
			Chapter:          strings.TrimSpace(item.Chapter),
			Options:          options,
			Answer:           strings.TrimSpace(item.Answer),
			Analysis:         strings.TrimSpace(item.Analysis),
			SubQuestions:     subQuestions,
			UseOriginalImage: item.UseOriginalImage,
			ImageRegions:     append([]dto.AIQuestionImageRegionVO(nil), item.ImageRegions...),
		})
	}
	return results
}

func normalizeQuestionType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "multi", "multiple", "multiple_choice", "multiple-choice", "checkbox", "多选", "多选题":
		return "multi"
	case "judge", "boolean", "true_false", "judgement", "判断", "判断题":
		return "judge"
	case "blank", "fill", "fill_blank", "fill-in-the-blank", "填空", "填空题":
		return "blank"
	case "open", "qa", "essay", "short_answer", "short-answer", "问答", "问答题", "开放题", "简答", "简答题":
		return "open"
	default:
		return "single"
	}
}

var optionLabelPattern = regexp.MustCompile(`(?i)^(?:[（(]\s*[A-H]\s*[)）]|[A-H]\s*[.．、:：)）])\s*`)
var optionVertexSequencePattern = regexp.MustCompile(`(?i)^[A-H](?:\s*[、,，]\s*[A-H])+$`)

func cleanOptionList(options []string) []string {
	results := make([]string, 0, len(options))
	for _, option := range options {
		value := strings.TrimSpace(option)
		// Bare vertex sequences such as "e、c" are the option's actual
		// contents. They must survive repeated reads, edits and PDF exports.
		if !optionVertexSequencePattern.MatchString(value) {
			value = optionLabelPattern.ReplaceAllString(value, "")
		}
		if value != "" {
			results = append(results, value)
		}
	}
	return results
}

func truncateForPrompt(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max] + "\n...[内容过长，已截断]"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool)
	results := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		results = append(results, trimmed)
	}
	return results
}
