package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/handler"
	"bigo-backend-go/internal/middleware"
	"bigo-backend-go/internal/repository"
	"bigo-backend-go/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log.Printf(
		"AI chat config: model=%s base_url=%s api_key=%s",
		cfg.AI.Chat.Model,
		cfg.AI.Chat.BaseURL,
		cfg.AI.Chat.MaskedAPIKey(),
	)
	log.Printf(
		"AI multimodal config: model=%s base_url=%s api_key=%s",
		cfg.AI.Multimodal.Model,
		cfg.AI.Multimodal.BaseURL,
		cfg.AI.Multimodal.MaskedAPIKey(),
	)

	repository.InitDB(cfg.Database)

	// 初始化 AI 模块
	if err := service.InitAiService(cfg.AI); err != nil {
		log.Fatalf("Failed to init AI service: %v", err)
	}
	service.InitStorageService(cfg.Storage)
	service.InitReminderService(cfg.Email)
	service.DefaultReminderService.Start()

	r := gin.Default()

	// 注册跨域等基础中间件
	r.Use(middleware.Cors())

	// API 路由组
	apiV1 := r.Group("/api/v1")
	{
		// 注册认证路由 (开放)
		authHandler := handler.NewAuthHandler()
		authHandler.RegisterRoutes(apiV1)

		// 需要 Token 认证的路由组
		protectedV1 := apiV1.Group("")
		protectedV1.Use(middleware.JWTAuthMiddleware())
		{
			// 测试自身信息
			protectedV1.GET("/auth/me", func(c *gin.Context) {
				userID := c.GetInt64("userID")
				c.JSON(200, gin.H{
					"code":    200,
					"message": "success",
					"data": gin.H{
						"userId": userID,
					},
				})
			})

			// 注册用户路由
			userHandler := handler.NewUserHandler()
			userHandler.RegisterRoutes(protectedV1)

			// 注册 AI 路由
			aiHandler := handler.NewAiHandler()
			aiHandler.RegisterRoutes(protectedV1)

			// 注册上传路由
			uploadHandler := handler.NewUploadHandler()
			uploadHandler.RegisterRoutes(protectedV1)

			// 注册题库路由
			bankHandler := handler.NewBankHandler()
			bankHandler.RegisterRoutes(protectedV1)

			// 注册 AI 阅卷规则管理路由
			gradingRuleHandler := handler.NewGradingRuleHandler()
			gradingRuleHandler.RegisterRoutes(protectedV1)

			wrongBookHandler := handler.NewWrongBookHandler()
			wrongBookHandler.RegisterRoutes(protectedV1)

			driveHandler := handler.NewDriveHandler()
			driveHandler.RegisterRoutes(protectedV1)
		}
	}

	addr := cfg.Server.Address()
	log.Printf("Starting server on %s...", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
