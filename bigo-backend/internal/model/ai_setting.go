package model

// SystemAISetting stores the legacy singleton AI configuration. It is retained
// so existing installations can migrate their saved credentials into profiles.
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

// SystemAIProfile stores a reusable OpenAI-compatible provider configuration.
type SystemAIProfile struct {
	BaseEntity
	ID              int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name            string `gorm:"column:name;type:varchar(64);not null;index" json:"name"`
	Model           string `gorm:"column:model;type:varchar(255);not null" json:"model"`
	BaseURL         string `gorm:"column:base_url;type:varchar(1024);not null" json:"baseUrl"`
	ProxyURL        string `gorm:"column:proxy_url;type:varchar(1024);not null;default:''" json:"proxyUrl"`
	APIKeyEncrypted string `gorm:"column:api_key_encrypted;type:text" json:"-"`
	APIKeyFallback  string `gorm:"column:api_key_fallback;type:varchar(16);not null;default:''" json:"-"`
}

func (SystemAIProfile) TableName() string {
	return "system_ai_profile"
}

// SystemAIUsageSetting binds application capabilities to reusable profiles.
// Negative profile IDs refer to immutable environment-variable profiles.
type SystemAIUsageSetting struct {
	BaseEntity
	ID                  int64 `gorm:"primaryKey" json:"id"`
	ChatProfileID       int64 `gorm:"column:chat_profile_id;not null" json:"chatProfileId"`
	MultimodalProfileID int64 `gorm:"column:multimodal_profile_id;not null" json:"multimodalProfileId"`
}

func (SystemAIUsageSetting) TableName() string {
	return "system_ai_usage_setting"
}
