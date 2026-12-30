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
	repository.InitDB(cfg.Database)
	service.DefaultTranslationService.Initialize(cfg.Email.EncryptionKey)
	if err := service.DefaultDriveSettingsService.Initialize(); err != nil {
		log.Printf("Failed to load drive settings, using defaults: %v", err)
		service.DefaultDriveSettingsService.Apply(service.DefaultMaxLearningDriveFileBytes, service.DefaultLearningDriveQuotaBytes)
	}

	// 初始化 AI 模块，数据库中的后台配置优先于环境变量。
	effectiveAI, err := service.DefaultAISettingsService.Initialize(cfg.AI, cfg.Email.EncryptionKey)
	if err != nil {
		log.Printf("Failed to load database AI settings, using environment config: %v", err)
		effectiveAI = cfg.AI
	}
	if err := service.InitAiService(effectiveAI); err != nil {
		log.Fatalf("Failed to init AI service: %v", err)
	}
	log.Printf(
		"Effective AI chat config: model=%s base_url=%s api_key=%s",
		effectiveAI.Chat.Model,
		effectiveAI.Chat.BaseURL,
		effectiveAI.Chat.MaskedAPIKey(),
	)
	log.Printf(
		"Effective AI multimodal config: model=%s base_url=%s api_key=%s",
		effectiveAI.Multimodal.Model,
		effectiveAI.Multimodal.BaseURL,
		effectiveAI.Multimodal.MaskedAPIKey(),
	)
	service.InitStorageService(cfg.Storage)
	if repaired, err := service.RepairStoredObjectivePaperGrades(); err != nil {
		log.Printf("Stored objective grade repair failed: %v", err)
	} else {
		log.Printf("Stored objective grades repaired: %d", repaired)
	}
	service.DefaultPaperGradeTaskService.Start()
	service.InitReminderService(cfg.Email)
	service.DefaultQQBot.Start(cfg.Email.EncryptionKey)
	service.DefaultWeixinBot.Start(cfg.Email.EncryptionKey)
	service.DefaultReminderService.Start()
	service.DefaultTodoService.StartReminderWorker()
	service.DefaultDataBackupService.Start()

	r := gin.Default()

	// 注册跨域等基础中间件
	r.Use(middleware.Cors())

	// API 路由组
	apiV1 := r.Group("/api/v1")
	{
		// 注册认证路由 (开放)
		authHandler := handler.NewAuthHandler()
		authHandler.RegisterRoutes(apiV1)
		qqBot := handler.NewQQBotHandler()
		qqBot.RegisterWebhook(apiV1)

		// 需要 Token 认证的路由组
		protectedV1 := apiV1.Group("")
		protectedV1.Use(middleware.JWTAuthMiddleware())
		{
			protectedV1.GET("/auth/me", authHandler.Me)
			qqBot.RegisterRoutes(protectedV1)
			handler.RegisterWeixinBotRoutes(protectedV1)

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
			handler.NewAuthRecoveryHandler().RegisterProtectedRoutes(protectedV1)
			bankHandler.RegisterRoutes(protectedV1)

			paperManagementHandler := handler.NewPaperManagementHandler()
			paperManagementHandler.RegisterRoutes(protectedV1)

			paperGradeHandler := handler.NewPaperGradeHandler()
			paperGradeHandler.RegisterRoutes(protectedV1)

			paperGradeTaskHandler := handler.NewPaperGradeTaskHandler()
			paperGradeTaskHandler.RegisterRoutes(protectedV1)

			// 注册 AI 阅卷规则管理路由
			gradingRuleHandler := handler.NewGradingRuleHandler()
			gradingRuleHandler.RegisterRoutes(protectedV1)

			wrongBookHandler := handler.NewWrongBookHandler()
			wrongBookHandler.RegisterRoutes(protectedV1)

			driveHandler := handler.NewDriveHandler()
			driveHandler.RegisterRoutes(protectedV1)

			driveSettingsHandler := handler.NewDriveSettingsHandler()
			driveSettingsHandler.RegisterRoutes(protectedV1)

			dailyNoteHandler := handler.NewDailyNoteHandler()
			dailyNoteHandler.RegisterRoutes(protectedV1)

			todoHandler := handler.NewTodoHandler()
			todoHandler.RegisterRoutes(protectedV1)

			handler.NewMemoryCardHandler().RegisterRoutes(protectedV1)

			studyPlanHandler := handler.NewStudyPlanHandler()
			studyPlanHandler.RegisterRoutes(protectedV1)

			dailyQuestionHandler := handler.NewDailyQuestionHandler()
			dailyQuestionHandler.RegisterRoutes(protectedV1)

			translationHandler := handler.NewTranslationHandler()
			translationHandler.RegisterRoutes(protectedV1)

			shortcutSettingsHandler := handler.NewShortcutSettingsHandler()
			shortcutSettingsHandler.RegisterRoutes(protectedV1)

			emailSettingsHandler := handler.NewEmailSettingsHandler()
			emailSettingsHandler.RegisterRoutes(protectedV1)

			aiSettingsHandler := handler.NewAISettingsHandler()
			aiSettingsHandler.RegisterRoutes(protectedV1)
		}
	}

	addr := cfg.Server.Address()
	log.Printf("Starting server on %s...", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
