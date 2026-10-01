package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler() *TodoHandler {
	return &TodoHandler{service: service.DefaultTodoService}
}

func (h *TodoHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/todos")
	{
		group.GET("", h.List)
		group.POST("", h.Create)
		group.PUT("/:todoId", h.Update)
		group.PATCH("/:todoId/status", h.UpdateStatus)
		group.DELETE("/:todoId", h.Delete)
	}
}

func (h *TodoHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"), c.Query("status"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *TodoHandler) Create(c *gin.Context) {
	var req dto.SaveTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请填写完整的待办信息")
		return
	}
	result, err := h.service.Create(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *TodoHandler) Update(c *gin.Context) {
	todoID, ok := positivePathID(c, "todoId")
	if !ok {
		return
	}
	var req dto.SaveTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请填写完整的待办信息")
		return
	}
	result, err := h.service.Update(c.GetInt64("userID"), todoID, req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *TodoHandler) UpdateStatus(c *gin.Context) {
	todoID, ok := positivePathID(c, "todoId")
	if !ok {
		return
	}
	var req dto.UpdateTodoStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请选择待办状态")
		return
	}
	result, err := h.service.UpdateStatus(c.GetInt64("userID"), todoID, req.Status)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *TodoHandler) Delete(c *gin.Context) {
	todoID, ok := positivePathID(c, "todoId")
	if !ok {
		return
	}
	if err := h.service.Delete(c.GetInt64("userID"), todoID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}
