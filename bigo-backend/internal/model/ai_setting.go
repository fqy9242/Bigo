package model

// SystemAISetting stores the singleton AI provider configuration managed by administrators.
type SystemAISetting struct {
	BaseEntity
	ID                        int64  `gorm:"primaryKey" json:"id"`
	ChatModel                 string `gorm:"column:chat_model;type:varchar(255);not null" json:"chatModel"`
	ChatBaseURL               string `gorm:"column:chat_base_url;type:varchar(1024);not null" json:"chatBaseUrl"`
	ChatAPIKeyEncrypted       string `gorm:"column:chat_api_key_encrypted;type:text" json:"-"`
	MultimodalModel           string `gorm:"column:multimodal_model;type:varchar(255);not null" json:"multimodalModel"`
	MultimodalBaseURL         string `gorm:"column:multimodal_base_url;type:varchar(1024);not null" json:"multimodalBaseUrl"`
	MultimodalAPIKeyEncrypted string `gorm:"column:multimodal_api_key_encrypted;type:text" json:"-"`
}

func (SystemAISetting) TableName() string {
	return "system_ai_setting"
}
