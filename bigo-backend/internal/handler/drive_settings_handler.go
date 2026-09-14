package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type DriveSettingsHandler struct {
	service *service.DriveSettingsService
}

func NewDriveSettingsHandler() *DriveSettingsHandler {
	return &DriveSettingsHandler{service: service.DefaultDriveSettingsService}
}

func (h *DriveSettingsHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/admin/drive-settings")
	group.GET("", h.Get)
	group.PUT("", h.Save)
}

func (h *DriveSettingsHandler) Get(c *gin.Context) {
	result, err := h.service.Get(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 403, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DriveSettingsHandler) Save(c *gin.Context) {
	var req dto.SaveDriveSettingRequest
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
