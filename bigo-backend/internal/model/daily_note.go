package model

import "time"

type DailyNote struct {
	BaseEntity
	ID       int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID   int64     `gorm:"column:user_id;not null;index" json:"userId"`
	NoteDate time.Time `gorm:"column:note_date;type:date;not null;index" json:"noteDate"`
	Title    string    `gorm:"column:title;type:varchar(128);not null" json:"title"`
	Content  string    `gorm:"column:content;type:longtext;not null" json:"content"`
}

func (DailyNote) TableName() string {
	return "daily_note"
}
