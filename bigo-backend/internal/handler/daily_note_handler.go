package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type DailyNoteHandler struct {
	service *service.DailyNoteService
}

func NewDailyNoteHandler() *DailyNoteHandler {
	return &DailyNoteHandler{service: service.DefaultDailyNoteService}
}

func (h *DailyNoteHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/daily-notes")
	{
		group.GET("", h.List)
		group.POST("", h.Create)
		group.PUT("/:noteId", h.Update)
		group.DELETE("/:noteId", h.Delete)
	}
}

func (h *DailyNoteHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"), c.Query("date"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyNoteHandler) Create(c *gin.Context) {
	var req dto.SaveDailyNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请填写完整的笔记信息")
		return
	}
	result, err := h.service.Create(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyNoteHandler) Update(c *gin.Context) {
	noteID, ok := positivePathID(c, "noteId")
	if !ok {
		return
	}
	var req dto.SaveDailyNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请填写完整的笔记信息")
		return
	}
	result, err := h.service.Update(c.GetInt64("userID"), noteID, req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *DailyNoteHandler) Delete(c *gin.Context) {
	noteID, ok := positivePathID(c, "noteId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.GetInt64("userID"), noteID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}
