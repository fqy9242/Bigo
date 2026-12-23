package handler

import (
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *UserHandler) HomeCountdown(c *gin.Context) {
	userID := c.GetInt64("userID")
	if userID <= 0 {
		response.AuthError(c, "请先登录")
		return
	}
	result, err := service.DefaultHomeCountdownService.Get(userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *UserHandler) SaveHomeCountdown(c *gin.Context) {
	userID := c.GetInt64("userID")
	if userID <= 0 {
		response.AuthError(c, "请先登录")
		return
	}
	var req dto.SaveHomeCountdownRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请填写倒计时设置并选择是否显示")
		return
	}
	result, err := service.DefaultHomeCountdownService.Save(userID, req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *UserHandler) ResetHomeCountdown(c *gin.Context) {
	userID := c.GetInt64("userID")
	if userID <= 0 {
		response.AuthError(c, "请先登录")
		return
	}
	result, err := service.DefaultHomeCountdownService.Reset(userID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}
