package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type PaperManagementHandler struct {
	service *service.PaperManagementService
}

func NewPaperManagementHandler() *PaperManagementHandler {
	return &PaperManagementHandler{service: service.DefaultPaperManagementService}
}

func (h *PaperManagementHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/papers")
	{
		group.GET("", h.List)
		group.POST("/delete-all", h.DeleteAll)
		group.GET("/:paperId", h.Detail)
		group.GET("/:paperId/pdf", h.Download)
		group.POST("/:paperId/grade", h.Grade)
		group.GET("/:paperId/manual-grade", h.ManualGradeForm)
		group.POST("/:paperId/manual-grade", h.ManualGrade)
		group.DELETE("/:paperId", h.Delete)
	}
}

func (h *PaperManagementHandler) DeleteAll(c *gin.Context) {
	var req dto.ConfirmBulkDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil || !req.Confirm {
		response.Error(c, 400, "请先确认删除全部试卷")
		return
	}
	result, err := h.service.DeleteAll(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperManagementHandler) ManualGradeForm(c *gin.Context) {
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	result, err := h.service.ManualGradeForm(c.GetInt64("userID"), paperID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperManagementHandler) ManualGrade(c *gin.Context) {
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var req dto.ManualPaperGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请完整标记每题的对错后再保存")
		return
	}
	result, err := h.service.ManualGrade(c.GetInt64("userID"), paperID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperManagementHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"), service.PaperListFilter{
		Keyword:    c.Query("keyword"),
		SourceType: c.Query("sourceType"),
		Status:     c.Query("status"),
		Page:       queryInt(c, "page"),
		PageSize:   queryInt(c, "pageSize"),
	})
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperManagementHandler) Detail(c *gin.Context) {
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	result, err := h.service.Detail(c.GetInt64("userID"), paperID)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperManagementHandler) Download(c *gin.Context) {
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	data, filename, err := h.service.Download(c.GetInt64("userID"), paperID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
	c.Data(http.StatusOK, "application/pdf", data)
}

func (h *PaperManagementHandler) Grade(c *gin.Context) {
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 70<<20)
	form, err := c.MultipartForm()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "上传答卷图片失败")
		return
	}
	confirmExternalAI := strings.EqualFold(strings.TrimSpace(c.PostForm("confirmExternalAI")), "true")
	result, err := h.service.Grade(
		c.Request.Context(),
		c.GetInt64("userID"),
		paperID,
		confirmExternalAI,
		form.File["answerImages"],
	)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *PaperManagementHandler) Delete(c *gin.Context) {
	paperID, ok := positivePathID(c, "paperId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.GetInt64("userID"), paperID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(c, true)
}
