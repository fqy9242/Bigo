package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type GradingRuleHandler struct {
	service *service.GradingRuleService
}

func NewGradingRuleHandler() *GradingRuleHandler {
	return &GradingRuleHandler{service: service.DefaultGradingRuleService}
}

func (h *GradingRuleHandler) RegisterRoutes(r *gin.RouterGroup) {
	group := r.Group("/grading-rules")
	group.GET("", h.List)
	group.POST("", h.Create)
	group.PUT("/:ruleId", h.Update)
	group.DELETE("/:ruleId", h.Delete)
}

func (h *GradingRuleHandler) List(c *gin.Context) {
	result, err := h.service.List(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *GradingRuleHandler) Create(c *gin.Context) {
	var req dto.SaveGradingRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.Create(c.GetInt64("userID"), req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *GradingRuleHandler) Update(c *gin.Context) {
	ruleID, err := strconv.ParseInt(c.Param("ruleId"), 10, 64)
	if err != nil || ruleID <= 0 {
		response.Error(c, 400, "参数错误")
		return
	}
	var req dto.SaveGradingRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}
	result, err := h.service.Update(c.GetInt64("userID"), ruleID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *GradingRuleHandler) Delete(c *gin.Context) {
	ruleID, err := strconv.ParseInt(c.Param("ruleId"), 10, 64)
	if err != nil || ruleID <= 0 {
		response.Error(c, 400, "参数错误")
		return
	}
	if err := h.service.Delete(c.GetInt64("userID"), ruleID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, true)
}
