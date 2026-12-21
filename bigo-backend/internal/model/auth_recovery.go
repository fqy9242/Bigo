package model

import "time"

type AuthRecoveryChallenge struct {
	BaseEntity
	ID         int64     `gorm:"primaryKey;autoIncrement"`
	PublicID   string    `gorm:"type:char(32);not null;uniqueIndex"`
	UserID     int64     `gorm:"not null;index"`
	Purpose    string    `gorm:"type:varchar(24);not null;index"`
	Email      string    `gorm:"type:varchar(254);not null"`
	CodeHash   string    `gorm:"type:varchar(128);not null" json:"-"`
	Attempts   int       `gorm:"not null;default:0"`
	ExpiresAt  time.Time `gorm:"not null;index"`
	ConsumedAt *time.Time
}

func (AuthRecoveryChallenge) TableName() string { return "auth_recovery_challenge" }
