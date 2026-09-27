package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type AiHandler struct {
	aiService *service.AiService
}

func NewAiHandler() *AiHandler {
	return &AiHandler{
		aiService: service.DefaultAiService,
	}
}

func (h *AiHandler) RegisterRoutes(r *gin.RouterGroup) {
	aiGroup := r.Group("/ai")
	{
		aiGroup.POST("/chat", h.Chat)
		aiGroup.POST("/chat/stream", h.ChatStream)
		aiGroup.GET("/chat/current", h.CurrentSession)
		aiGroup.GET("/chat/history", h.History)
	}
}

func (h *AiHandler) Chat(c *gin.Context) {
	var req dto.AiChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	userID := c.GetInt64("userID")
	res, err := h.aiService.Chat(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *AiHandler) ChatStream(c *gin.Context) {
	var req dto.AiChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		response.Error(c, 500, "当前服务不支持流式响应")
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	writeEvent := func(event string, payload interface{}) error {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	userID := c.GetInt64("userID")
	res, err := h.aiService.ChatStream(c.Request.Context(), userID, req, func(_ context.Context, delta string) error {
		if delta == "" {
			return nil
		}
		return writeEvent("delta", map[string]string{"delta": delta})
	})
	if err != nil {
		_ = writeEvent("error", map[string]string{"message": err.Error()})
		return
	}
	_ = writeEvent("done", res)
}

func (h *AiHandler) CurrentSession(c *gin.Context) {
	userID := c.GetInt64("userID")
	contextBankID, err := parseChatContextBankID(c)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	res, err := h.aiService.CurrentSession(userID, contextBankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *AiHandler) History(c *gin.Context) {
	userID := c.GetInt64("userID")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	contextBankID, err := parseChatContextBankID(c)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	res, err := h.aiService.History(userID, page, limit, contextBankID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func parseChatContextBankID(c *gin.Context) (*int64, error) {
	rawBankID := c.Query("contextBankId")
	if rawBankID == "" {
		return nil, nil
	}
	bankID, err := strconv.ParseInt(rawBankID, 10, 64)
	if err != nil || bankID <= 0 {
		return nil, fmt.Errorf("题库参数错误")
	}
	return &bankID, nil
}
