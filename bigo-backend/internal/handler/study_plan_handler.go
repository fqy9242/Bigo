package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
	"github.com/gin-gonic/gin"
)

type StudyPlanHandler struct{}

func NewStudyPlanHandler() *StudyPlanHandler { return &StudyPlanHandler{} }
func (h *StudyPlanHandler) RegisterRoutes(r *gin.RouterGroup) {
	g := r.Group("/study-plans", func(c *gin.Context) {
		if c.GetInt64("userID") <= 0 {
			response.AuthError(c, "请先登录")
			c.Abort()
			return
		}
		c.Next()
	})
	g.GET("", h.List)
	g.POST("", h.Create)
	g.POST("/import", h.Import)
	g.GET("/:planId", h.Get)
	g.GET("/:planId/images/:nodeId", h.Image)
	g.PUT("/:planId", h.Save)
	g.DELETE("/:planId", h.Delete)
}
func (h *StudyPlanHandler) Image(c *gin.Context) {
	id, ok := positivePathID(c, "planId")
	if !ok {
		return
	}
	data, contentType, err := service.DefaultStudyPlanService.Image(c.Request.Context(), c.GetInt64("userID"), id, c.Param("nodeId"))
	if err != nil {
		studyError(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, contentType, data)
}
func studyError(c *gin.Context, err error) {
	code := 400
	if errors.Is(err, service.ErrStudyPlanConflict) {
		code = 409
	}
	if errors.Is(err, service.ErrStudyPlanMissing) {
		code = 404
	}
	response.Error(c, code, err.Error())
}
func (h *StudyPlanHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "100"))
	r, e := service.DefaultStudyPlanService.List(c.GetInt64("userID"), page, size, c.Query("kind"), c.Query("date"))
	if e != nil {
		studyError(c, e)
		return
	}
	response.Success(c, r)
}
func (h *StudyPlanHandler) Get(c *gin.Context) {
	id, ok := positivePathID(c, "planId")
	if !ok {
		return
	}
	r, e := service.DefaultStudyPlanService.Get(c.GetInt64("userID"), id)
	if e != nil {
		studyError(c, e)
		return
	}
	response.Success(c, r)
}
func (h *StudyPlanHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
	var req dto.SaveStudyPlanRequest
	if c.ShouldBindJSON(&req) != nil {
		response.Error(c, 400, "规划文档格式错误或超过2MB")
		return
	}
	r, e := service.DefaultStudyPlanService.Create(c.GetInt64("userID"), req)
	if e != nil {
		studyError(c, e)
		return
	}
	response.Success(c, r)
}
func (h *StudyPlanHandler) Save(c *gin.Context) {
	id, ok := positivePathID(c, "planId")
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
	var req dto.SaveStudyPlanRequest
	if c.ShouldBindJSON(&req) != nil {
		response.Error(c, 400, "规划文档格式错误或超过2MB")
		return
	}
	r, e := service.DefaultStudyPlanService.Save(c.GetInt64("userID"), id, req)
	if e != nil {
		studyError(c, e)
		return
	}
	response.Success(c, r)
}
func (h *StudyPlanHandler) Delete(c *gin.Context) {
	id, ok := positivePathID(c, "planId")
	if !ok {
		return
	}
	revision, _ := strconv.ParseInt(c.Query("revision"), 10, 64)
	if e := service.DefaultStudyPlanService.Delete(c.GetInt64("userID"), id, revision); e != nil {
		studyError(c, e)
		return
	}
	response.Success(c, true)
}
func (h *StudyPlanHandler) Import(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 9<<20)
	file, e := c.FormFile("file")
	if e != nil || file.Size > 8<<20 {
		response.Error(c, 400, "请选择不超过8MB的XMind、FreeMind、JSON或Markdown文件")
		return
	}
	stream, e := file.Open()
	if e != nil {
		studyError(c, e)
		return
	}
	defer stream.Close()
	data, e := io.ReadAll(io.LimitReader(stream, (8<<20)+1))
	if e != nil || len(data) > 8<<20 {
		response.Error(c, 400, "文件读取失败或超过8MB")
		return
	}
	r, e := service.ParseStudyImport(file.Filename, data)
	if e != nil {
		studyError(c, e)
		return
	}
	response.Success(c, r)
}
