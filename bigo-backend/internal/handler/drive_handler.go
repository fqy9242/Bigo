package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type DriveHandler struct {
	service *service.DriveService
}

func NewDriveHandler() *DriveHandler {
	return &DriveHandler{service: service.DefaultDriveService}
}

func (h *DriveHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/drive")
	{
		group.GET("", h.List)
		group.POST("/files", h.Upload)
		group.GET("/files/:fileId/download", h.Download)
		group.DELETE("/files/:fileId", h.Delete)
	}
}

func (h *DriveHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DriveHandler) Upload(c *gin.Context) {
	maxFileBytes := service.DefaultDriveSettingsService.MaxFileBytes()
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxFileBytes+(1<<20),
	)
	file, err := c.FormFile("file")
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			response.Error(c, 400, fmt.Sprintf("单个文件不能超过 %dMB", maxFileBytes/(1<<20)))
			return
		}
		response.Error(c, 400, "请选择要上传的文件")
		return
	}
	result, err := h.service.Upload(c.GetInt64("userID"), file)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DriveHandler) Download(c *gin.Context) {
	fileID, ok := positivePathID(c, "fileId")
	if !ok {
		return
	}
	file, body, err := h.service.OpenDownload(c.GetInt64("userID"), fileID)
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}
	defer body.Close()
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=download; filename*=UTF-8''%s", url.PathEscape(file.OriginalName)))
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, file.SizeBytes, file.ContentType, body, nil)
}

func (h *DriveHandler) Delete(c *gin.Context) {
	fileID, ok := positivePathID(c, "fileId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.GetInt64("userID"), fileID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}
