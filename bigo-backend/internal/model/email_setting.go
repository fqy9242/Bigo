package model

// SystemEmailSetting stores the singleton SMTP configuration managed by administrators.
type SystemEmailSetting struct {
	BaseEntity
	ID                int64  `gorm:"primaryKey" json:"id"`
	Enabled           bool   `gorm:"column:enabled;not null;default:false" json:"enabled"`
	SMTPHost          string `gorm:"column:smtp_host;type:varchar(255);not null" json:"smtpHost"`
	SMTPPort          int    `gorm:"column:smtp_port;not null;default:587" json:"smtpPort"`
	Username          string `gorm:"column:username;type:varchar(255);not null" json:"username"`
	PasswordEncrypted string `gorm:"column:password_encrypted;type:text" json:"-"`
	FromName          string `gorm:"column:from_name;type:varchar(128);not null" json:"fromName"`
	FromAddress       string `gorm:"column:from_address;type:varchar(255);not null" json:"fromAddress"`
	UseTLS            bool   `gorm:"column:use_tls;not null;default:true" json:"useTls"`
}

func (SystemEmailSetting) TableName() string {
	return "system_email_setting"
}
