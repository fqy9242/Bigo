package dto

type SaveAIProviderSettingRequest struct {
	Model       string `json:"model" binding:"required"`
	BaseURL     string `json:"baseUrl" binding:"required"`
	APIKey      string `json:"apiKey"`
	ClearAPIKey bool   `json:"clearApiKey"`
}

type SaveAISettingRequest struct {
	Chat       SaveAIProviderSettingRequest `json:"chat" binding:"required"`
	Multimodal SaveAIProviderSettingRequest `json:"multimodal" binding:"required"`
}

type AIProviderSettingVO struct {
	Model            string `json:"model"`
	BaseURL          string `json:"baseUrl"`
	APIKeyConfigured bool   `json:"apiKeyConfigured"`
	MaskedAPIKey     string `json:"maskedApiKey"`
}

type AISettingVO struct {
	Chat       AIProviderSettingVO `json:"chat"`
	Multimodal AIProviderSettingVO `json:"multimodal"`
	Source     string              `json:"source"`
}
