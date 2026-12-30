package model

import "time"

// Personal Weixin iLink bindings are independent of the system QQ application.
type WeixinBinding struct {
	ID            int64  `gorm:"primaryKey;autoIncrement"`
	UserID        int64  `gorm:"not null;uniqueIndex:uk_wx_user"`
	BotID         string `gorm:"size:160;not null;uniqueIndex:uk_wx_bot"`
	OwnerID       string `gorm:"size:160;not null;uniqueIndex:uk_wx_owner"`
	BaseURL       string `gorm:"column:base_url;size:256;not null"`
	TokenCipher   string `gorm:"type:text;not null" json:"-"`
	CursorCipher  string `gorm:"type:mediumtext;not null" json:"-"`
	Active        bool   `gorm:"not null"`
	LastError     string `gorm:"size:180;not null"`
	LastMessageAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (WeixinBinding) TableName() string { return "weixin_bot_binding" }
