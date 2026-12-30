package model

import "time"

type QQBotSetting struct {
	ID           int64  `gorm:"primaryKey;autoIncrement:false"`
	AppID        string `gorm:"size:32;not null"`
	SecretCipher string `gorm:"type:text;not null" json:"-"`
	Enabled      bool   `gorm:"not null"`
	UpdatedAt    time.Time
}

func (QQBotSetting) TableName() string { return "qq_bot_setting" }

// A user or an OpenID can have only one binding for this application.
// Pending codes are single-use. Unbinding removes the row and invalidates queued work.
type QQBotBinding struct {
	ID          int64   `gorm:"primaryKey;autoIncrement"`
	AppID       string  `gorm:"size:32;not null;uniqueIndex:uk_qq_user,priority:1;uniqueIndex:uk_qq_peer,priority:1"`
	UserID      int64   `gorm:"not null;uniqueIndex:uk_qq_user,priority:2"`
	OpenID      *string `gorm:"type:varchar(128);uniqueIndex:uk_qq_peer,priority:2" json:"-"`
	CodeHash    *string `gorm:"type:char(64);uniqueIndex:uk_qq_code" json:"-"`
	ExpiresAt   *time.Time
	BoundAt     *time.Time
	DailyPDF    bool `gorm:"column:daily_pdf;not null"`
	DailyDigest bool `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (QQBotBinding) TableName() string { return "qq_bot_binding" }

// Store only encrypted event data while pending; keep just the dedup key afterwards.
type StudyBotEvent struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	EventKey  string    `gorm:"type:char(64);not null;uniqueIndex:uk_bot_event"`
	AppID     string    `gorm:"size:32;not null;index:idx_bot_work,priority:1"`
	BindingID int64     `gorm:"not null"`
	Payload   string    `gorm:"type:mediumtext;not null" json:"-"`
	State     string    `gorm:"size:16;not null;index:idx_bot_work,priority:2"`
	CreatedAt time.Time `gorm:"index:idx_bot_received"`
	UpdatedAt time.Time
}

func (StudyBotEvent) TableName() string { return "study_bot_event" }

// BookID zero means the day's summary, otherwise the PDF for one book.
type QQBotDelivery struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	BindingID int64  `gorm:"not null;uniqueIndex:uk_qq_delivery,priority:1"`
	Day       string `gorm:"type:char(10);not null;uniqueIndex:uk_qq_delivery,priority:2"`
	BookID    int64  `gorm:"not null;uniqueIndex:uk_qq_delivery,priority:3"`
	State     string `gorm:"size:16;not null"`
	Attempts  int    `gorm:"not null"`
	LastError string `gorm:"size:180;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (QQBotDelivery) TableName() string { return "qq_bot_delivery" }
