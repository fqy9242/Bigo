package model

import "time"

// UserAccount 对应 user_account 表
type UserAccount struct {
	BaseEntity
	ID             int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	Account        string  `gorm:"column:account;type:varchar(64);not null;uniqueIndex" json:"account"`
	Password       string  `gorm:"column:password;type:varchar(128);not null" json:"-"`
	RecoveryEmail  string  `gorm:"column:recovery_email;type:varchar(254);not null;default:''" json:"-"`
	Nickname       string  `gorm:"column:nickname;type:varchar(64);not null" json:"nickname"`
	AvatarURL      string  `gorm:"column:avatar_url;type:varchar(255)" json:"avatarUrl"`
	LevelNum       int     `gorm:"column:level_num;not null;default:1" json:"levelNum"`
	StudyDays      int     `gorm:"column:study_days;not null;default:0" json:"studyDays"`
	Points         int     `gorm:"column:points;not null;default:0" json:"points"`
	Title          string  `gorm:"column:title;type:varchar(64)" json:"title"`
	TotalQuestions int     `gorm:"column:total_questions;not null;default:0" json:"totalQuestions"`
	AccuracyRate   float64 `gorm:"column:accuracy_rate;type:decimal(5,2);not null;default:0.00" json:"accuracyRate"`
	WeeklyGrowth   int     `gorm:"column:weekly_growth;not null;default:0" json:"weeklyGrowth"`
}

// TableName 指定表名
func (UserAccount) TableName() string {
	return "user_account"
}

// AuthTokenSession 对应 auth_token_session 表
type AuthTokenSession struct {
	BaseEntity
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"column:user_id;not null;index" json:"userId"`
	Token     string    `gorm:"column:token;type:varchar(512);not null;uniqueIndex" json:"token"`
	ExpiresAt time.Time `gorm:"column:expires_at;not null" json:"expiresAt"`
	Revoked   bool      `gorm:"column:revoked;not null;default:false" json:"revoked"`
}

func (AuthTokenSession) TableName() string {
	return "auth_token_session"
}
