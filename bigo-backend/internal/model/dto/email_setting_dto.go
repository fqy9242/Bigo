package dto

type SaveEmailSettingRequest struct {
	Enabled       bool   `json:"enabled"`
	SMTPHost      string `json:"smtpHost"`
	SMTPPort      int    `json:"smtpPort"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	ClearPassword bool   `json:"clearPassword"`
	FromName      string `json:"fromName"`
	FromAddress   string `json:"fromAddress"`
	UseTLS        bool   `json:"useTls"`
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
}
