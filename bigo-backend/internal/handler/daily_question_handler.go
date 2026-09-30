package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type DailyQuestionHandler struct {
	service *service.DailyQuestionService
}

func NewDailyQuestionHandler() *DailyQuestionHandler {
	return &DailyQuestionHandler{service: service.DefaultDailyQuestionService}
}

func (h *DailyQuestionHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/daily-questions")
	{
		group.GET("/config", h.GetConfig)
		group.PUT("/config", h.SaveConfig)
		group.GET("/today", h.Today)
		group.POST("/today/progress", h.MarkProgress)
		group.POST("/today/skip", h.SkipToday)
		group.GET("/history", h.History)
	}
}

func (h *DailyQuestionHandler) GetConfig(c *gin.Context) {
	result, err := h.service.GetConfig(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyQuestionHandler) SaveConfig(c *gin.Context) {
	var req dto.SaveDailyQuestionConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "每日一题配置参数错误")
		return
	}
	result, err := h.service.SaveConfig(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyQuestionHandler) Today(c *gin.Context) {
	result, err := h.service.Today(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyQuestionHandler) MarkProgress(c *gin.Context) {
	var req dto.DailyQuestionProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请选择今日任务中的题目")
		return
	}
	result, err := h.service.MarkProgress(c.GetInt64("userID"), req.QuestionID)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyQuestionHandler) SkipToday(c *gin.Context) {
	result, err := h.service.SkipToday(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyQuestionHandler) History(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	result, err := h.service.History(c.GetInt64("userID"), page, pageSize)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}
