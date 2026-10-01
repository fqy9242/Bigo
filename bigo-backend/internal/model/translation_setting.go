package model

// SystemTranslationSetting stores the singleton dictionary/translation provider configuration.
// Provider secrets are encrypted by TranslationSettingsService before persistence.
type SystemTranslationSetting struct {
	BaseEntity
	ID                 int64  `gorm:"primaryKey" json:"id"`
	Enabled            bool   `gorm:"column:enabled;not null;default:false" json:"enabled"`
	Provider           string `gorm:"column:provider;type:varchar(32);not null;default:'youdao'" json:"provider"`
	AppKey             string `gorm:"column:app_key;type:varchar(255);not null;default:''" json:"appKey"`
	APISecretEncrypted string `gorm:"column:api_secret_encrypted;type:text" json:"-"`
}

func (SystemTranslationSetting) TableName() string {
	return "system_translation_setting"
}
