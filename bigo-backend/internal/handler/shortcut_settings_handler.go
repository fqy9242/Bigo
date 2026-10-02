package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type ShortcutSettingsHandler struct {
	service *service.ShortcutSettingsService
}

func NewShortcutSettingsHandler() *ShortcutSettingsHandler {
	return &ShortcutSettingsHandler{service: service.DefaultShortcutSettingsService}
}

func (h *ShortcutSettingsHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/shortcut-settings", h.Get)
	admin := r.Group("/admin/shortcut-settings")
	admin.GET("", h.GetAdmin)
	admin.PUT("", h.Save)
}

func (h *ShortcutSettingsHandler) Get(c *gin.Context) {
	result, err := h.service.Get()
	if err != nil {
		response.Error(c, 500, "读取快捷键配置失败")
		return
	}
	response.Success(c, result)
}

func (h *ShortcutSettingsHandler) GetAdmin(c *gin.Context) {
	result, err := h.service.GetAdmin(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 403, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *ShortcutSettingsHandler) Save(c *gin.Context) {
	var req dto.SaveShortcutSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "快捷键配置参数错误")
		return
	}
	result, err := h.service.Save(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}
