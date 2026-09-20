package dto

type SaveEmailSettingRequest struct {
	Enabled         bool   `json:"enabled"`
	SMTPHost        string `json:"smtpHost"`
	SMTPPort        int    `json:"smtpPort"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	ClearPassword   bool   `json:"clearPassword"`
	FromName        string `json:"fromName"`
	FromAddress     string `json:"fromAddress"`
	UseTLS          bool   `json:"useTls"`
	BackupEnabled   bool   `json:"backupEnabled"`
	BackupRecipient string `json:"backupRecipient"`
}

type TestEmailSettingRequest struct {
	Recipient string `json:"recipient" binding:"required"`
}

type EmailSettingVO struct {
	Enabled            bool   `json:"enabled"`
	SMTPHost           string `json:"smtpHost"`
	SMTPPort           int    `json:"smtpPort"`
	Username           string `json:"username"`
	FromName           string `json:"fromName"`
	FromAddress        string `json:"fromAddress"`
	UseTLS             bool   `json:"useTls"`
	PasswordConfigured bool   `json:"passwordConfigured"`
	Source             string `json:"source"`
	BackupEnabled      bool   `json:"backupEnabled"`
	BackupRecipient    string `json:"backupRecipient"`
}

type DataBackupRunVO struct {
	ID           int64  `json:"id"`
	BackupDate   string `json:"backupDate"`
	Recipient    string `json:"recipient"`
	Status       string `json:"status"`
	Filename     string `json:"filename"`
	FileSize     int64  `json:"fileSize"`
	ErrorMessage string `json:"errorMessage"`
	Manual       bool   `json:"manual"`
	CreatedAt    string `json:"createdAt"`
	CompletedAt  string `json:"completedAt"`
	Downloadable bool   `json:"downloadable"`
}
