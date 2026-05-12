package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/schema"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type AiService struct {
	chatLLM         llms.Model
	chatModel       string
	multimodalLLM   llms.Model
	multimodalModel string
}

var DefaultAiService *AiService

type aiImportFilePart struct {
	Name    string
	Kind    string
	MIME    string
	Text    string
	DataURL string
}

type aiQuestionParsePayload struct {
	Questions []dto.AIQuestionDraftVO `json:"questions"`
	Warnings  []string                `json:"warnings"`
}

func InitAiService(cfg config.AIConfig) error {
	chatLLM, chatModel, err := newOpenAIModel(cfg.Chat)
	if err != nil {
		return fmt.Errorf("init chat AI model: %w", err)
	}

	multimodalLLM, multimodalModel, err := newOpenAIModel(cfg.Multimodal)
	if err != nil {
		return fmt.Errorf("init multimodal AI model: %w", err)
	}

	DefaultAiService = &AiService{
		chatLLM:         chatLLM,
		chatModel:       chatModel,
		multimodalLLM:   multimodalLLM,
		multimodalModel: multimodalModel,
	}
	return nil
}

func newOpenAIModel(cfg config.AIProviderConfig) (llms.Model, string, error) {
	modelName := firstNonEmpty(
		cfg.Model,
		"gpt-4o-mini",
	)

	opts := []openai.Option{openai.WithModel(modelName)}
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

func (s *AiService) Chat(userID int64, req dto.AiChatRequest) (*dto.AiChatResponse, error) {
	var session model.AiChatSession
	if req.SessionID == nil || *req.SessionID == 0 {
		// 创建新会话
		title := req.Message
		if len(title) > 20 {
			title = title[:20] + "..."
		}
		session = model.AiChatSession{
			UserID: userID,
			Title:  title,
		}
		if err := repository.DB.Create(&session).Error; err != nil {
			return nil, err
		}
	} else {
		if err := repository.DB.Where("id = ? AND user_id = ?", *req.SessionID, userID).First(&session).Error; err != nil {
			return nil, errors.New("会话不存在或无权限")
		}
	}

	// 保存用户消息
	userMsg := model.AiChatMessage{
		SessionID: session.ID,
		RoleType:  model.RoleUser,
		Content:   req.Message,
	}
	repository.DB.Create(&userMsg)

	// 调用 Langchain-Go 进行聊天 (这里做简单的单次对话，若需历史记录，可以查出近期记录拼接)
	ctx := context.Background()
	completion, err := llms.GenerateFromSinglePrompt(ctx, s.chatLLM, req.Message, llms.WithModel(s.chatModel))
	if err != nil {
		return nil, err
	}

	// 保存 AI 响应
	aiMsg := model.AiChatMessage{
		SessionID: session.ID,
		RoleType:  model.RoleAssistant,
		Content:   completion,
	}
	repository.DB.Create(&aiMsg)

	// 更新 Session 更新时间
	repository.DB.Model(&session).Update("updated_at", aiMsg.CreatedAt)

	return &dto.AiChatResponse{
		SessionID: session.ID,
		Reply:     completion,
	}, nil
}

func (s *AiService) History(userID int64, page, limit int) (*dto.AiChatHistoryVO, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	var sessions []model.AiChatSession
	var total int64

	repository.DB.Model(&model.AiChatSession{}).Where("user_id = ?", userID).Count(&total)
	repository.DB.Where("user_id = ?", userID).Order("updated_at desc").Offset(offset).Limit(limit).Find(&sessions)

	var sessionVOs []dto.AiChatSessionVO
	for _, sess := range sessions {
		var messages []model.AiChatMessage
		repository.DB.Where("session_id = ?", sess.ID).Order("created_at asc").Find(&messages)

		var messageVOs []dto.AiChatMessageVO
		for _, m := range messages {
			messageVOs = append(messageVOs, dto.AiChatMessageVO{
				ID:        m.ID,
				Role:      string(m.RoleType),
				Content:   m.Content,
				CreatedAt: m.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}

		sessionVOs = append(sessionVOs, dto.AiChatSessionVO{
			SessionID: sess.ID,
			Title:     sess.Title,
			Messages:  messageVOs,
			UpdatedAt: sess.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &dto.AiChatHistoryVO{
		Sessions: sessionVOs,
		Total:    total,
	}, nil
}

func (s *AiService) ParseQuestionImport(
	ctx context.Context,
	questionParts []aiImportFilePart,
	answerParts []aiImportFilePart,
	fileWarnings []string,
) (*dto.AIQuestionParseResultVO, error) {
	if s == nil || s.multimodalLLM == nil {
		return nil, errors.New("AI 服务未初始化")
	}

	parts := []llms.ContentPart{
		llms.TextPart(buildQuestionImportPrompt()),
	}
	parts = append(parts, buildImportContentParts("题目材料", questionParts)...)
	parts = append(parts, buildImportContentParts("答案材料（可空）", answerParts)...)

	response, err := s.multimodalLLM.GenerateContent(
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
		llms.WithModel(s.multimodalModel),
		llms.WithTemperature(0.1),
		llms.WithMaxTokens(4096),
	)
	if err != nil {
		return nil, err
	}
	if len(response.Choices) == 0 {
		return nil, errors.New("AI 未返回解析结果")
	}

	raw := strings.TrimSpace(response.Choices[0].Content)
	var payload aiQuestionParsePayload
	if err := json.Unmarshal([]byte(extractJSONObject(raw)), &payload); err != nil {
		return nil, fmt.Errorf("AI 返回内容不是合法题目 JSON: %w", err)
	}

	questions := normalizeAIQuestionDrafts(payload.Questions)
	warnings := append([]string{}, fileWarnings...)
	warnings = append(warnings, payload.Warnings...)
	if len(questions) == 0 {
		warnings = append(warnings, "AI 未识别到可导入题目，请检查题目图片是否清晰或补充答案材料")
	}

	return &dto.AIQuestionParseResultVO{
		Questions: questions,
		RawText:   raw,
		Warnings:  uniqueStrings(warnings),
	}, nil
}

func buildQuestionImportPrompt() string {
	return strings.TrimSpace(`
请从后续“题目材料”和“答案材料”中抽取题库题目。题目材料可能已经包含解析；答案材料可能为空，也可能包含答案与解析。

请严格输出一个 JSON 对象，不要输出 Markdown、解释文字或代码块。格式如下：
{
  "questions": [
    {
      "title": "完整题干",
      "type": "single|multi|judge|blank",
      "options": ["选项A内容", "选项B内容"],
      "answer": "答案。选择题使用 A 或 A,B；判断题使用 A/B；填空题使用文本答案",
      "analysis": "解析，可空"
    }
  ],
  "warnings": ["无法确定答案的题目请说明"]
}

规则：
1. 单选题 type=single，多选题 type=multi，判断题 type=judge，填空题 type=blank。
2. 选择题 options 不要带 A./B. 前缀，只保留选项正文。
3. 判断题如材料未给选项，options 返回 ["正确","错误"]，答案 A 表示正确，B 表示错误。
4. 不要编造题目；无法确认答案时 answer 可留空，并在 warnings 说明。
5. 合并题目材料与答案材料，尽量补齐 answer 和 analysis。
6. 不需要抽取章节；章节使用当前题库所属章节。
`)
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

func extractJSONObject(raw string) string {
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
		return value[start : end+1]
	}
	return value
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

		results = append(results, dto.AIQuestionDraftVO{
			TempID:   fmt.Sprintf("ai-%d", len(results)+1),
			Title:    title,
			Type:     questionType,
			Chapter:  strings.TrimSpace(item.Chapter),
			Options:  options,
			Answer:   strings.TrimSpace(item.Answer),
			Analysis: strings.TrimSpace(item.Analysis),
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
	default:
		return "single"
	}
}

func cleanOptionList(options []string) []string {
	results := make([]string, 0, len(options))
	for _, option := range options {
		value := strings.TrimSpace(option)
		if len(value) >= 2 {
			prefix := strings.ToUpper(value[:1])
			if prefix >= "A" && prefix <= "H" {
				value = strings.TrimLeft(strings.TrimSpace(value[1:]), ".、:： \t")
			}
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
