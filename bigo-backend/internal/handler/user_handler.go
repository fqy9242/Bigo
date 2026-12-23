package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.DefaultUserService,
	}
}

func (h *UserHandler) RegisterRoutes(r *gin.RouterGroup) {
	userGroup := r.Group("/user")
	{
		userGroup.GET("/home/stats", h.HomeStats)
		userGroup.GET("/home/countdown", h.HomeCountdown)
		userGroup.PUT("/home/countdown", h.SaveHomeCountdown)
		userGroup.DELETE("/home/countdown", h.ResetHomeCountdown)
		userGroup.POST("/study-time", h.RecordStudyTime)
		userGroup.GET("/profile", h.Profile)
		userGroup.PUT("/profile", h.UpdateProfile)
		userGroup.GET("/stats/analysis", h.StatsAnalysis)
	}
}

func (h *UserHandler) RecordStudyTime(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req dto.RecordStudyTimeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "学习时长参数错误")
		return
	}
	if req.DurationSeconds <= 0 {
		response.Error(c, 400, "学习时长参数错误")
		return
	}
	res, err := h.userService.RecordStudyTime(userID, req.DurationSeconds)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) HomeStats(c *gin.Context) {
	userID := c.GetInt64("userID")
	res, err := h.userService.GetHomeStats(userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) Profile(c *gin.Context) {
	userID := c.GetInt64("userID")
	res, err := h.userService.GetProfile(userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt64("userID")
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请求参数错误")
		return
	}
	res, err := h.userService.UpdateProfile(userID, req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) StatsAnalysis(c *gin.Context) {
	userID := c.GetInt64("userID")
	res, err := h.userService.GetStatsAnalysis(userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}
