package model

import "time"

// PaperGradeTask is saved before AI work starts. Its private image manifest is
// retained after failure, so a disconnected browser never owns the job lifetime.
type PaperGradeTask struct {
	BaseEntity
	ID             int64  `gorm:"primaryKey;autoIncrement"`
	UserID         int64  `gorm:"not null;index;uniqueIndex:idx_grade_task_request,priority:1"`
	PaperID        int64  `gorm:"not null;index"`
	RequestKey     string `gorm:"type:varchar(64);not null;uniqueIndex:idx_grade_task_request,priority:2"`
	RegradeGradeID int64  `gorm:"not null;default:0"`
	Status         string `gorm:"type:varchar(20);not null;index"`
	ImagesJSON     string `gorm:"type:longtext;not null"`
	GradeID        int64  `gorm:"not null;default:0"`
	ErrorMessage   string `gorm:"type:varchar(1000);not null;default:''"`
	RetryCount     int    `gorm:"not null;default:0"`
	StartedAt      *time.Time
	FinishedAt     *time.Time
}

func (PaperGradeTask) TableName() string { return "paper_grade_task" }
