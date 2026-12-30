package handler

import (
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

func RegisterWeixinBotRoutes(auth *gin.RouterGroup) {
	bot := service.DefaultWeixinBot
	g := auth.Group("/weixin-bot", func(c *gin.Context) {
		if c.GetInt64("userID") <= 0 {
			response.AuthError(c, "请先登录")
			c.Abort()
			return
		}
		c.Header("Cache-Control", "private, no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		c.Next()
	})
	g.GET("/binding", func(c *gin.Context) {
		status, err := bot.Status(c.GetInt64("userID"))
		if err != nil {
			response.Error(c, 500, err.Error())
			return
		}
		response.Success(c, status)
	})
	g.POST("/qr", func(c *gin.Context) {
		data, err := bot.NewQR(c.Request.Context(), c.GetInt64("userID"))
		if err != nil {
			response.Error(c, 400, err.Error())
			return
		}
		response.Success(c, data)
	})
	g.POST("/qr/status", func(c *gin.Context) {
		var req struct {
			ID  string `json:"loginId" binding:"required"`
			PIN string `json:"pin"`
		}
		if c.ShouldBindJSON(&req) != nil {
			response.Error(c, 400, "请刷新绑定二维码")
			return
		}
		status, err := bot.CheckQR(c.Request.Context(), c.GetInt64("userID"), req.ID, req.PIN)
		if err != nil {
			response.Error(c, 400, err.Error())
			return
		}
		response.Success(c, gin.H{"status": status})
	})
	g.DELETE("/binding", func(c *gin.Context) {
		if err := bot.Unbind(c.GetInt64("userID")); err != nil {
			response.Error(c, 400, err.Error())
			return
		}
		response.Success(c, true)
	})
}
