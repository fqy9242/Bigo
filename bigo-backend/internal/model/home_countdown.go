package model

type UserHomeCountdown struct {
	BaseEntity
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	UserID     int64  `gorm:"column:user_id;not null;uniqueIndex:idx_home_countdown_user"`
	Enabled    bool   `gorm:"column:enabled;not null;default:false"`
	Title      string `gorm:"column:title;type:varchar(128);not null"`
	TargetDate string `gorm:"column:target_date;type:varchar(10);not null;default:''"`
	QuotesJSON string `gorm:"column:quotes_json;type:text;not null"`
}

func (UserHomeCountdown) TableName() string { return "user_home_countdown" }
