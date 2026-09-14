package model

// SystemDriveSetting stores the singleton learning-drive limits managed by administrators.
type SystemDriveSetting struct {
	BaseEntity
	ID             int64 `gorm:"primaryKey" json:"id"`
	MaxFileBytes   int64 `gorm:"column:max_file_bytes;not null" json:"maxFileBytes"`
	UserQuotaBytes int64 `gorm:"column:user_quota_bytes;not null" json:"userQuotaBytes"`
}

func (SystemDriveSetting) TableName() string {
	return "system_drive_setting"
}
