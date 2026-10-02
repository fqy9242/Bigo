package model

import "time"

// UserBadge 对应 user_badge 表
type UserBadge struct {
	BaseEntity
	ID           int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       int64  `gorm:"column:user_id;not null;index" json:"userId"`
	Icon         string `gorm:"column:icon;type:varchar(64);not null" json:"icon"`
	Name         string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Color        string `gorm:"column:color;type:varchar(16);not null" json:"color"`
	DisplayOrder int    `gorm:"column:display_order;not null;default:0" json:"displayOrder"`
}

func (UserBadge) TableName() string {
	return "user_badge"
}

// UserStudyDaily 对应 user_study_daily 表
type UserStudyDaily struct {
	BaseEntity
	ID               int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID           int64      `gorm:"column:user_id;not null;index" json:"userId"`
	StudyDate        time.Time  `gorm:"column:study_date;type:date;not null" json:"studyDate"`
	DefeatRate       float64    `gorm:"column:defeat_rate;type:decimal(5,2);not null;default:0.00" json:"defeatRate"`
	QuestionsCount   int        `gorm:"column:questions_count;not null;default:0" json:"questionsCount"`
	StudyHours       float64    `gorm:"column:study_hours;type:decimal(8,2);not null;default:0.00" json:"studyHours"`
	StudySeconds     int        `gorm:"column:study_seconds;not null;default:0" json:"studySeconds"`
	StudyHeartbeatAt *time.Time `gorm:"column:study_heartbeat_at" json:"studyHeartbeatAt"`
}

func (UserStudyDaily) TableName() string {
	return "user_study_daily"
}
