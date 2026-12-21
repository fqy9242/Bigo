package handler

import (
	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/service"
	"bigo-backend-go/pkg/response"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: service.DefaultAuthService,
	}
}

func (h *AuthHandler) RegisterRoutes(r *gin.RouterGroup) {
	NewAuthRecoveryHandler().RegisterPublicRoutes(r)
	authGroup := r.Group("/auth")
	{
		authGroup.POST("/login", h.Login)
		authGroup.POST("/register", h.Register)
		// /me 需要 token 保护，在主路由注册时使用中间件
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.authService.Login(req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, res)
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	res, err := h.authService.Register(req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, res)
}

func (h *AuthHandler) Me(c *gin.Context) {
	result, err := h.authService.CurrentUser(c.GetInt64("userID"))
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, result)
}
