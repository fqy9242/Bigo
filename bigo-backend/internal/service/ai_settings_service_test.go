package service

import (
	"testing"

	"bigo-backend-go/internal/model/dto"
)

func TestAISettingsAPIKeyEncryptionRoundTrip(t *testing.T) {
	service := &AISettingsService{encryptionKey: "test-only-key"}
	encrypted, err := service.encryptAPIKey("secret-api-key")
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "secret-api-key" {
		t.Fatal("expected encrypted API key")
	}
	decrypted, err := service.decryptAPIKey(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "secret-api-key" {
		t.Fatalf("unexpected decrypted key: %q", decrypted)
	}
}

func TestValidateAIProviderSetting(t *testing.T) {
	valid := dto.SaveAIProviderSettingRequest{Model: "gpt-4o-mini", BaseURL: "https://api.example.com/v1"}
	if err := validateAIProviderSetting("文本模型", valid); err != nil {
		t.Fatal(err)
	}
	valid.BaseURL = "file:///tmp/model"
	if err := validateAIProviderSetting("文本模型", valid); err == nil {
		t.Fatal("expected invalid AI base URL")
	}
}
