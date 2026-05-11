package handler

import (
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
	res, err := h.aiService.Chat(userID, req)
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

	res, err := h.aiService.History(userID, page, limit)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}
