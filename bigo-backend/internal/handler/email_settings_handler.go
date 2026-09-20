package handler

import (
	"strconv"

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
	group.POST("/backup-now", h.BackupNow)
	group.GET("/backups", h.ListBackups)
	group.GET("/backups/:backupId/download", h.DownloadBackup)
}

func (h *EmailSettingsHandler) ListBackups(c *gin.Context) {
	result, err := service.DefaultDataBackupService.List(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 403, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *EmailSettingsHandler) DownloadBackup(c *gin.Context) {
	backupID, err := strconv.ParseInt(c.Param("backupId"), 10, 64)
	if err != nil || backupID <= 0 {
		response.Error(c, 400, "备份编号无效")
		return
	}
	run, body, err := service.DefaultDataBackupService.OpenDownload(c.GetInt64("userID"), backupID)
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}
	defer body.Close()
	c.Header("Content-Disposition", `attachment; filename="`+run.Filename+`"`)
	c.DataFromReader(200, run.FileSize, "application/gzip", body, nil)
}

func (h *EmailSettingsHandler) BackupNow(c *gin.Context) {
	if err := service.DefaultDataBackupService.SendNow(c.GetInt64("userID")); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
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
