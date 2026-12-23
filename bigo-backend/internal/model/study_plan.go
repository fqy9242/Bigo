package model

type StudyPlan struct {
	BaseEntity
	ID           int64  `gorm:"primaryKey;autoIncrement"`
	UserID       int64  `gorm:"column:user_id;not null;index:idx_study_plan_user_updated,priority:1"`
	Title        string `gorm:"type:varchar(160);not null"`
	Kind         string `gorm:"type:varchar(16);not null"`
	StartDate    string `gorm:"type:varchar(10);not null;default:''"`
	EndDate      string `gorm:"type:varchar(10);not null;default:''"`
	DocumentJSON string `gorm:"column:document_json;type:longtext;not null"`
	Revision     int64  `gorm:"not null;default:1"`
	TaskCount    int    `gorm:"not null;default:0"`
	DoneCount    int    `gorm:"not null;default:0"`
	Progress     int    `gorm:"not null;default:0"`
}

func (StudyPlan) TableName() string { return "study_plan" }
