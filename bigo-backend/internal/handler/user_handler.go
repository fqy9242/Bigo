package handler

import (
	"github.com/gin-gonic/gin"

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
		userGroup.GET("/profile", h.Profile)
		userGroup.GET("/stats/analysis", h.StatsAnalysis)
	}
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

func (h *UserHandler) StatsAnalysis(c *gin.Context) {
	userID := c.GetInt64("userID")
	res, err := h.userService.GetStatsAnalysis(userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, res)
}
