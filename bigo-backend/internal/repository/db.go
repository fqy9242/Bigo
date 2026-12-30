package repository

import (
	"log"
	"os"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB(cfg config.DatabaseConfig) {
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // Slow SQL threshold
			LogLevel:                  parseLogLevel(cfg.LogLevel),
			IgnoreRecordNotFoundError: true, // Ignore ErrRecordNotFound error for logger
			Colorful:                  true, // Disable color
		},
	)

	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	connMaxLifetime, err := cfg.ConnMaxLifetimeDuration()
	if err != nil {
		log.Fatalf("invalid database config: %v", err)
	}
	sqlDB.SetConnMaxLifetime(connMaxLifetime)

	DB = db

	if cfg.AutoMigrate {
		autoMigrate()
	}
}

func autoMigrate() {
	err := DB.AutoMigrate(
		&model.UserAccount{},
		&model.AuthTokenSession{},
		&model.AuthRecoveryChallenge{},
		&model.CourseSubject{},
		&model.CourseCategory{},
		&model.SysRole{},
		&model.SysPermission{},
		&model.SysUserRole{},
		&model.SysRolePermission{},
		&model.AiChatSession{},
		&model.AiChatMessage{},
		&model.QuestionBank{},
		&model.QuestionBankTag{},
		&model.QuestionItem{},
		&model.UserQuestionProgress{},
		&model.UserQuestionAnswerRecord{},
		&model.UserWrongQuestionBookmark{},
		&model.WrongBook{},
		&model.WrongBookItem{},
		&model.WrongBookAIMessage{},
		&model.LearningDriveFile{},
		&model.DailyNote{},
		&model.TodoItem{},
		&model.MemoryCard{},
		&model.QQBotSetting{},
		&model.QQBotBinding{},
		&model.StudyBotEvent{},
		&model.QQBotDelivery{},
		&model.WeixinBinding{},
		&model.DailyQuestionConfig{},
		&model.DailyQuestionAssignment{},
		&model.SystemEmailSetting{},
		&model.SystemDataBackupRun{},
		&model.SystemAISetting{},
		&model.SystemAIProfile{},
		&model.SystemAIUsageSetting{},
		&model.SystemDriveSetting{},
		&model.SystemTranslationSetting{},
		&model.SystemShortcutSetting{},
		&model.QuestionNote{},
		&model.PaperExam{},
		&model.GradingRule{},
		&model.PaperGrade{},
		&model.PaperGradeImage{},
		&model.PaperGradeTask{},
		&model.UserBadge{},
		&model.UserStudyDaily{},
		&model.UserHomeCountdown{},
		&model.StudyPlan{},
	)
	if err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	seedDefaultGradingRules()
	log.Println("Database migration completed.")
}

func seedDefaultGradingRules() {
	defaults := []model.GradingRule{
		{
			Name:         "默认阅卷规则",
			Description:  "所有题型的基础评分边界与人工复核要求",
			QuestionType: "any",
			Priority:     0,
			Instruction:  "严格依据题干、参考答案和满分评分；不因措辞不同扣分，不得给出超过满分或低于 0 分的分数。答案无法识别、题号无法对应或关键信息含糊时给 0 分并明确提示人工复核，不得猜测学生作答。",
			Enabled:      true,
			BuiltIn:      true,
		},
		{
			Name:         "默认主观题分档规则",
			Description:  "问答题、算法题与综合题的通用分步评分规则",
			QuestionType: "open",
			Priority:     10,
			Instruction:  "开放题按核心结论、关键步骤、推导完整性和最终结果分步给分。方法与参考答案不同但逻辑正确时应正常得分；结论正确但缺少关键过程时不应直接给满分；局部错误只扣除受影响部分，不重复扣分。",
			Enabled:      true,
			BuiltIn:      true,
		},
		{
			Name:           "408 数据结构暴力解评分规则",
			Description:    "15 分数据结构算法题中，正确暴力解的分档标准",
			SubjectPattern: "数据结构",
			QuestionType:   "open",
			MinFullScore:   15,
			MaxFullScore:   15,
			Priority:       100,
			Instruction:    "当题目属于算法或程序设计且学生采用暴力解时：若算法逻辑、边界处理和结果没有实质错误，不因复杂度非最优而判零分；满分 15 分时给 10-13 分。只有核心思路正确或复杂度分析缺失时给 10-11 分，步骤完整、边界清晰且可正确执行时给 12-13 分。达到题目要求的较优复杂度且完整正确可给 14-15 分。若暴力解存在逻辑错误、遗漏情况或结果错误，仍应按实际错误扣分，不设置保底分。",
			Enabled:        true,
			BuiltIn:        true,
		},
	}

	for _, rule := range defaults {
		var count int64
		// Include soft-deleted rows so deleting a default rule remains intentional
		// instead of silently recreating it on the next application start.
		if err := DB.Unscoped().Model(&model.GradingRule{}).
			Where("owner_user_id = ? AND built_in = ? AND name = ?", 0, true, rule.Name).
			Count(&count).Error; err != nil {
			log.Printf("failed to check default grading rule %q: %v", rule.Name, err)
			continue
		}
		if count == 0 {
			if err := DB.Create(&rule).Error; err != nil {
				log.Printf("failed to seed default grading rule %q: %v", rule.Name, err)
			}
		}
	}
}

func parseLogLevel(value string) logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn", "warning":
		return logger.Warn
	default:
		return logger.Info
	}
}
