package model

import "time"

const (
	DailyQuestionStatusPending   = "pending"
	DailyQuestionStatusCompleted = "completed"
	DailyQuestionStatusSkipped   = "skipped"
)

// DailyQuestionConfig stores versioned daily-question settings. Keeping one
// row per effective date lets changes take effect the next day without
// mutating the settings that produced today's assignment.
type DailyQuestionConfig struct {
	BaseEntity
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID            int64     `gorm:"column:user_id;not null;uniqueIndex:idx_daily_question_config_user_date;index" json:"userId"`
	EffectiveDate     time.Time `gorm:"column:effective_date;type:date;not null;uniqueIndex:idx_daily_question_config_user_date;index" json:"effectiveDate"`
	Enabled           bool      `gorm:"column:enabled;not null;default:false" json:"enabled"`
	BankIDsJSON       string    `gorm:"column:bank_ids_json;type:longtext;not null" json:"-"`
	QuestionTypesJSON string    `gorm:"column:question_types_json;type:longtext;not null" json:"-"`
	ChaptersJSON      string    `gorm:"column:chapters_json;type:longtext;not null" json:"-"`
	Strategy          string    `gorm:"column:strategy;type:varchar(32);not null" json:"strategy"`
	QuestionCount     int       `gorm:"column:question_count;not null;default:1" json:"questionCount"`
	WeekdaysJSON      string    `gorm:"column:weekdays_json;type:varchar(64);not null" json:"-"`
	AvoidRepeatDays   int       `gorm:"column:avoid_repeat_days;not null;default:0" json:"avoidRepeatDays"`
}

func (DailyQuestionConfig) TableName() string {
	return "daily_question_config"
}

// DailyQuestionAssignment is an immutable question snapshot for one local
// calendar day. Progress is assignment-specific and independent from the
// normal per-bank practice progress.
type DailyQuestionAssignment struct {
	BaseEntity
	ID                       int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID                   int64     `gorm:"column:user_id;not null;uniqueIndex:idx_daily_question_assignment_user_date;index" json:"userId"`
	AssignmentDate           time.Time `gorm:"column:assignment_date;type:date;not null;uniqueIndex:idx_daily_question_assignment_user_date;index" json:"assignmentDate"`
	BankID                   int64     `gorm:"column:bank_id;not null;index" json:"bankId"`
	BankName                 string    `gorm:"column:bank_name;type:varchar(128);not null" json:"bankName"`
	QuestionIDsJSON          string    `gorm:"column:question_ids_json;type:longtext;not null" json:"-"`
	QuestionsJSON            string    `gorm:"column:questions_json;type:longtext;not null" json:"-"`
	CompletedQuestionIDsJSON string    `gorm:"column:completed_question_ids_json;type:longtext;not null" json:"-"`
	Status                   string    `gorm:"column:status;type:varchar(16);not null;default:'pending';index" json:"status"`
}

func (DailyQuestionAssignment) TableName() string {
	return "daily_question_assignment"
}
