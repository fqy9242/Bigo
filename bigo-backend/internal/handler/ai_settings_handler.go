package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type AISettingsHandler struct {
	service *service.AISettingsService
}

func NewAISettingsHandler() *AISettingsHandler {
	return &AISettingsHandler{service: service.DefaultAISettingsService}
}

func (h *AISettingsHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/admin/ai-settings")
	group.GET("", h.Get)
	group.POST("/profiles", h.CreateProfile)
	group.POST("/profiles/test", h.TestProfile)
	group.PUT("/profiles/:profileId", h.UpdateProfile)
	group.DELETE("/profiles/:profileId", h.DeleteProfile)
	group.PUT("/bindings", h.SaveUsage)
}

func (h *AISettingsHandler) TestProfile(c *gin.Context) {
	var req dto.TestAIProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请填写模型名称和接口地址")
		return
	}
	result, err := h.service.TestProfile(c.Request.Context(), c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *AISettingsHandler) Get(c *gin.Context) {
	result, err := h.service.Get(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 403, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *AISettingsHandler) CreateProfile(c *gin.Context) {
	var req dto.SaveAIProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.CreateProfile(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *AISettingsHandler) UpdateProfile(c *gin.Context) {
	profileID, err := strconv.ParseInt(c.Param("profileId"), 10, 64)
	if err != nil {
		response.Error(c, 400, "AI 配置编号无效")
		return
	}
	var req dto.SaveAIProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.UpdateProfile(c.GetInt64("userID"), profileID, req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *AISettingsHandler) DeleteProfile(c *gin.Context) {
	profileID, err := strconv.ParseInt(c.Param("profileId"), 10, 64)
	if err != nil {
		response.Error(c, 400, "AI 配置编号无效")
		return
	}
	if err := h.service.DeleteProfile(c.GetInt64("userID"), profileID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}

func (h *AISettingsHandler) SaveUsage(c *gin.Context) {
	var req dto.SaveAIUsageSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.SaveUsage(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}
