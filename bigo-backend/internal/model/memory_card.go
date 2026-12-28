package model

// MemoryCard keeps calendar days rather than instants: crossing midnight in
// Beijing changes the due queue even when a user's device is in another zone.
type MemoryCard struct {
	BaseEntity
	ID             int64  `gorm:"primaryKey;autoIncrement"`
	UserID         int64  `gorm:"not null;index:idx_memory_owner_due,priority:1"`
	Question       string `gorm:"type:text;not null"`
	Answer         string `gorm:"type:text;not null"`
	AIAnswer       bool   `gorm:"column:ai_answer;not null;default:false"`
	Topic          string `gorm:"type:varchar(40);not null;default:''"`
	IntervalsJSON  string `gorm:"column:intervals_json;type:varchar(128);not null"`
	RetryDays      int    `gorm:"not null"`
	NextReviewDate string `gorm:"type:char(10);not null;index:idx_memory_owner_due,priority:2"`
	LastReviewDate string `gorm:"type:char(10);not null;default:''"`
	Streak         int    `gorm:"not null;default:0"`
	ReviewCount    int    `gorm:"not null;default:0"`
	Revision       int64  `gorm:"not null;default:1"`
}

func (MemoryCard) TableName() string { return "memory_card" }
