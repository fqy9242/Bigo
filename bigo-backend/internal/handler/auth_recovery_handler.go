package handler

import (
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

type AuthRecoveryHandler struct{ service *service.AuthRecoveryService }

func NewAuthRecoveryHandler() *AuthRecoveryHandler {
	return &AuthRecoveryHandler{service.DefaultAuthRecoveryService}
}
func (h *AuthRecoveryHandler) RegisterPublicRoutes(r *gin.RouterGroup) {
	r.POST("/auth/password-reset/request", h.RequestReset)
	r.POST("/auth/password-reset/confirm", h.Reset)
}
func (h *AuthRecoveryHandler) RegisterProtectedRoutes(r *gin.RouterGroup) {
	r.GET("/auth/security", h.Security)
	r.POST("/auth/recovery-email/request", h.RequestBind)
	r.POST("/auth/recovery-email/confirm", h.Bind)
	r.POST("/auth/change-password", h.ChangePassword)
}
func (h *AuthRecoveryHandler) Security(c *gin.Context) {
	result, err := h.service.Security(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}
func (h *AuthRecoveryHandler) RequestReset(c *gin.Context) { h.request(c, 0) }
func (h *AuthRecoveryHandler) RequestBind(c *gin.Context) {
	if c.GetInt64("userID") <= 0 {
		response.AuthError(c, "请先登录")
		return
	}
	h.request(c, c.GetInt64("userID"))
}
func (h *AuthRecoveryHandler) request(c *gin.Context, userID int64) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var req dto.RecoveryCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请求格式错误")
		return
	}
	result, err := h.service.Request(userID, req, c.RemoteIP())
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, result)
}
func (h *AuthRecoveryHandler) Reset(c *gin.Context) { h.confirm(c, 0) }
func (h *AuthRecoveryHandler) Bind(c *gin.Context) {
	if c.GetInt64("userID") <= 0 {
		response.AuthError(c, "请先登录")
		return
	}
	h.confirm(c, c.GetInt64("userID"))
}
func (h *AuthRecoveryHandler) confirm(c *gin.Context, userID int64) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var req dto.ConfirmRecoveryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请求格式错误")
		return
	}
	if err := h.service.Confirm(userID, req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}
func (h *AuthRecoveryHandler) ChangePassword(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "请求格式错误")
		return
	}
	if err := h.service.ChangePassword(c.GetInt64("userID"), req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, true)
}
