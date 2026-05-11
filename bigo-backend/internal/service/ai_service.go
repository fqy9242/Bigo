package service

import (
	"context"
	"errors"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type AiService struct {
	llm llms.Model
}

var DefaultAiService *AiService

func InitAiService() error {
	// 暂时使用默认 OpenAI 客户端。如果需要自定义 baseURL/token 可以在这配置
	llm, err := openai.New(
		openai.WithModel("gpt-3.5-turbo"),
	)
	if err != nil {
		return err
	}
	DefaultAiService = &AiService{
		llm: llm,
	}
	return nil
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
	completion, err := llms.GenerateFromSinglePrompt(ctx, s.llm, req.Message)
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
