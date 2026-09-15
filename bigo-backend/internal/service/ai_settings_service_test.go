package service

import (
	"testing"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model"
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

func TestConfigForUsageCanBindEitherEnvironmentProfile(t *testing.T) {
	service := &AISettingsService{baseConfig: config.AIConfig{
		Chat:       config.AIProviderConfig{Model: "chat-model", BaseURL: "https://chat.example/v1", APIKey: "chat-key"},
		Multimodal: config.AIProviderConfig{Model: "vision-model", BaseURL: "https://vision.example/v1", APIKey: "vision-key"},
	}}
	effective, err := service.configForUsage(model.SystemAIUsageSetting{
		ChatProfileID:       environmentMultimodalProfileID,
		MultimodalProfileID: environmentChatProfileID,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if effective.Chat.Model != "vision-model" || effective.Multimodal.Model != "chat-model" {
		t.Fatalf("expected usage bindings to select reusable profiles, got %#v", effective)
	}
}

func TestValidateAIProfileSettingRequiresNameAndHTTPURL(t *testing.T) {
	valid := dto.SaveAIProfileRequest{Name: "主模型", Model: "model", BaseURL: "https://api.example.com/v1"}
	if err := validateAIProfileSetting(valid); err != nil {
		t.Fatal(err)
	}
	valid.Name = ""
	if err := validateAIProfileSetting(valid); err == nil {
		t.Fatal("expected empty profile name to fail")
	}
}

func TestProfileAPIKeyPreservesLegacyEnvironmentFallback(t *testing.T) {
	service := &AISettingsService{baseConfig: config.AIConfig{
		Chat:       config.AIProviderConfig{APIKey: "chat-environment-key"},
		Multimodal: config.AIProviderConfig{APIKey: "vision-environment-key"},
	}}
	chatKey, err := service.profileAPIKey(model.SystemAIProfile{APIKeyFallback: "chat"})
	if err != nil {
		t.Fatal(err)
	}
	visionKey, err := service.profileAPIKey(model.SystemAIProfile{APIKeyFallback: "multimodal"})
	if err != nil {
		t.Fatal(err)
	}
	if chatKey != "chat-environment-key" || visionKey != "vision-environment-key" {
		t.Fatalf("expected legacy profiles to retain environment keys, got chat=%q vision=%q", chatKey, visionKey)
	}
}
