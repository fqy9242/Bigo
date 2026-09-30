package dto

type SaveAIProviderSettingRequest struct {
	Model       string `json:"model" binding:"required"`
	BaseURL     string `json:"baseUrl" binding:"required"`
	ProxyURL    string `json:"proxyUrl"`
	APIKey      string `json:"apiKey"`
	ClearAPIKey bool   `json:"clearApiKey"`
}

type SaveAIProfileRequest struct {
	Name        string `json:"name" binding:"required"`
	Model       string `json:"model" binding:"required"`
	BaseURL     string `json:"baseUrl" binding:"required"`
	ProxyURL    string `json:"proxyUrl"`
	APIKey      string `json:"apiKey"`
	ClearAPIKey bool   `json:"clearApiKey"`
}

type TestAIProfileRequest struct {
	ProfileID   int64  `json:"profileId"`
	Model       string `json:"model" binding:"required"`
	BaseURL     string `json:"baseUrl" binding:"required"`
	ProxyURL    string `json:"proxyUrl"`
	APIKey      string `json:"apiKey"`
	ClearAPIKey bool   `json:"clearApiKey"`
}

type AIProfileTestVO struct {
	Message         string `json:"message"`
	LatencyMS       int64  `json:"latencyMs"`
	ResponsePreview string `json:"responsePreview"`
}

type SaveAIUsageSettingRequest struct {
	ChatProfileID       int64 `json:"chatProfileId"`
	MultimodalProfileID int64 `json:"multimodalProfileId"`
}

type AIProviderSettingVO struct {
	Model            string `json:"model"`
	BaseURL          string `json:"baseUrl"`
	ProxyURL         string `json:"proxyUrl"`
	APIKeyConfigured bool   `json:"apiKeyConfigured"`
	MaskedAPIKey     string `json:"maskedApiKey"`
}

type AIProfileVO struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Model            string `json:"model"`
	BaseURL          string `json:"baseUrl"`
	ProxyURL         string `json:"proxyUrl"`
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
