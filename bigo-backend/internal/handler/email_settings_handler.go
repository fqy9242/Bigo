package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type EmailSettingsHandler struct {
	service *service.EmailSettingsService
}

func NewEmailSettingsHandler() *EmailSettingsHandler {
	return &EmailSettingsHandler{service: service.DefaultEmailSettingsService}
}

func (h *EmailSettingsHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/admin/email-settings")
	group.GET("", h.Get)
	group.PUT("", h.Save)
	group.POST("/test", h.Test)
}

func (h *EmailSettingsHandler) Get(c *gin.Context) {
	result, err := h.service.Get(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 403, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *EmailSettingsHandler) Save(c *gin.Context) {
	var req dto.SaveEmailSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.Save(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *EmailSettingsHandler) Test(c *gin.Context) {
	var req dto.TestEmailSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请输入测试收件邮箱")
		return
	}
	if err := h.service.Test(c.GetInt64("userID"), req.Recipient); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}
