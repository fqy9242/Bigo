package dto

type TranslateTextRequest struct {
	Text           string `json:"text" binding:"required"`
	TargetLanguage string `json:"targetLanguage"`
}

type TranslationResultVO struct {
	SourceText          string   `json:"sourceText"`
	SourceLanguage      string   `json:"sourceLanguage"`
	TargetLanguage      string   `json:"targetLanguage"`
	Translations        []string `json:"translations"`
	Phonetic            string   `json:"phonetic"`
	USPhonetic          string   `json:"usPhonetic"`
	UKPhonetic          string   `json:"ukPhonetic"`
	Explains            []string `json:"explains"`
	Provider            string   `json:"provider"`
	ProviderAttribution string   `json:"providerAttribution"`
}

type SaveTranslationSettingRequest struct {
	Enabled        bool   `json:"enabled"`
	Provider       string `json:"provider"`
	AppKey         string `json:"appKey"`
	APISecret      string `json:"apiSecret"`
	ClearAPISecret bool   `json:"clearApiSecret"`
}

type TranslationSettingVO struct {
	Enabled             bool   `json:"enabled"`
	Provider            string `json:"provider"`
	AppKey              string `json:"appKey"`
	APISecretConfigured bool   `json:"apiSecretConfigured"`
	Source              string `json:"source"`
}
