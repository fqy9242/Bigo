package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type PaperGradeTaskHandler struct {
	service *service.PaperGradeTaskService
}

func NewPaperGradeTaskHandler() *PaperGradeTaskHandler {
	return &PaperGradeTaskHandler{service.DefaultPaperGradeTaskService}
}

func (h *PaperGradeTaskHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/papers/:paperId/grade-tasks", h.Submit)
	r.POST("/paper-grades/:gradeId/regrade-tasks", h.Regrade)
	r.GET("/paper-grade-tasks", h.List)
	r.GET("/paper-grade-tasks/:taskId", h.Detail)
	r.GET("/paper-grade-tasks/:taskId/images/:imageId", h.Image)
	r.POST("/paper-grade-tasks/:taskId/retry", h.Retry)
}

func (h *PaperGradeTaskHandler) Submit(c *gin.Context) {
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 70<<20)
	form, err := c.MultipartForm()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "上传答卷图片失败，请保持页面打开直到上传完成")
		return
	}
	task, err := h.service.Submit(c.GetInt64("userID"), paperID,
		strings.EqualFold(strings.TrimSpace(c.PostForm("confirmExternalAI")), "true"), form.File["answerImages"], c.GetHeader("Idempotency-Key"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, task)
}

func (h *PaperGradeTaskHandler) Regrade(c *gin.Context) {
	gradeID, ok := positivePathID(c, "gradeId")
	if !ok {
		return
	}
	var req dto.PaperRegradeRequest
	if c.ShouldBindJSON(&req) != nil {
		response.Error(c, http.StatusBadRequest, "重新阅卷请求格式错误")
		return
	}
	task, err := h.service.SubmitRegrade(c.GetInt64("userID"), gradeID, req.ConfirmExternalAI, c.GetHeader("Idempotency-Key"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, task)
}

func (h *PaperGradeTaskHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"), queryInt64(c, "paperId"), queryInt(c, "page"), queryInt(c, "pageSize"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "加载后台阅卷任务失败")
		return
	}
	response.Success(c, result)
}

func (h *PaperGradeTaskHandler) Detail(c *gin.Context) {
	taskID, ok := positivePathID(c, "taskId")
	if !ok {
		return
	}
	result, err := h.service.Detail(c.GetInt64("userID"), taskID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperGradeTaskHandler) Image(c *gin.Context) {
	taskID, ok := positivePathID(c, "taskId")
	if !ok {
		return
	}
	imageID, ok := positivePathID(c, "imageId")
	if !ok {
		return
	}
	image, body, err := h.service.OpenImage(c.GetInt64("userID"), taskID, int(imageID))
	if err != nil {
		response.Error(c, http.StatusNotFound, "保存的答卷图片暂时无法读取")
		return
	}
	defer body.Close()
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=answer-page; filename*=UTF-8''%s", url.PathEscape(image.OriginalName)))
	c.Header("Cache-Control", "private, max-age=300")
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, image.SizeBytes, image.ContentType, body, nil)
}

func (h *PaperGradeTaskHandler) Retry(c *gin.Context) {
	taskID, ok := positivePathID(c, "taskId")
	if !ok {
		return
	}
	var req dto.PaperRegradeRequest
	if c.ShouldBindJSON(&req) != nil {
		response.Error(c, http.StatusBadRequest, "重试请求格式错误")
		return
	}
	result, err := h.service.Retry(c.GetInt64("userID"), taskID, req.ConfirmExternalAI)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, result)
}
