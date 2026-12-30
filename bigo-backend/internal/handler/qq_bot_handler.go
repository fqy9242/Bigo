package handler

import (
	"context"
	"io"
	"net/http"
	"time"

	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
	"github.com/gin-gonic/gin"
)

type QQBotHandler struct{ bot *service.QQBotService }

func NewQQBotHandler() *QQBotHandler { return &QQBotHandler{service.DefaultQQBot} }

func (h *QQBotHandler) RegisterWebhook(public *gin.RouterGroup) {
	public.POST("/qq-bot/webhook", func(c *gin.Context) {
		body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10))
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		status, result := h.bot.Webhook(c.Request.Header, body)
		if result == nil {
			c.Status(status)
			return
		}
		c.JSON(status, result)
	})
}

func (h *QQBotHandler) RegisterRoutes(auth *gin.RouterGroup) {
	g := auth.Group("/qq-bot", func(c *gin.Context) {
		if c.GetInt64("userID") <= 0 {
			response.AuthError(c, "请先登录")
			c.Abort()
			return
		}
		c.Header("Cache-Control", "private, no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8<<10)
		c.Next()
	})
	g.GET("/settings", func(c *gin.Context) {
		data, err := h.bot.Settings(c.GetInt64("userID"))
		if err != nil {
			response.Error(c, 403, err.Error())
			return
		}
		response.Success(c, data)
	})
	g.PUT("/settings", h.save(false))
	g.POST("/settings/test", h.save(true))
	g.GET("/binding", func(c *gin.Context) {
		data, err := h.bot.Status(c.GetInt64("userID"))
		if err != nil {
			response.Error(c, 400, err.Error())
			return
		}
		response.Success(c, data)
	})
	g.POST("/binding/code", func(c *gin.Context) {
		code, err := h.bot.NewCode(c.GetInt64("userID"))
		if err != nil {
			response.Error(c, 400, err.Error())
			return
		}
		response.Success(c, gin.H{"code": code, "expiresIn": 300})
	})
	g.DELETE("/binding", func(c *gin.Context) {
		qqResult(c, h.bot.Unbind(c.GetInt64("userID")))
	})
	g.PUT("/binding", func(c *gin.Context) {
		var req struct {
			PDF    *bool `json:"dailyPdf" binding:"required"`
			Digest *bool `json:"dailyDigest" binding:"required"`
		}
		if c.ShouldBindJSON(&req) != nil {
			response.Error(c, 400, "请确认复习卷和早报设置")
			return
		}
		qqResult(c, h.bot.Preferences(c.GetInt64("userID"), *req.PDF, *req.Digest))
	})
	g.POST("/binding/test", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
		defer cancel()
		qqResult(c, h.bot.TestPush(ctx, c.GetInt64("userID")))
	})
}
func (h *QQBotHandler) save(test bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req service.QQSaveSettings
		if c.ShouldBindJSON(&req) != nil {
			response.Error(c, 400, "请检查机器人配置")
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		data, err := h.bot.SaveSettings(ctx, c.GetInt64("userID"), req, test)
		if err != nil {
			response.Error(c, 400, err.Error())
			return
		}
		response.Success(c, data)
	}
}
func qqResult(c *gin.Context, err error) {
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}
