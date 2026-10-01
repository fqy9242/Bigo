package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type TranslationHandler struct {
	service *service.TranslationService
}

func NewTranslationHandler() *TranslationHandler {
	return &TranslationHandler{service: service.DefaultTranslationService}
}

func (h *TranslationHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/translate", h.Translate)
	admin := r.Group("/admin/translation-settings")
	admin.GET("", h.GetSetting)
	admin.PUT("", h.SaveSetting)
	admin.POST("/test", h.Test)
}

func (h *TranslationHandler) Translate(c *gin.Context) {
	var req dto.TranslateTextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请输入要查询的单词或短语")
		return
	}
	result, err := h.service.Translate(c.Request.Context(), req.Text, req.TargetLanguage)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *TranslationHandler) GetSetting(c *gin.Context) {
	result, err := h.service.GetSetting(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 403, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *TranslationHandler) SaveSetting(c *gin.Context) {
	var req dto.SaveTranslationSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.SaveSetting(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *TranslationHandler) Test(c *gin.Context) {
	result, err := h.service.Test(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}
