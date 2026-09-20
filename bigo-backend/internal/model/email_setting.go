package model

import "time"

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
	BackupEnabled     bool   `gorm:"column:backup_enabled;not null;default:false" json:"backupEnabled"`
	BackupRecipient   string `gorm:"column:backup_recipient;type:varchar(254);not null;default:''" json:"backupRecipient"`
}

func (SystemEmailSetting) TableName() string {
	return "system_email_setting"
}

// SystemDataBackupRun records successful and failed scheduled/manual database backups.
type SystemDataBackupRun struct {
	BaseEntity
	ID           int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	BackupDate   string     `gorm:"column:backup_date;type:char(10);not null;index" json:"backupDate"`
	Recipient    string     `gorm:"column:recipient;type:varchar(254);not null" json:"recipient"`
	Status       string     `gorm:"column:status;type:varchar(16);not null;index" json:"status"`
	Filename     string     `gorm:"column:filename;type:varchar(255);not null;default:''" json:"filename"`
	ObjectKey    string     `gorm:"column:object_key;type:varchar(512);not null;default:''" json:"-"`
	FileSize     int64      `gorm:"column:file_size;not null;default:0" json:"fileSize"`
	ErrorMessage string     `gorm:"column:error_message;type:text" json:"errorMessage"`
	Manual       bool       `gorm:"column:manual;not null;default:false" json:"manual"`
	CompletedAt  *time.Time `gorm:"column:completed_at" json:"completedAt"`
}

func (SystemDataBackupRun) TableName() string {
	return "system_data_backup_run"
}
