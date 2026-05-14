package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type UploadHandler struct {
	storageService *service.StorageService
}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{
		storageService: service.DefaultStorageService,
	}
}

func (h *UploadHandler) RegisterRoutes(r *gin.RouterGroup) {
	uploadGroup := r.Group("/uploads")
	{
		uploadGroup.POST("/images", h.UploadImage)
	}
}

func (h *UploadHandler) UploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20+1024)

	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, 400, "请上传图片")
		return
	}

	res, err := h.storageService.UploadImage(c.GetInt64("userID"), file)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}
