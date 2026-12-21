package model

import "time"

// WrongBook is a user-owned collection of questions with an optional spaced-review schedule.
type WrongBook struct {
	BaseEntity
	ID               int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID           int64      `gorm:"column:user_id;not null;index" json:"userId"`
	Name             string     `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Description      string     `gorm:"column:description;type:varchar(255)" json:"description"`
	IsDefault        bool       `gorm:"column:is_default;not null;default:false;index" json:"isDefault"`
	IsImportDefault  bool       `gorm:"column:is_import_default;not null;default:false;index" json:"isImportDefault"`
	DefaultKey       *string    `gorm:"column:default_key;type:varchar(64);uniqueIndex" json:"-"`
	ReminderEnabled  bool       `gorm:"column:reminder_enabled;not null;default:false" json:"reminderEnabled"`
	ReminderDaysJSON string     `gorm:"column:reminder_days_json;type:varchar(255);not null" json:"-"`
	EmailEnabled     bool       `gorm:"column:email_enabled;not null;default:false" json:"emailEnabled"`
	ReminderEmail    string     `gorm:"column:reminder_email;type:varchar(254)" json:"reminderEmail"`
	ClearedAt        *time.Time `gorm:"column:cleared_at" json:"-"`
}

func (WrongBook) TableName() string {
	return "wrong_book"
}

// WrongBookItem stores both linked bank questions and AI-created question snapshots.
type WrongBookItem struct {
	BaseEntity
	ID                int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	WrongBookID       int64      `gorm:"column:wrong_book_id;not null;uniqueIndex:uk_wrong_book_question,priority:1;index" json:"wrongBookId"`
	UserID            int64      `gorm:"column:user_id;not null;index" json:"userId"`
	BankID            *int64     `gorm:"column:bank_id;index" json:"bankId"`
	QuestionID        *int64     `gorm:"column:question_id;uniqueIndex:uk_wrong_book_question,priority:2;index" json:"questionId"`
	SourceType        string     `gorm:"column:source_type;type:varchar(16);not null" json:"sourceType"`
	QuestionTitle     string     `gorm:"column:question_title;type:longtext" json:"questionTitle"`
	QuestionType      string     `gorm:"column:question_type;type:varchar(32)" json:"questionType"`
	QuestionChapter   string     `gorm:"column:question_chapter;type:varchar(128)" json:"questionChapter"`
	OptionsJSON       string     `gorm:"column:options_json;type:longtext" json:"-"`
	Answer            string     `gorm:"column:answer;type:longtext" json:"answer"`
	Analysis          string     `gorm:"column:analysis;type:longtext" json:"analysis"`
	ImageURLsJSON     string     `gorm:"column:image_urls_json;type:longtext" json:"-"`
	UseOriginalImage  *bool      `gorm:"column:use_original_image" json:"-"`
	ImageChoiceManual bool       `gorm:"column:image_choice_manual;not null;default:false" json:"-"`
	ReviewStage       int        `gorm:"column:review_stage;not null;default:0" json:"reviewStage"`
	NextReviewAt      *time.Time `gorm:"column:next_review_at;index" json:"nextReviewAt"`
	LastReviewedAt    *time.Time `gorm:"column:last_reviewed_at" json:"lastReviewedAt"`
	LastResult        *bool      `gorm:"column:last_result" json:"lastResult"`
	ReminderSentAt    *time.Time `gorm:"column:reminder_sent_at;index" json:"reminderSentAt"`
	Mastered          bool       `gorm:"column:mastered;not null;default:false;index" json:"mastered"`
}

func (WrongBookItem) TableName() string {
	return "wrong_book_item"
}

// WrongBookAIMessage keeps the recorder conversation separate for every wrong book.
type WrongBookAIMessage struct {
	BaseEntity
	ID            int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	WrongBookID   int64  `gorm:"column:wrong_book_id;not null;index" json:"wrongBookId"`
	UserID        int64  `gorm:"column:user_id;not null;index" json:"userId"`
	RoleType      string `gorm:"column:role_type;type:varchar(16);not null" json:"roleType"`
	Content       string `gorm:"column:content;type:longtext;not null" json:"content"`
	ImageURLsJSON string `gorm:"column:image_urls_json;type:longtext" json:"-"`
}

func (WrongBookAIMessage) TableName() string {
	return "wrong_book_ai_message"
}
