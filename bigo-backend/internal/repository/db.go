package repository

import (
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"bigo-backend-go/internal/model"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB(dsn string) {
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // Slow SQL threshold
			LogLevel:                  logger.Info, // Log level
			IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
			Colorful:                  true,        // Disable color
		},
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}

	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db

	// 自动迁移表结构 (这里可以手动控制或按需迁移)
	autoMigrate()
}

func autoMigrate() {
	err := DB.AutoMigrate(
		&model.UserAccount{},
		&model.AuthTokenSession{},
		&model.SysRole{},
		&model.SysPermission{},
		&model.SysUserRole{},
		&model.SysRolePermission{},
		&model.AiChatSession{},
		&model.AiChatMessage{},
		&model.QuestionBank{},
		&model.QuestionBankTag{},
		&model.QuestionItem{},
		&model.UserBadge{},
		&model.UserStudyDaily{},
	)
	if err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	log.Println("Database migration completed.")
}
