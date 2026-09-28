package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type PaperGradeHandler struct {
	service *service.PaperGradeHistoryService
}

func NewPaperGradeHandler() *PaperGradeHandler {
	return &PaperGradeHandler{service: service.DefaultPaperGradeHistoryService}
}

func (h *PaperGradeHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/paper-grades")
	{
		group.GET("", h.List)
		group.GET("/:gradeId", h.Detail)
		group.GET("/:gradeId/images/:imageId", h.Image)
		group.POST("/:gradeId/regrade", h.Regrade)
		group.DELETE("/:gradeId", h.Delete)
	}
}

func (h *PaperGradeHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"), service.PaperGradeHistoryFilter{
		SourceType: c.Query("sourceType"),
		SourceID:   queryInt64(c, "sourceId"),
		BankID:     queryInt64(c, "bankId"),
		PaperID:    queryInt64(c, "paperId"),
		Page:       queryInt(c, "page"),
		PageSize:   queryInt(c, "pageSize"),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperGradeHandler) Detail(c *gin.Context) {
	gradeID, ok := positivePathID(c, "gradeId")
	if !ok {
		return
	}
	result, err := h.service.Detail(c.GetInt64("userID"), gradeID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperGradeHandler) Image(c *gin.Context) {
	gradeID, ok := positivePathID(c, "gradeId")
	if !ok {
		return
	}
	imageID, ok := positivePathID(c, "imageId")
	if !ok {
		return
	}
	image, body, err := h.service.OpenImage(c.GetInt64("userID"), gradeID, imageID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	defer body.Close()
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=answer-page; filename*=UTF-8''%s", url.PathEscape(image.OriginalName)))
	c.Header("Cache-Control", "private, max-age=300")
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, image.SizeBytes, image.ContentType, body, nil)
}

func (h *PaperGradeHandler) Regrade(c *gin.Context) {
	gradeID, ok := positivePathID(c, "gradeId")
	if !ok {
		return
	}
	var req dto.PaperRegradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "重新阅卷请求格式错误")
		return
	}
	result, err := h.service.Regrade(
		c.Request.Context(),
		c.GetInt64("userID"),
		gradeID,
		req.ConfirmExternalAI,
	)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperGradeHandler) Delete(c *gin.Context) {
	gradeID, ok := positivePathID(c, "gradeId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.GetInt64("userID"), gradeID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, true)
}

func queryInt64(c *gin.Context, key string) int64 {
	value, _ := strconv.ParseInt(c.Query(key), 10, 64)
	return value
}

func queryInt(c *gin.Context, key string) int {
	value, _ := strconv.Atoi(c.Query(key))
	return value
}
