package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type MemoryCardHandler struct {
	cards *service.MemoryCardService
}

func NewMemoryCardHandler() *MemoryCardHandler {
	return &MemoryCardHandler{cards: service.DefaultMemoryCardService}
}

func (h *MemoryCardHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/memory-cards", func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		if c.GetInt64("userID") <= 0 {
			response.AuthError(c, "请先登录")
			c.Abort()
			return
		}
		c.Next()
	})
	group.GET("/summary", h.Summary)
	group.GET("", h.List)
	group.POST("", h.Save)
	group.PUT("/:cardId", h.Save)
	group.POST("/:cardId/review", h.Review)
	group.DELETE("/:cardId", h.Delete)
}

func memoryResponse(c *gin.Context, data any, err error) {
	if err == nil {
		response.Success(c, data)
		return
	}
	code := 400
	switch {
	case errors.Is(err, service.ErrMemoryCardConflict):
		code = 409
	case errors.Is(err, service.ErrMemoryCardStorage):
		code = 500
	case errors.Is(err, service.ErrMemoryCardAI):
		code = 502
	}
	response.Error(c, code, err.Error())
}

func (h *MemoryCardHandler) Summary(c *gin.Context) {
	summary, err := h.cards.Summary(c.GetInt64("userID"))
	memoryResponse(c, summary, err)
}

func (h *MemoryCardHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	cards, err := h.cards.List(c.GetInt64("userID"), c.DefaultQuery("scope", "all"), c.Query("search"), page)
	memoryResponse(c, cards, err)
}

func (h *MemoryCardHandler) Save(c *gin.Context) {
	var id int64
	if c.Request.Method == http.MethodPut {
		var ok bool
		id, ok = positivePathID(c, "cardId")
		if !ok {
			return
		}
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var req dto.SaveMemoryCardRequest
	if c.ShouldBindJSON(&req) != nil {
		response.Error(c, 400, "请检查卡片内容和复习间隔")
		return
	}
	card, err := h.cards.Save(c.Request.Context(), c.GetInt64("userID"), id, req)
	memoryResponse(c, card, err)
}

func (h *MemoryCardHandler) Review(c *gin.Context) {
	id, ok := positivePathID(c, "cardId")
	if !ok {
		return
	}
	var req dto.ReviewMemoryCardRequest
	if c.ShouldBindJSON(&req) != nil {
		response.Error(c, 400, "请为当前卡片选择掌握或未掌握")
		return
	}
	card, err := h.cards.Review(c.GetInt64("userID"), id, req)
	memoryResponse(c, card, err)
}

func (h *MemoryCardHandler) Delete(c *gin.Context) {
	id, ok := positivePathID(c, "cardId")
	if !ok {
		return
	}
	revision, _ := strconv.ParseInt(c.Query("revision"), 10, 64)
	err := h.cards.Delete(c.GetInt64("userID"), id, revision)
	memoryResponse(c, true, err)
}
