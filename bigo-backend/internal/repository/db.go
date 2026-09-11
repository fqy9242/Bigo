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
		&model.UserWrongQuestionBookmark{},
		&model.QuestionNote{},
		&model.PaperExam{},
		&model.PaperGrade{},
		&model.UserBadge{},
		&model.UserStudyDaily{},
	)
	if err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	log.Println("Database migration completed.")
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
