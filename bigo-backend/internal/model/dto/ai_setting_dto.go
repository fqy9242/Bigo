package dto

type SaveAIProviderSettingRequest struct {
	Model       string `json:"model" binding:"required"`
	BaseURL     string `json:"baseUrl" binding:"required"`
	APIKey      string `json:"apiKey"`
	ClearAPIKey bool   `json:"clearApiKey"`
}

type SaveAIProfileRequest struct {
	Name        string `json:"name" binding:"required"`
	Model       string `json:"model" binding:"required"`
	BaseURL     string `json:"baseUrl" binding:"required"`
	APIKey      string `json:"apiKey"`
	ClearAPIKey bool   `json:"clearApiKey"`
}

type SaveAIUsageSettingRequest struct {
	ChatProfileID       int64 `json:"chatProfileId"`
	MultimodalProfileID int64 `json:"multimodalProfileId"`
}

type AIProviderSettingVO struct {
	Model            string `json:"model"`
	BaseURL          string `json:"baseUrl"`
	APIKeyConfigured bool   `json:"apiKeyConfigured"`
	MaskedAPIKey     string `json:"maskedApiKey"`
}

type AIProfileVO struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Model            string `json:"model"`
	BaseURL          string `json:"baseUrl"`
	APIKeyConfigured bool   `json:"apiKeyConfigured"`
	MaskedAPIKey     string `json:"maskedApiKey"`
	Source           string `json:"source"`
	Editable         bool   `json:"editable"`
}

type AISettingVO struct {
	Chat                AIProviderSettingVO `json:"chat"`
	Multimodal          AIProviderSettingVO `json:"multimodal"`
	Source              string              `json:"source"`
	Profiles            []AIProfileVO       `json:"profiles"`
	ChatProfileID       int64               `json:"chatProfileId"`
	MultimodalProfileID int64               `json:"multimodalProfileId"`
}
